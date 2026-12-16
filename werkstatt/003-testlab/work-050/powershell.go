package main

import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "encoding/binary"
 "encoding/hex"
 "strings"
 "time"
 "unicode"
 "unicode/utf16"
 "unicode/utf8"
)

// Schema 4 always requires a separate local PowerShell authorization. No command allowlist.
func validPowerShellJob(j Job, fields map[string]bool) bool {
 if j.Operation != "POWERSHELL" || !fields["script"] || j.Administrator == nil || j.ReturnOutput == nil ||
  len(j.Script) == 0 || len(j.Script) > 6000 || !utf8.ValidString(j.Script) { return false }
 for _, r := range j.Script {
  if unicode.IsControl(r) && r != '\r' && r != '\n' && r != '\t' || unicode.Is(unicode.Cf,r) {return false}
 }
 return !fields["session"] || nonceRE.MatchString(j.Session)
}
func psEncoded(script string) string {
 u := utf16.Encode([]rune(script))
 b := make([]byte,len(u)*2)
 for i,v := range u { binary.LittleEndian.PutUint16(b[i*2:],v) }
 return base64.StdEncoding.EncodeToString(b)
}
func newPSSession() (string,error) {
 var b [32]byte
 _, e := rand.Read(b[:]); return hex.EncodeToString(b[:]),e
}
func psMessage(raw []byte) []byte {
 return append([]byte("GRAETZL_TESTLAB_PS_JOB_V1\n"),raw...)
}
func signedPowerShell(j Job, raw, signature []byte, key ed25519.PublicKey, session string, deadline, now time.Time) bool {
 if j.Schema != 4 || j.Administrator == nil || *j.Administrator || session == "" || j.Session != session || !now.Before(deadline) || j.Expires.After(deadline) || !now.Before(j.Expires) || len(key) != ed25519.PublicKeySize {return false}
 b,e:=hex.DecodeString(strings.TrimSpace(string(signature)))
 return e==nil && len(b)==ed25519.SignatureSize && ed25519.Verify(key,psMessage(raw),b)
}
func psBaseResult(j Job,raw []byte) Result {
 r:=execute(j,raw); r.Schema=4
 r.Checks=map[string]bool{"job_validated":true}
 r.Details=map[string]string{"script_sha256":digest([]byte(j.Script))}
 r.Note="PowerShell exit status is an observation, not proof of correctness."
 return r
}
func psRejected(j Job,raw []byte,status,reason string) Result {
 r:=psBaseResult(j,raw);r.Details["reason"]=reason;resultStatus(&r,status,3,time.Now());return r
}
