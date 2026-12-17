//go:build windows

package main

import (
 "context"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "sync/atomic"
 "syscall"
 "time"
 "unsafe"
)

var psAdmin, psAuto, psCancel, psRunning atomic.Bool
var psSession, psKey atomicString
var psDeadline atomic.Int64
var psPreview atomicString
var psAskBox, psAdminBox, psSessionButton, psStopButton, psTerminalButton, psAdminTerminalButton uintptr

// Fail closed if privilege state cannot be determined. Ordinary desktop must not be elevated.
func psElevated() (bool,error) {
 adv:=syscall.NewLazyDLL("advapi32.dll")
 self,_,_:=kernel32.NewProc("GetCurrentProcess").Call()
 var token syscall.Handle
 ok,_,e:=adv.NewProc("OpenProcessToken").Call(self,0x0008,uintptr(unsafe.Pointer(&token)))
 if ok==0{return false,e};defer syscall.CloseHandle(token)
 var elevation,returned uint32
 ok,_,e=adv.NewProc("GetTokenInformation").Call(uintptr(token),20,uintptr(unsafe.Pointer(&elevation)),4,uintptr(unsafe.Pointer(&returned)))
 if ok==0||returned!=4{return false,fmt.Errorf("cannot verify token elevation: %v",e)}
 return elevation!=0,nil
}
func psPath() (string,error) {
 var p [32768]uint16
 n,_,e:=kernel32.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&p[0])),uintptr(len(p)))
 if n==0 || n>=uintptr(len(p)) {return "",e}
 return filepath.Join(syscall.UTF16ToString(p[:n]),"WindowsPowerShell","v1.0","powershell.exe"),nil
}
type psLimited struct { data []byte; total int64 }
func (w *psLimited) Write(p []byte)(int,error){
 w.total+=int64(len(p))
 if n:=1024*1024-len(w.data);n>0 {if n>len(p){n=len(p)};w.data=append(w.data,p[:n]...)}
 return len(p),nil
}
func psLocalDir() (string,error) {
 c,_,e:=stateDirs();if e!=nil{return "",e}
 p:=filepath.Join(filepath.Dir(c),"powershell")
 if e=os.MkdirAll(p,0700);e!=nil{return "",e}
 st,e:=os.Lstat(p);if e!=nil||!st.IsDir()||unsafeLink(st){return "",fmt.Errorf("unsafe PowerShell log directory")}
 return p,nil
}
// Launch suspended, assign to kill-on-close Job Object, then resume. No shell wrapper.
func runPS(ctx context.Context,j Job,raw []byte,outputDir string) Result {
 start:=time.Now();r:=psBaseResult(j,raw)
 fail:=func(reason string) Result {r.Details["reason"]="PROCESS_START_OR_WAIT_FAILED";_ = reason;resultStatus(&r,"FAILED",3,start);return r}
 if ctx.Err()!=nil{return psRejected(j,raw,"CANCELLED","Cancelled before launch")}
 exe,e:=psPath();if e!=nil{return fail(e.Error())}
 job,_,e:=kernel32.NewProc("CreateJobObjectW").Call(0,0);if job==0{return fail(e.Error())}
 defer syscall.CloseHandle(syscall.Handle(job))
 // JOBOBJECT_EXTENDED_LIMIT_INFORMATION, x64, flags at offset 16.
 var limits [144]byte;limits[17]=0x20 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE = 0x2000
 ok,_,e:=kernel32.NewProc("SetInformationJobObject").Call(job,9,uintptr(unsafe.Pointer(&limits[0])),uintptr(len(limits)))
 if ok==0{return fail(e.Error())}
 sa:=syscall.SecurityAttributes{Length:uint32(unsafe.Sizeof(syscall.SecurityAttributes{})),InheritHandle:1}
 var read,write syscall.Handle
 if e=syscall.CreatePipe(&read,&write,&sa,0);e!=nil{return fail(e.Error())}
 defer func(){if read!=0{syscall.CloseHandle(read)}}()
 defer func(){if write!=0{syscall.CloseHandle(write)}}()
 if e=syscall.SetHandleInformation(read,1,0);e!=nil{return fail(e.Error())}
 nulName,_:=syscall.UTF16PtrFromString("NUL")
 stdin,e:=syscall.CreateFile(nulName,syscall.GENERIC_READ,syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE,&sa,syscall.OPEN_EXISTING,0,0)
 if e!=nil{return fail(e.Error())};defer syscall.CloseHandle(stdin)
 si:=syscall.StartupInfo{Cb:uint32(unsafe.Sizeof(syscall.StartupInfo{})),Flags:0x100,StdInput:stdin,StdOutput:write,StdErr:write}
 var pi syscall.ProcessInformation
 app,_:=syscall.UTF16PtrFromString(exe)
 command,_:=syscall.UTF16PtrFromString(syscall.EscapeArg(exe)+" -NoProfile -NonInteractive -EncodedCommand "+psEncoded(j.Script))
 if e=syscall.CreateProcess(app,command,nil,nil,true,0x08000004,nil,nil,&si,&pi);e!=nil{return fail(e.Error())}
 defer syscall.CloseHandle(pi.Process);defer syscall.CloseHandle(pi.Thread)
 ok,_,e=kernel32.NewProc("AssignProcessToJobObject").Call(job,uintptr(pi.Process))
 if ok==0{syscall.TerminateProcess(pi.Process,3);return fail("Cannot contain process tree: "+e.Error())}
 syscall.CloseHandle(write);write=0
 f:=os.NewFile(uintptr(read),"PowerShell pipe");read=0
 defer f.Close()
 var capture psLimited
 done:=make(chan struct{})
 go func(){defer close(done);_,_=io.Copy(&capture,f)}()
 v,_,e:=kernel32.NewProc("ResumeThread").Call(uintptr(pi.Thread))
 if uint32(v)==0xffffffff {kernel32.NewProc("TerminateJobObject").Call(job,3);<-done;return fail(e.Error())}
 status:="PASSED";var code uint32
 deadline:=start.Add(time.Duration(j.Timeout)*time.Second)
 for {
  wait,er:=syscall.WaitForSingleObject(pi.Process,100)
  if er!=nil {status="FAILED";code=3;break}
  if wait==0 {if syscall.GetExitCodeProcess(pi.Process,&code)!=nil{status="FAILED";code=3}else if code!=0{status="FAILED"};break}
  if ctx.Err()!=nil {status="CANCELLED";code=3;break}
  if !time.Now().Before(deadline) {status="TIMEOUT";code=2;break}
 }
 kernel32.NewProc("TerminateJobObject").Call(job,uintptr(code))
 select {case <-done:case <-time.After(5*time.Second):f.Close();<-done}
 r.Checks["process_started"]=true
 r.Details["output_bytes"]=fmt.Sprint(capture.total)
 r.Details["output_truncated"]=fmt.Sprint(capture.total>int64(len(capture.data)))
 name:="PS_"+j.ID+".log"
 if outputDir!="" {
  if e=publish(outputDir,name,capture.data);e==nil{r.Details["local_log"]=name}else{r.Details["local_log_error"]="LOCAL_LOG_WRITE_FAILED"}
 }
 // Only explicitly authorized output goes into synchronization. Base64 preserves exact raw bytes.
 if j.ReturnOutput!=nil&&*j.ReturnOutput {
  b:=capture.data;if len(b)>24000{b=b[:24000]}
  r.Details["output_base64"]=base64.StdEncoding.EncodeToString(b)
  r.Details["export_truncated"]=fmt.Sprint(capture.total>int64(len(b)))
 }
 resultStatus(&r,status,int(code),start)
 return r
}

