package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func signedFixture(t *testing.T, name string, b []byte) (ed25519.PublicKey, []byte) {
	t.Helper()
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	h := digest(b)
	return pub, []byte(h + "\n" + hex.EncodeToString(ed25519.Sign(priv, updateMessage(name, h))) + "\n")
}
func TestSignedUpdateRejectsTamperAndWrongPublisher(t *testing.T) {
	d, _, _ := env(t)
	name := "Graetzl_TestLab_Setup_0.6.1_Windows_x64.exe"
	pub, sig := signedFixture(t, name, guestBinary)
	p := filepath.Join(d, name)
	if e := os.WriteFile(p, guestBinary, 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p+".sig", sig, 0600); e != nil {
		t.Fatal(e)
	}
	if _, h, e := signedUpdate(d, name, pub); e != nil || h != digest(guestBinary) {
		t.Fatal(h, e)
	}
	wrong, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, _, e := signedUpdate(d, name, wrong); e == nil {
		t.Fatal("wrong publisher accepted")
	}
	if _, e := verifiedSignature("Graetzl_TestLab_Setup_0.6.2_Windows_x64.exe", sig, pub); e == nil {
		t.Fatal("version substitution")
	}
	if _, e := verifiedSignature("Graetzl_TestLab_Setup_0.4.0_Windows_x64.exe", sig, pub); e == nil {
		t.Fatal("downgrade")
	}
	if _, e := verifiedSignature(name, append(sig, 'x'), pub); e == nil {
		t.Fatal("trailing bytes")
	}
	if e := os.WriteFile(p, []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, e := signedUpdate(d, name, pub); e == nil {
		t.Fatal("tampered payload")
	}
}
func TestUpdateKeyEnrollmentCannotOverwrite(t *testing.T) {
	env(t)
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	s := hex.EncodeToString(pub)
	if e := enrollUpdateKey(s); e != nil {
		t.Fatal(e)
	}
	if e := enrollUpdateKey(strings.Repeat("a", 64)); e == nil {
		t.Fatal("replaced trust")
	}
	got, e := loadUpdateKey()
	if e != nil || !pub.Equal(got) {
		t.Fatal(e)
	}
}

func TestSignedDiscoveryIgnoresForgedHigherVersion(t *testing.T) {
	d, _, _ := env(t)
	name := "Graetzl_TestLab_Setup_0.6.1_Windows_x64.exe"
	pub, sig := signedFixture(t, name, guestBinary)
	if e := enrollUpdateKey(hex.EncodeToString(pub)); e != nil {
		t.Fatal(e)
	}
	for _, n := range []string{name, "Graetzl_TestLab_Setup_9.9.9_Windows_x64.exe"} {
		if e := os.WriteFile(filepath.Join(d, n), guestBinary, 0600); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.WriteFile(filepath.Join(d, name+".sig"), sig, 0600); e != nil {
		t.Fatal(e)
	}
	if got, e := availableTrustedUpdate(d); e != nil || got != name {
		t.Fatal(got, e)
	}
}
