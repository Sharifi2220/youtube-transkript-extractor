package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Only fixed operations. No command lines, remote paths, downloads or installers.
func stateDirs() (string, string, error) {
	root, e := os.UserConfigDir()
	if e != nil {
		return "", "", e
	}
	root = filepath.Join(root, "GraetzlTestLab")
	c, o := filepath.Join(root, "pilot-claims"), filepath.Join(root, "pilot-outbox")
	for _, d := range []string{c, o} {
		if e = os.MkdirAll(d, 0700); e != nil {
			return "", "", e
		}
		for p := d; ; p = filepath.Dir(p) {
			st, e := os.Lstat(p)
			if e != nil || !st.IsDir() || unsafeLink(st) {
				return "", "", errors.New("Lokaler Statuspfad unsicher")
			}
			if filepath.Dir(p) == p {
				break
			}
		}
	}
	return c, o, nil
}
func readRegular(p string, limit int64) ([]byte, error) {
	st, e := os.Lstat(p)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || unsafeLink(st) || st.Size() > limit {
		return nil, errors.New("Dateityp/Groesse unzulaessig")
	}
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !os.SameFile(st, opened) {
		return nil, errors.New("Datei ausgetauscht")
	}
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("Datei zu gross")
	}
	return b, e
}
func inspectExecutable(dir string, j Job, raw []byte) Result {
	r := execute(j, raw)
	start := time.Now()
	r.Schema = 2
	r.ArtifactSHA = j.ArtifactSHA
	r.Checks = map[string]bool{"artifact_sha256": false, "pe_executable": false, "windows_amd64": false}
	r.Details = map[string]string{}
	r.Note = "Static PE inspection only; software not executed or installed."
	b, e := readRegular(filepath.Join(dir, "ARTIFACT_"+j.ArtifactSHA+".exe"), 128*1024*1024)
	if e == nil {
		h := sha256.Sum256(b)
		r.Checks["artifact_sha256"] = hex.EncodeToString(h[:]) == j.ArtifactSHA
		if r.Checks["artifact_sha256"] {
			machine, executable, amd64 := peHeader(b)
			r.Checks["pe_executable"] = executable
			r.Checks["windows_amd64"] = amd64
			r.Details["size_bytes"] = fmt.Sprint(len(b))
			r.Details["machine"] = fmt.Sprintf("0x%04x", machine)
		}
	}
	r.Status, r.ExitCode = "PASSED", 0
	for _, ok := range r.Checks {
		if !ok {
			r.Status, r.ExitCode = "FAILED", 1
		}
	}
	r.Started = start.UTC()
	r.Ended = time.Now().UTC()
	r.Duration = time.Since(start).Milliseconds()
	if time.Since(start) > time.Duration(j.Timeout)*time.Second {
		r.Status, r.ExitCode = "TIMEOUT", 2
	}
	return r
}

// Bounded PE header validation; no untrusted section allocations or code execution.
func peHeader(b []byte) (uint16, bool, bool) {
	if len(b) < 64 || string(b[:2]) != "MZ" {
		return 0, false, false
	}
	offset := uint64(binary.LittleEndian.Uint32(b[60:64]))
	if offset < 64 || offset+24 > uint64(len(b)) {
		return 0, false, false
	}
	p := b[int(offset):]
	if string(p[:4]) != "PE\x00\x00" {
		return 0, false, false
	}
	machine := binary.LittleEndian.Uint16(p[4:6])
	sections := uint64(binary.LittleEndian.Uint16(p[6:8]))
	opt := uint64(binary.LittleEndian.Uint16(p[20:22]))
	flags := binary.LittleEndian.Uint16(p[22:24])
	if opt < 2 || sections == 0 || sections > 96 || 24+opt+40*sections > uint64(len(p)) {
		return machine, false, false
	}
	magic := binary.LittleEndian.Uint16(p[24:26])
	valid := (magic == 0x20b && opt >= 112 || magic == 0x10b && opt >= 96) && flags&pe.IMAGE_FILE_EXECUTABLE_IMAGE != 0 && flags&pe.IMAGE_FILE_DLL == 0
	return machine, valid, valid && machine == pe.IMAGE_FILE_MACHINE_AMD64 && magic == 0x20b
}

func artifactReady(dir string, j Job) bool {
	if j.ArtifactSHA == "" {
		return true
	}
	b, e := readRegular(filepath.Join(dir, "ARTIFACT_"+j.ArtifactSHA+".exe"), 128*1024*1024)
	return e == nil && digest(b) == j.ArtifactSHA
}