func psPreviewText(j Job,raw []byte) string {
 return fmt.Sprintf("POWERSHELL – Auftrag %s\nSHA-256: %s\nAdministrator: %t\nAusgabe an Drive: %t\nZeitlimit: %d s\n\n%s",j.ID,digest(raw),*j.Administrator,*j.ReturnOutput,j.Timeout,j.Script)
}
func revokePS() {psAuto.Store(false);psAdmin.Store(false);psSession.set("");psKey.set("");psDeadline.Store(0);psPreview.set("")}
func psToggleAsk() {
 if busy.Load(){return}
 if psAuto.Load(){psAuto.Store(false);psSession.set("");psKey.set("");psDeadline.Store(0);return}
 key:=strings.ToLower(strings.TrimSpace(getText(hashBox)))
 if _,e:=parseUpdateKey(key);e!=nil{info(hwnd,"Für Ausführung ohne Nachfrage zuerst den unabhängig bestätigten öffentlichen PowerShell-Schlüssel (64 Hex-Zeichen) im Schlüsselfeld eingeben.");return}
 if !ask(hwnd,"Für eine Stunde signierte PowerShell-Aufträge ohne Einzel-Nachfrage zulassen? Beliebige Befehle mit Benutzerrechten. Nur von diesem Schlüssel signierte, für diese Sitzung bestimmte Aufträge. Administrator bleibt immer einzeln freizugeben."){return}
 session,e:=newPSSession();if e!=nil{info(hwnd,e.Error());return}
 psKey.set(key);psSession.set(session);psDeadline.Store(time.Now().Add(time.Hour).UnixNano());psAuto.Store(true)
 reportText.set("PowerShell-Sitzung (1 Stunde):\n"+session+"\nNur signierte Aufträge. Schlüsselfeld ist kein privater Schlüssel.")
}
func psToggleAdmin() {
 if busy.Load(){return}
 if psAdmin.Load(){psAdmin.Store(false);return}
 if ask(hwnd,"Administrator-Aufträge für diesen Programmstart zulassen? Jeder Befehl erfordert weiterhin lokale Freigabe und Windows-UAC."){psAdmin.Store(true)}
}
func psRefresh() {
 if psAuto.Load()&&time.Now().UnixNano()>=psDeadline.Load(){psAuto.Store(false);psSession.set("");psKey.set("")}
 for _,a:=range []struct{h uintptr;checked bool}{{psAskBox,!psAuto.Load()},{psAdminBox,psAdmin.Load()}}{
  user32.NewProc("SendMessageW").Call(a.h,0xf1,boolNum(a.checked),0)
  user32.NewProc("EnableWindow").Call(a.h,boolNum(!busy.Load()))
 }
 user32.NewProc("EnableWindow").Call(psStopButton,boolNum(psRunning.Load()))
 user32.NewProc("EnableWindow").Call(psAdminTerminalButton,boolNum(psAdmin.Load()&&!busy.Load()))
 user32.NewProc("EnableWindow").Call(psTerminalButton,boolNum(!busy.Load()))
 user32.NewProc("EnableWindow").Call(psSessionButton,boolNum(psAuto.Load()&&!busy.Load()))
}
func psReview(dir,claims,outbox string,p pending,manual bool) bool {
 j:=p.j
 if *j.Administrator&&!psAdmin.Load(){if manual{info(hwnd,"Administrator-Aufträge sind ausgeschaltet.")};return false}
 auto:=false
 if psAuto.Load()&&!*j.Administrator {
  key,e:=parseUpdateKey(psKey.get())
  sig,er:=readRegular(filepath.Join(dir,p.name+".sig"),256)
  auto=e==nil&&er==nil&&signedPowerShell(j,p.raw,sig,ed25519.PublicKey(key),psSession.get(),time.Unix(0,psDeadline.Load()),time.Now())
 }
 if !auto {
  if !manual{return false}
  preview:=psPreviewText(j,p.raw)
  if psPreview.get()!=digest(p.raw)||reportText.get()!=preview||strings.ReplaceAll(getText(reportBox),"\r\n","\n")!=strings.ReplaceAll(preview,"\r\n","\n") {
   psPreview.set(digest(p.raw));reportText.set(preview);info(hwnd,"Vollständigen Auftrag im Bericht prüfen. Danach erneut 'Auftrag prüfen' wählen.");return false
  }
  if !ask(hwnd,"Genau den angezeigten PowerShell-Auftrag ausführen?\n\nSHA-256: "+digest(p.raw)+fmt.Sprintf("\nAdministrator: %t\nAusgabe an Drive: %t",*j.Administrator,*j.ReturnOutput)){return false}
 }
 psPreview.set("");psCancel.Store(false);psRunning.Store(true);defer psRunning.Store(false)
 setStatus("PowerShell läuft","Auftrag "+j.ID)
 e:=processWithLocal(context.Background(),dir,claims,outbox,p,false,func(j Job,b []byte)Result{
  if paused.Load()||psCancel.Load(){return psRejected(j,b,"CANCELLED","Paused before execution")}
  if auto {
   key,ke:=parseUpdateKey(psKey.get());sig,se:=readRegular(filepath.Join(dir,p.name+".sig"),256)
   if ke!=nil||se!=nil||!psAuto.Load()||!signedPowerShell(j,b,sig,key,psSession.get(),time.Unix(0,psDeadline.Load()),time.Now()){return psRejected(j,b,"BLOCKED","Session authorization changed")}
  }
  local,e:=psLocalDir();if e!=nil{return psRejected(j,b,"FAILED",e.Error())}
  ctx,cancel:=context.WithCancel(context.Background());defer cancel()
  go func(){t:=time.NewTicker(100*time.Millisecond);defer t.Stop();for{select{case <-ctx.Done():return;case <-t.C:if psCancel.Load()||paused.Load(){cancel();return}}}}()
  if *j.Administrator {return runAdminPS(ctx,j,b,local)}
  return runPS(ctx,j,b,local)
 })
 recordLast(p,outbox,e)
 return true
}

