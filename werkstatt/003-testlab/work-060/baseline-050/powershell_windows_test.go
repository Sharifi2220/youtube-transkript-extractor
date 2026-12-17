//go:build windows
package main
import("context";"testing";"time";"encoding/base64";"strings";"encoding/json")
func TestPowerShellExecution(t *testing.T){
 j:=psTestJob(time.Now());*j.ReturnOutput=true
 j.Script="Write-Output 'TestLab-CI-OK'; exit 0"
 raw,_:=json.Marshal(j)
 r:=runPS(context.Background(),j,raw,t.TempDir())
 b,_:=base64.StdEncoding.DecodeString(r.Details["output_base64"])
 if r.Status!="PASSED"||!strings.Contains(string(b),"TestLab-CI-OK"){t.Fatalf("execution: %+v %q",r,b)}
 j.Script="Start-Sleep -Seconds 30";j.Timeout=1;raw,_=json.Marshal(j)
 r=runPS(context.Background(),j,raw,t.TempDir());if r.Status!="TIMEOUT"{t.Fatalf("timeout: %+v",r)}
 j.Script="exit 7";j.Timeout=15;raw,_=json.Marshal(j)
 r=runPS(context.Background(),j,raw,t.TempDir());if r.Status!="FAILED"||r.ExitCode!=7{t.Fatalf("exit: %+v",r)}
 *j.ReturnOutput=false;j.Script="Write-Output 'local-only'";raw,_=json.Marshal(j)
 r=runPS(context.Background(),j,raw,t.TempDir());if r.Status!="PASSED"||r.Details["output_base64"]!=""{t.Fatalf("unapproved export: %+v",r)}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 r=runPS(ctx,j,raw,t.TempDir());if r.Status!="CANCELLED"{t.Fatalf("cancel: %+v",r)}
}
