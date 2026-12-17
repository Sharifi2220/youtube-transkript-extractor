package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
 "unicode/utf8"
)

const version = "0.6.0-work"
const jobName = "TESTLAB_JOB.json"
const folderName = "GRAETZL_TESTLAB_EXCHANGE"

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var jobFileRE = regexp.MustCompile(`^JOB_[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.json$`)
var nonceRE = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Job struct {
	Schema      int       `json:"schema_version"`
	Project     string    `json:"project_id"`
	ID          string    `json:"job_id"`
	Operation   string    `json:"operation"`
	Nonce       string    `json:"nonce"`
	InputSHA    string    `json:"input_sha256"`
	Created     time.Time `json:"created_at_utc"`
	Expires     time.Time `json:"expires_at_utc"`
	Timeout     int       `json:"timeout_seconds"`
	ArtifactSHA string    `json:"artifact_sha256,omitempty"`
	ToolID      string    `json:"tool_id,omitempty"`
	ToolVersion string    `json:"tool_version,omitempty"`
	AppSHA      string    `json:"app_sha256,omitempty"`
 Script string `json:"script,omitempty"`
 Administrator *bool `json:"administrator,omitempty"`
 ReturnOutput *bool `json:"return_output,omitempty"`
 Session string `json:"session,omitempty"`
}
type Result struct {
	Schema      int               `json:"schema_version"`
	ID          string            `json:"job_id"`
	Operation   string            `json:"operation"`
	Nonce       string            `json:"nonce"`
	JobSHA      string            `json:"job_sha256"`
	InputSHA    string            `json:"input_sha256"`
	Version     string            `json:"runner_version"`
	GOOS        string            `json:"os"`
	Arch        string            `json:"arch"`
	Started     time.Time         `json:"started_at_utc"`
	Ended       time.Time         `json:"ended_at_utc"`
	Duration    int64             `json:"duration_ms"`
	Status      string            `json:"status"`
	ExitCode    int               `json:"exit_code"`
	Checks      map[string]bool   `json:"checks"`
	Note        string            `json:"note"`
	ArtifactSHA string            `json:"artifact_sha256,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validate(data []byte, now time.Time) (Job, error) {
	var j Job
	if len(data) > 8192 || !utf8.Valid(data) {
		return j, errors.New("Auftrag zu gross")
	}
	// Require exact, unique keys. encoding/json alone accepts duplicates and case variants.
	fields := map[string]bool{"schema_version": false, "project_id": false, "job_id": false, "operation": false, "nonce": false, "input_sha256": false, "created_at_utc": false, "expires_at_utc": false, "timeout_seconds": false}
	scan := json.NewDecoder(bytes.NewReader(data))
	start, err := scan.Token()
	if err != nil || start != json.Delim('{') {
		return j, errors.New("JSON-Objekt erwartet")
	}
	for scan.More() {
		tok, err := scan.Token()
		if err != nil {
			return j, errors.New("JSON-Schluessel ungueltig")
		}
		key, ok := tok.(string)
		if key == "artifact_sha256" || key == "tool_id" || key == "tool_version" || key == "app_sha256" || key == "script" || key == "administrator" || key == "return_output" || key == "session" {
			if _, exists := fields[key]; !exists {
				fields[key] = false
			}
		}
		seen, known := fields[key]
		if !ok || !known || seen {
			return j, errors.New("Unbekannter oder doppelter JSON-Schluessel")
		}
		fields[key] = true
		var v json.RawMessage
		if scan.Decode(&v) != nil {
			return j, errors.New("JSON-Wert ungueltig")
		}
	}
	if _, err := scan.Token(); err != nil {
		return j, errors.New("JSON-Objekt unvollstaendig")
	}
	for _, seen := range fields {
		if !seen {
			return j, errors.New("Pflichtfeld fehlt")
		}
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&j); err != nil {
		return j, errors.New("Ungueltiges JSON oder unbekanntes Feld")
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return j, errors.New("Zusaetzlicher JSON-Inhalt")
	}
	if (j.Schema != 1 && j.Schema != 2 && j.Schema != 3 && j.Schema != 4) || j.Project != "GRAETZL_TESTLAB" || !uuidRE.MatchString(j.ID) || !nonceRE.MatchString(j.Nonce) {
		return j, errors.New("Ungueltiger Projekt-/Auftragsschluessel")
	}
	if j.Schema != 2 && fields["artifact_sha256"] {
		return j, errors.New("Artefakt nur in Schema 2")
	}
	if j.Schema == 2 && ((j.Operation != "INSPECT_EXE" && j.Operation != "SANDBOX_EXE") || !nonceRE.MatchString(j.ArtifactSHA)) {
		return j, errors.New("Schema 2: INSPECT_EXE oder SANDBOX_EXE mit SHA-256")
	}
	if j.Schema == 1 && j.Operation != "PING" && j.Operation != "SMOKE_TEST" {
		return j, errors.New("Operation nicht erlaubt")
	}
	if j.Schema != 3 && (fields["tool_id"] || fields["tool_version"] || fields["app_sha256"]) {
		return j, errors.New("Werkzeugfelder nur Schema 3")
	}
	if j.Schema == 3 && !validToolJob(j, fields) {
		return j, errors.New("Werkzeugprofil ungueltig")
	}
	if j.Schema == 4 {
  if !validPowerShellJob(j, fields) { return j, errors.New("PowerShell-Auftrag ungueltig") }
 } else if fields["script"] || fields["administrator"] || fields["return_output"] || fields["session"] {
  return j, errors.New("PowerShell-Felder nur Schema 4")
 }
 if digest([]byte(j.Nonce)) != j.InputSHA {
		return j, errors.New("Eingabe-Pruefsumme falsch")
	}
	if j.Created.IsZero() || j.Expires.IsZero() || j.Created.After(now.Add(5*time.Minute)) || !j.Expires.After(now) || !j.Expires.After(j.Created) || j.Expires.Sub(j.Created) > 7*24*time.Hour {
		return j, errors.New("Auftrag abgelaufen oder Zeit ungueltig")
	}
	maxTimeout := 30
	if j.Operation == "SANDBOX_EXE" {
		maxTimeout = 180
	}
	if j.Operation == "INSTALL_REQUEST" {
		maxTimeout = 900
	}
	if j.Operation == "POWERSHELL" {
		maxTimeout = 3600
	}
	if j.Timeout < 1 || j.Timeout > maxTimeout {
		return j, errors.New("Zeitlimit ungueltig")
	}
	return j, nil
}
func readJob(dir string) ([]byte, error) { return readJobFile(dir, jobName) }
func readJobFile(dir, name string) ([]byte, error) {
	if name != jobName && !jobFileRE.MatchString(name) {
		return nil, errors.New("Unzulaessiger Auftragsdateiname")
	}
	p := filepath.Join(dir, name)
	st, e := os.Lstat(p)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || unsafeLink(st) || st.Size() > 8192 {
		return nil, errors.New("Auftragsdatei nicht regulaer oder zu gross")
	}
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !opened.Mode().IsRegular() || !os.SameFile(st, opened) {
		return nil, errors.New("Auftragsdatei wurde ausgetauscht")
	}
	b, e := io.ReadAll(io.LimitReader(f, 8193))
	if e == nil && len(b) > 8192 {
		return nil, errors.New("Auftrag zu gross")
	}
	return b, e
}
func smoke(nonce string) map[string]bool {
	c := map[string]bool{"local_write_read": false, "negative_control": false}
	dir, e := os.MkdirTemp("", "graetzl-testlab-")
	if e != nil {
		return c
	}
	defer os.RemoveAll(dir)
	p := filepath.Join(dir, "probe.txt")
	if os.WriteFile(p, []byte(nonce), 0600) != nil {
		return c
	}
	b, e := os.ReadFile(p)
	if e == nil {
		c["local_write_read"] = string(b) == nonce
		c["negative_control"] = digest(b) != digest([]byte(nonce+"-wrong"))
	}
	return c
}
func execute(j Job, raw []byte) Result {
	start := time.Now()
	checks := map[string]bool{"challenge_hash": digest([]byte(j.Nonce)) == j.InputSHA}
	if j.Operation == "SMOKE_TEST" {
		for k, v := range smoke(j.Nonce) {
			checks[k] = v
		}
	}
	status, code := "PASSED", 0
	for _, v := range checks {
		if !v {
			status, code = "FAILED", 1
		}
	}
	dur := time.Since(start)
	if dur > time.Duration(j.Timeout)*time.Second {
		status, code = "TIMEOUT", 2
	}
	return Result{1, j.ID, j.Operation, j.Nonce, digest(raw), j.InputSHA, version, runtime.GOOS, runtime.GOARCH, start.UTC(), time.Now().UTC(), dur.Milliseconds(), status, code, checks, "Fixed built-in checks only; cloud readback required.", "", nil}
}
func resultPath(dir string, j Job) string { return filepath.Join(dir, "RESULT_"+j.ID+".json") }
func saveResult(dir string, j Job, r Result) error {
	b, e := json.MarshalIndent(r, "", "  ")
	if e != nil {
		return e
	}
	return publish(dir, filepath.Base(resultPath(dir, j)), append(b, '\n'))
}

// Write and sync temporary bytes first, then publish without replacing an existing result.
// A sync client may still delay or conflict; cloud readback is a separate gate.
func publish(dir, name string, b []byte) error {
	if filepath.Base(name) != name {
		return errors.New("Ungueltiger Dateiname")
	}
	f, e := os.CreateTemp(dir, ".testlab-*.tmp")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, e = f.Write(b)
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
	return moveNoReplace(tmp, filepath.Join(dir, name))
}
func checkedDir(s string) (string, error) {
	s = strings.Trim(strings.TrimSpace(s), `"`)
	if !filepath.IsAbs(s) {
		return "", errors.New("Bitte absoluten Ordnerpfad angeben")
	}
	s = filepath.Clean(s)
	if !strings.EqualFold(filepath.Base(s), folderName) {
		return "", errors.New("Nur der dedizierte TestLab-Austauschordner ist erlaubt")
	}
	for current := s; ; current = filepath.Dir(current) {
		st, e := os.Lstat(current)
		if e != nil {
			return "", e
		}
		if !st.IsDir() || unsafeLink(st) {
			return "", errors.New("Ordner oder uebergeordneter Pfad ist ein Link/Reparse-Point oder kein Ordner")
		}
		if filepath.Dir(current) == current {
			break
		}
	}
	return s, nil
}

