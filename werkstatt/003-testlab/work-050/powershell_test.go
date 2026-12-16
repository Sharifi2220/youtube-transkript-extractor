package main

import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "strings"
 "testing"
 "time"
)
func psTestJob(now time.Time) Job {
 a,o:=false,false
 n:=strings.Repeat("a",64)
 return Job{Schema:4,Project:"GRAETZL_TESTLAB",ID:"12345678-1234-1234-1234-123456789abc",Operation:"POWERSHELL",Nonce:n,InputSHA:digest([]byte(n)),Created:now,Expires:now.Add(time.Minute),Timeout:20,Script:"Write-Output 'TestLab'",Administrator:&a,ReturnOutput:&o,Session:strings.Repeat("b",64)}
}
func TestPowerShellValidationAndSignature(t *testing.T) {
 now:=time.Now();j:=psTestJob(now)
 raw,_:=json.Marshal(j)
 v,e:=validate(raw,now);if e!=nil{t.Fatal(e)}
 pub,priv,_:=ed25519.GenerateKey(rand.Reader);sig:=[]byte(hex.EncodeToString(ed25519.Sign(priv,psMessage(raw))))
 if !signedPowerShell(v,raw,sig,pub,j.Session,now.Add(time.Hour),now){t.Fatal("valid signed job rejected")}
 if signedPowerShell(v,append(raw,' '),sig,pub,j.Session,now.Add(time.Hour),now){t.Fatal("modified job accepted")}
 if signedPowerShell(v,raw,sig,pub,"wrong",now.Add(time.Hour),now){t.Fatal("wrong session accepted")}
 if signedPowerShell(v,raw,sig,pub,j.Session,now,now){t.Fatal("expired session accepted")}
 *v.Administrator=true;if signedPowerShell(v,raw,sig,pub,j.Session,now.Add(time.Hour),now){t.Fatal("automatic admin accepted")}
 j.Administrator=nil;raw,_=json.Marshal(j);if _,e=validate(raw,now);e==nil{t.Fatal("missing explicit privilege mode")}
}