type pending struct {
	name string
	j    Job
	raw  []byte
}

func pendingJobs(dir, claims string, now time.Time) ([]pending, error) {
	return pendingJobsFor(dir, claims, now, false)
}
func pendingJobsFor(dir, claims string, now time.Time, sandbox bool) ([]pending, error) {
	mode := "auto"
	if sandbox {
		mode = "sandbox"
	}
	return pendingJobsMode(dir, claims, now, mode)
}
func pendingJobsMode(dir, claims string, now time.Time, mode string) ([]pending, error) {
	if _, e := checkedDir(dir); e != nil {
		return nil, e
	}
	f, e := os.Open(dir)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	entries, e := f.ReadDir(4097)
	if e != nil && e != io.EOF {
		return nil, e
	}
	if len(entries) > 4096 {
		return nil, errors.New("Austauschordner: Wartung erforderlich")
	}
	var list []pending
	ids := map[string]bool{}
	conflicts := map[string]bool{}
	for _, en := range entries {
		n := en.Name()
		if n != jobName && !jobFileRE.MatchString(n) {
			continue
		}
		b, e := readJobFile(dir, n)
		if e != nil {
			continue
		}
		j, e := validate(b, now)
		if e != nil || n != jobName && n != "JOB_"+j.ID+".json" {
			continue
		}
		if _, e = os.Lstat(resultPath(dir, j)); !os.IsNotExist(e) {
			continue
		}
		if _, e = os.Lstat(filepath.Join(claims, j.ID+".claim")); !os.IsNotExist(e) {
			continue
		}
		if ids[j.ID] {
			conflicts[j.ID] = true
		}
		ids[j.ID] = true
		kind := "auto"
		if j.Operation == "SANDBOX_EXE" {
			kind = "sandbox"
		}
		if (j.Schema == 3 && j.Operation != "INVENTORY" || j.Schema == 4) {
			kind = "local"
		}
		if kind != mode {
			continue
		}
		if j.ArtifactSHA != "" {
			if !artifactReady(dir, j) {
				continue
			}
		}
		list = append(list, pending{n, j, b})
	}
	filtered := list[:0]
	for _, p := range list {
		if !conflicts[p.j.ID] {
			filtered = append(filtered, p)
		}
	}
	sort.Slice(filtered, func(i, k int) bool {
		if filtered[i].j.Created.Equal(filtered[k].j.Created) {
			return filtered[i].j.ID < filtered[k].j.ID
		}
		return filtered[i].j.Created.Before(filtered[k].j.Created)
	})
	return filtered, nil
}
func processPending(dir, claims, outbox string, p pending) error {
	return processApproved(context.Background(), dir, claims, outbox, p, false)
}
func processApproved(ctx context.Context, dir, claims, outbox string, p pending, sandboxApproved bool) error {
	return processWithLocal(ctx, dir, claims, outbox, p, sandboxApproved, nil)
}
func processWithLocal(ctx context.Context, dir, claims, outbox string, p pending, sandboxApproved bool, local func(Job, []byte) Result) error {
	if _, e := checkedDir(dir); e != nil {
		return e
	}
	b, e := readJobFile(dir, p.name)
	if e != nil || !bytes.Equal(b, p.raw) {
		return errors.New("Auftrag geaendert")
	}
	j, e := validate(b, time.Now())
	if e != nil {
		return e
	}
	if j.ArtifactSHA != "" && !artifactReady(dir, j) {
		return errors.New("Artefakt noch nicht vollstaendig oder Hash stimmt nicht")
	}
	if (j.Schema == 3 && j.Operation != "INVENTORY" || j.Schema == 4) && local == nil {
		return errors.New("Lokale Werkzeugfreigabe erforderlich")
	}
	if j.Operation == "SANDBOX_EXE" && !sandboxApproved {
		return errors.New("Sandbox erfordert lokale Einzel-Freigabe")
	}
	if _, e = os.Lstat(resultPath(dir, j)); !os.IsNotExist(e) {
		return errors.New("Ergebnis bereits vorhanden")
	}
	f, e := os.OpenFile(filepath.Join(claims, j.ID+".claim"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.WriteString(digest(b))
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	var r Result
	if (j.Schema == 3 && j.Operation != "INVENTORY" || j.Schema == 4) {
		r = local(j, b)
	} else if j.Operation == "INVENTORY" {
		r = inventoryResult(j, b)
	} else if j.Operation == "INSPECT_EXE" {
		r = inspectExecutable(dir, j, b)
	} else if j.Operation == "SANDBOX_EXE" {
		r = sandboxExecutableCtx(ctx, dir, j, b)
	} else {
		r = execute(j, b)
	}
	if e = saveResult(outbox, j, r); e != nil {
		return e
	}
	fmt.Println("Ergebnis", j.ID, r.Status, "(lokal gespeichert)")
	return deliver(dir, outbox, filepath.Base(resultPath(dir, j)))
}
func deliver(dir, outbox, name string) error {
	if _, e := checkedDir(dir); e != nil {
		return e
	}
	b, e := readRegular(filepath.Join(outbox, name), 65536)
	if e != nil {
		return e
	}
	target := filepath.Join(dir, name)
	if old, e := readRegular(target, 65536); e == nil {
		if bytes.Equal(b, old) {
			return nil
		}
		return errors.New("Ergebniskonflikt; nicht ueberschrieben")
	} else if !os.IsNotExist(e) {
		return e
	}
	return publish(dir, name, b)
}

// recoverInterrupted reports PowerShell jobs that were started but never got a
// result: TestLab was closed, or Windows restarted or lost power while the job
// ran (an installer that reboots, for example). They are never run again.
func recoverInterrupted(dir, claims, outbox string) int {
	if _, e := checkedDir(dir); e != nil {
		return 0
	}
	entries, e := os.ReadDir(claims)
	if e != nil {
		return 0
	}
	count := 0
	for _, en := range entries {
		id, ok := strings.CutSuffix(en.Name(), ".claim")
		if !ok || !uuidRE.MatchString(id) {
			continue
		}
		key := Job{ID: id}
		if _, e = os.Lstat(resultPath(outbox, key)); !os.IsNotExist(e) {
			continue
		}
		if _, e = os.Lstat(resultPath(dir, key)); !os.IsNotExist(e) {
			continue
		}
		claim, e := readRegular(filepath.Join(claims, en.Name()), 128)
		if e != nil {
			continue
		}
		for _, name := range []string{"JOB_" + id + ".json", jobName} {
			raw, e := readJobFile(dir, name)
			if e != nil || digest(raw) != string(claim) {
				continue
			}
			// The job may have expired meanwhile, so it is not validated again.
			// The claim proves these are the bytes that were accepted.
			var j Job
			if json.Unmarshal(raw, &j) != nil || j.ID != id || j.Schema != 4 || j.Administrator == nil || j.ReturnOutput == nil {
				break
			}
			r := psRejected(j, raw, "FAILED", "INTERRUPTED: the job started, but TestLab or Windows stopped before the result was saved. It is not run again.")
			if *j.ReturnOutput {
				if b := partialLog(filepath.Join(filepath.Dir(claims), "powershell"), id); b != nil {
					if _, utf := psWrap(j.Script); !utf {
						b = oemToUTF8(b)
					}
					output := "OUTPUT_" + id + ".txt"
					if publish(dir, output, bytes.ToValidUTF8(b, []byte("?"))) == nil {
						r.Details["output_file"] = output
						r.Details["output_partial"] = "true"
					}
				}
			}
			if saveResult(outbox, j, r) == nil {
				count++
				_ = deliver(dir, outbox, filepath.Base(resultPath(dir, j)))
			}
			break
		}
	}
	return count
}

// partialLog finds what an unfinished job had already printed.
func partialLog(root, id string) []byte {
	name := "PS_" + id + ".log"
	paths := []string{filepath.Join(root, name)}
	stages, _ := filepath.Glob(filepath.Join(root, "admin-*", name))
	for _, p := range append(paths, stages...) {
		if b, e := readRegular(p, 2<<20); e == nil {
			return b
		}
	}
	return nil
}

var resultRE = regexpResult()

func retryOutbox(dir, outbox string) {
	if _, e := checkedDir(dir); e != nil {
		return
	}
	entries, e := os.ReadDir(outbox)
	if e != nil {
		return
	}
	for _, en := range entries {
		n := en.Name()
		if !resultRE(n) {
			continue
		}
		if _, e = os.Lstat(filepath.Join(dir, n)); !os.IsNotExist(e) {
			continue
		}
		b, e := readRegular(filepath.Join(outbox, n), 65536)
		if e != nil {
			continue
		}
		var r Result
		if json.Unmarshal(b, &r) != nil || n != "RESULT_"+r.ID+".json" {
			continue
		}
		matched := false
		for _, jobFile := range []string{"JOB_" + r.ID + ".json", jobName} {
			raw, e := readJobFile(dir, jobFile)
			if e != nil || digest(raw) != r.JobSHA {
				continue
			}
			var j Job
			if json.Unmarshal(raw, &j) == nil && j.ID == r.ID && j.Nonce == r.Nonce {
				matched = true
				break
			}
		}
		if matched {
			if e = deliver(dir, outbox, n); e == nil {
				fmt.Println("Ergebnis erneut bereitgestellt:", n)
			}
		}
	}
}
func regexpResult() func(string) bool {
	return func(n string) bool {
		return strings.HasPrefix(n, "RESULT_") && strings.HasSuffix(n, ".json") && uuidRE.MatchString(strings.TrimSuffix(strings.TrimPrefix(n, "RESULT_"), ".json"))
	}
}
func runAuto(ctx context.Context, dir string, interval time.Duration, approvals ...func(context.Context, pending) bool) error {
	claims, outbox, e := stateDirs()
	if e != nil {
		return e
	}
	fmt.Println("AUTO aktiv: PING, SMOKE_TEST, INSPECT_EXE. Sandbox-Start nur nach Einzel-Freigabe. Ctrl+C beendet.")
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	lastErr := ""
	declined := map[string]bool{}
	sandboxUsed := false
	for {
		if ctx.Err() != nil {
			return nil
		}
		retryOutbox(dir, outbox)
		jobs, e := pendingJobs(dir, claims, time.Now())
		if e != nil {
			if e.Error() != lastErr {
				fmt.Println("Warte auf Austauschordner:", e)
				lastErr = e.Error()
			}
		} else {
			lastErr = ""
			for _, p := range jobs {
				if ctx.Err() != nil {
					return nil
				}
				if e = processPending(dir, claims, outbox, p); e != nil {
					fmt.Println("Auftrag/Transfer nicht abgeschlossen:", p.j.ID, e)
				}
			}
		}
		if len(approvals) > 0 && !sandboxUsed && ctx.Err() == nil {
			jobs, e := pendingJobsFor(dir, claims, time.Now(), true)
			if e == nil {
				for _, p := range jobs {
					if declined[p.j.ID] {
						continue
					}
					if approvals[0](ctx, p) {
						if ctx.Err() != nil {
							return nil
						}
						sandboxUsed = true
						if e = processApproved(ctx, dir, claims, outbox, p, true); e != nil {
							fmt.Println("Sandbox-Auftrag:", e)
						}
						fmt.Println("Sandbox lokal schliessen. Weitere Sandbox-Starts erfordern neue Sitzung.")
						break
					}
					declined[p.j.ID] = true
				}
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
func runMenu(in *bufio.Reader) error {
	fmt.Println("Gratzl Software TestLab", version)
	fmt.Println("Enter / 2 = AUTO; 1 = Einzelauftrag (manuell)")
	s, e := readLine(in)
	if e != nil {
		return e
	}
	if s == "1" {
		return run(in)
	}
	if s != "2" && s != "" {
		return errors.New("Keine Auswahl")
	}
	var roots []string
	if home, e := os.UserHomeDir(); e == nil {
		roots = append(roots, filepath.Join(home, "Google Drive"))
	}
	roots = append(roots, driveRoots()...)
	dir, e := chooseDir(in, discover(roots))
	if e != nil {
		return e
	}
	fmt.Println("AUTO ueberwacht nur diesen Ordner. PING/SMOKE_TEST/INSPECT_EXE automatisch; Sandbox nur mit JA. Keine Host-Installation.")
	fmt.Print("AUTO eingeben, um diese Sitzung zu erlauben: ")
	s, e = readLine(in)
	if e != nil || s != "AUTO" {
		return errors.New("Nicht freigegeben")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	return runAuto(ctx, dir, 3*time.Second, func(ctx context.Context, p pending) bool {
		fmt.Printf("\nNeuer Sandbox-Auftrag: %s\nJob SHA-256: %s\nArtefakt SHA-256: %s\n", p.j.ID, digest(p.raw), p.j.ArtifactSHA)
		fmt.Println("Nur bekannte, freigegebene Software in isolierter Sandbox starten. Kein Host-Start.")
		fmt.Print("JA = diesen Auftrag starten; anderes = ueberspringen: ")
		ch := make(chan string, 1)
		go func() { s, _ := readLine(in); ch <- s }()
		select {
		case <-ctx.Done():
			return false
		case s := <-ch:
			return s == "JA"
		}
	})
}