const relativeProject = "10_Graetzl_Haustechnik"

func discover(roots []string) []string {
	var found []string
	seen := map[string]bool{}
	for _, root := range roots {
		for _, sub := range []string{"", "My Drive", "Meine Ablage"} {
			p := filepath.Join(root, sub, relativeProject, "07_BETRIEB", folderName)
			if dir, e := checkedDir(p); e == nil {
				k := dir
				if runtime.GOOS == "windows" {
					k = strings.ToLower(k)
				}
				if !seen[k] {
					seen[k] = true
					found = append(found, dir)
				}
			}
		}
	}
	return found
}
func readLine(in *bufio.Reader) (string, error) {
	s, e := in.ReadString('\n')
	if e != nil && len(s) == 0 {
		return "", e
	}
	return strings.TrimSpace(s), nil
}
func chooseDir(in *bufio.Reader, candidates []string) (string, error) {
	for {
		if len(candidates) == 1 {
			fmt.Println("Ordner gefunden:", candidates[0])
			fmt.Println("Enter = verwenden; alternativ anderen Pfad eingeben.")
		}
		if len(candidates) > 1 {
			for i, p := range candidates {
				fmt.Printf("%d: %s\n", i+1, p)
			}
		}
		fmt.Print("Ordnerpfad / Nummer (Q = Ende): ")
		s, e := readLine(in)
		if e != nil {
			return "", e
		}
		if strings.EqualFold(s, "Q") {
			return "", errors.New("Vom Nutzer beendet")
		}
		if s == "" && len(candidates) == 1 {
			s = candidates[0]
		}
		for i, p := range candidates {
			if s == fmt.Sprint(i+1) {
				s = p
				break
			}
		}
		dir, e := checkedDir(s)
		if e == nil {
			return dir, nil
		}
		fmt.Println("Ordner nicht erreichbar. Bitte Pfad korrigieren oder Q eingeben.", e)
	}
}