// Elevated helper is a one-shot invocation of this binary, never a persistent elevated worker.
// The exact job bytes travel in the argument vector, not through an editable cloud file.
type psShellExecuteInfo struct {
 Size,Mask uint32
 Hwnd uintptr
 Verb,File,Parameters,Directory *uint16
 Show int32
 Instance,IDList,Class,ClassKey uintptr
 HotKey uint32
 Icon,Process uintptr
}
func runAdminPS(ctx context.Context,j Job,raw []byte,root string) Result {
 stage,e:=os.MkdirTemp(root,"admin-");if e!=nil{return psRejected(j,raw,"FAILED",e.Error())}
 exe,e:=os.Executable();if e!=nil{return psRejected(j,raw,"FAILED",e.Error())}
 verb,_:=syscall.UTF16PtrFromString("runas");file,_:=syscall.UTF16PtrFromString(exe)
 args,_:=syscall.UTF16PtrFromString("--ps-admin "+base64.StdEncoding.EncodeToString(raw)+" "+digest(raw)+" "+syscall.EscapeArg(stage))
 x:=psShellExecuteInfo{Mask:0x40|0x100|0x400,Verb:verb,File:file,Parameters:args,Show:1};x.Size=uint32(unsafe.Sizeof(x))
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 ole:=syscall.NewLazyDLL("ole32.dll");hr,_,_:=ole.NewProc("CoInitializeEx").Call(0,2);if int32(hr)>=0{defer ole.NewProc("CoUninitialize").Call()}
 ok,_,err:=shell32.NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&x)))
 if ok==0||x.Process==0{return psRejected(j,raw,"REJECTED","Elevation not granted: "+err.Error())}
 defer syscall.CloseHandle(syscall.Handle(x.Process))
 cancelSent:=false
 for {
  wait,e:=syscall.WaitForSingleObject(syscall.Handle(x.Process),100)
  if e!=nil{return psRejected(j,raw,"FAILED",e.Error())};if wait==0{break}
  if ctx.Err()!=nil&&!cancelSent{_ = publish(stage,"cancel",[]byte("cancel"));cancelSent=true}
 }
 b,e:=readRegular(filepath.Join(stage,"result.json"),65536)
 var r Result
 if e!=nil||json.Unmarshal(b,&r)!=nil||r.JobSHA!=digest(raw)||r.ID!=j.ID||r.Schema!=4{return psRejected(j,raw,"FAILED","Elevated helper did not return a verifiable result")}
 if r.Details["local_log"]!="" {r.Details["local_log"]=filepath.Base(stage)+"/"+r.Details["local_log"]};return r
}
func adminPSMain() {
 if len(os.Args)!=5{return};if elevated,e:=psElevated();e!=nil||!elevated{return}
 raw,e:=base64.StdEncoding.DecodeString(os.Args[2]);if e!=nil||digest(raw)!=os.Args[3]{return}
 j,e:=validate(raw,time.Now());if e!=nil||j.Schema!=4||!*j.Administrator{return}
 // Only the same profile's existing local stage may receive elevated output. Fail closed otherwise.
 root,e:=psLocalDir();if e!=nil{return};stage:=filepath.Clean(os.Args[4])
 if !strings.EqualFold(filepath.Dir(stage),root)||!strings.HasPrefix(filepath.Base(stage),"admin-"){return}
 st,e:=os.Lstat(stage);if e!=nil||!st.IsDir()||unsafeLink(st){return}
 // The ordinary UI approved the exact hash; repeat the confirmation after UAC.
 if !ask(0,"Erhöhter PowerShell-Einzelauftrag.\n\nSHA-256: "+digest(raw)+"\n\nDiesen bereits lokal geprüften Auftrag jetzt mit Administratorrechten starten?"){return}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 if _,e=os.Lstat(filepath.Join(stage,"cancel"));e==nil{cancel()}
 go func(){t:=time.NewTicker(100*time.Millisecond);defer t.Stop();for{select{case <-ctx.Done():return;case <-t.C:if _,e:=os.Lstat(filepath.Join(stage,"cancel"));e==nil{cancel();return}}}}()
 r:=runPS(ctx,j,raw,stage);b,e:=json.Marshal(r);if e==nil{_ = publish(stage,"result.json",b)}
}

// A consciously opened native interactive shell, with its normal profile and Windows policy.
// Unlike synchronized jobs, local interactive use has no TestLab command or size limit.
func openPSTerminal(admin bool) {
 if busy.Load() || admin&&!psAdmin.Load(){return}
 path,e:=psPath();if e!=nil{info(hwnd,"PowerShell nicht verfügbar.");return}
 verb:="open"
 if admin {
  if !ask(hwnd,"Interaktive PowerShell als Administrator öffnen? Windows-UAC folgt. Das Fenster selbst schließen, wenn die Admin-Arbeit beendet ist."){return}
  verb="runas"
 }
 v,_:=syscall.UTF16PtrFromString(verb);f,_:=syscall.UTF16PtrFromString(path)
 r,_,_:=shell32.NewProc("ShellExecuteW").Call(hwnd,uintptr(unsafe.Pointer(v)),uintptr(unsafe.Pointer(f)),0,0,1)
 runtime.KeepAlive(v);runtime.KeepAlive(f)
 if r<=32{info(hwnd,"PowerShell wurde nicht geöffnet.")}
}