// Only the dedicated exchange directory is enumerated. Unknown files are ignored.
// The legacy TESTLAB_JOB.json is supported alongside immutable per-job filenames.
func selectJob(dir string, now time.Time) (string, Job, []byte, error) {
	var empty Job
	f, e := os.Open(dir)
	if e != nil {
		return "", empty, nil, e
	}
	defer f.Close()
	entries, e := f.ReadDir(1025)
	if e != nil && e != io.EOF {
		return "", empty, nil, e
	}
	if len(entries) > 1024 {
		return "", empty, nil, errors.New("Zu viele Dateien im Austauschordner; bitte Wartung pruefen")
	}
	var names []string
	for _, en := range entries {
		n := en.Name()
		if n == jobName || jobFileRE.MatchString(n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var name string
	var job Job
	var data []byte
	invalid := 0
	for _, n := range names {
		raw, e := readJobFile(dir, n)
		if e != nil {
			invalid++
			continue
		}
		j, e := validate(raw, now)
		if e != nil {
			invalid++
			continue
		}
		if n != jobName && n != "JOB_"+j.ID+".json" {
			invalid++
			continue
		}
		if _, e = os.Lstat(resultPath(dir, j)); !os.IsNotExist(e) {
			continue
		}
		if j.ArtifactSHA != "" && !artifactReady(dir, j) {
			continue
		}
		if name != "" {
			return "", empty, nil, errors.New("Mehrere offene Auftraege; Pilot erwartet genau einen")
		}
		name, job, data = n, j, raw
	}
	if name == "" {
		return "", empty, nil, fmt.Errorf("Kein neuer gueltiger Auftrag (ungueltige Dateien: %d). Drive-Synchronisierung pruefen", invalid)
	}
	return name, job, data, nil
}
func run(in *bufio.Reader) error {
	fmt.Println("Gratzl Software TestLab", version, "- privater Verbindungstest")
	fmt.Println("Keine Installation, keine Adminrechte, keine Shell-Befehle.")
	var roots []string
	if home, e := os.UserHomeDir(); e == nil {
		roots = append(roots, filepath.Join(home, "Google Drive"))
	}
	roots = append(roots, driveRoots()...)
	var dir, name string
	var raw []byte
	var j Job
	var e error
	for {
		dir, e = chooseDir(in, discover(roots))
		if e != nil {
			return e
		}
		name, j, raw, e = selectJob(dir, time.Now())
		if e == nil {
			break
		}
		fmt.Println("Kein ausfuehrbarer Auftrag:", e)
		fmt.Println("Nach Synchronisierung Pfad erneut waehlen oder Q eingeben.")
	}
	fmt.Printf("Auftrag: %s\nOperation: %s\nSHA-256: %s\n", j.ID, j.Operation, digest(raw))
	if j.ArtifactSHA != "" {
		fmt.Println("Artefakt SHA-256:", j.ArtifactSHA)
	}
	if j.Schema == 3 || j.Schema == 4 {
		return errors.New("Werkzeugauftrag nur in grafischer Oberflaeche")
	}
	if j.Operation == "SANDBOX_EXE" {
		fmt.Println("Nur isolierter Start in Windows Sandbox, kein Host-Start. Netzwerk aus. Sandbox danach lokal schliessen.")
	}
	fmt.Println("Nur Testdaten und Status werden im Austauschordner gespeichert.")
	fmt.Print("Jetzt genau diesen Auftrag ausfuehren? JA eingeben: ")
	s, e := in.ReadString('\n')
	if e != nil {
		return e
	}
	if strings.TrimSpace(s) != "JA" {
		return errors.New("Abgebrochen - nichts ausgefuehrt")
	}
	if _, e = validate(raw, time.Now()); e != nil {
		return e
	}
	if _, e = checkedDir(dir); e != nil {
		return e
	}
	fresh, e := readJobFile(dir, name)
	if e != nil || !bytes.Equal(raw, fresh) {
		return errors.New("Auftrag wurde geaendert oder ist nicht mehr lesbar")
	}
	if j.ArtifactSHA != "" && !artifactReady(dir, j) {
		return errors.New("Artefakt nicht vollstaendig oder geaendert")
	}
	// Local exclusive claim prevents parallel/repeated execution for this job on this PC.
	state, outbox, e := stateDirs()
	if e != nil {
		return e
	}
	claim, e := os.OpenFile(filepath.Join(state, j.ID+".claim"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return errors.New("Auftrag bereits lokal beansprucht oder Statusordner nicht schreibbar; neuer Auftrag erforderlich")
	}
	_, e = claim.WriteString(digest(raw))
	ce := claim.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	r := execute(j, raw)
	if j.Operation == "INSPECT_EXE" {
		r = inspectExecutable(dir, j, raw)
	} else if j.Operation == "SANDBOX_EXE" {
		r = sandboxExecutable(dir, j, raw)
	}

	if e = saveResult(outbox, j, r); e != nil {
		return fmt.Errorf("Lokales Ergebnis nicht gesichert: %w", e)
	}
	if _, e = checkedDir(dir); e != nil {
		return fmt.Errorf("Austauschordner nicht erreichbar; Ergebnis lokal erhalten: %w", e)
	}
	if e = saveResult(dir, j, r); e != nil {
		return fmt.Errorf("Ergebnis nicht uebertragen; lokale Kopie im pilot-outbox erhalten; keine erneute Ausfuehrung: %w", e)
	}
	fmt.Println("Lokales Ergebnis:", r.Status)
	fmt.Println("Datei:", filepath.Base(resultPath(dir, j)))
	fmt.Println("Google Drive muss noch synchronisieren. ChatGPT muss Ergebnis zuruecklesen.")
	if r.ExitCode != 0 {
		return errors.New("Mindestens eine Pruefung fehlgeschlagen")
	}
	return nil
}
func consoleMain() {
	in := bufio.NewReader(os.Stdin)
	code := 0
	if e := runMenu(in); e != nil {
		fmt.Println("STOP:", e)
		code = 1
	}
	fmt.Println("Enter zum Schliessen.")
	_, _ = in.ReadString('\n')
	os.Exit(code)
}
