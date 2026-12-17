package main

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Trust anchor must be enrolled locally, outside the synchronized directory.
// A signature authenticates exact bytes and product/version, not Windows compatibility.
func updateMessage(name, hash string) []byte {
	return []byte("GRAETZL_TESTLAB_UPDATE_V1\n" + name + "\n" + hash + "\n")
}
func parseUpdateKey(s string) (ed25519.PublicKey, error) {
	if !nonceRE.MatchString(s) {
		return nil, errors.New("Ungültiger öffentlicher Update-Schlüssel")
	}
	b, e := hex.DecodeString(s)
	if e != nil || len(b) != ed25519.PublicKeySize {
		return nil, errors.New("Ungültiger öffentlicher Update-Schlüssel")
	}
	return ed25519.PublicKey(b), nil
}
func verifiedSignature(name string, raw []byte, key ed25519.PublicKey) (string, error) {
	v, ok := releaseVersion(name)
	if !ok || !newer(v, currentRelease()) || len(key) != ed25519.PublicKeySize || len(raw) != 194 {
		return "", errors.New("Ungültiger Update-Vertrag")
	}
	hash, sig, _ := strings.Cut(string(raw), "\n")
	if !nonceRE.MatchString(hash) || len(sig) != 129 || sig[128] != '\n' {
		return "", errors.New("Ungültige Signaturdatei")
	}
	b, e := hex.DecodeString(sig[:128])
	if e != nil || !ed25519.Verify(key, updateMessage(name, hash), b) {
		return "", errors.New("Update-Signatur ungültig")
	}
	return hash, nil
}
func signedUpdate(dir, name string, key ed25519.PublicKey) ([]byte, string, error) {
	if _, e := checkedDir(dir); e != nil {
		return nil, "", e
	}
	v, ok := releaseVersion(name)
	if !ok || !newer(v, currentRelease()) {
		return nil, "", errors.New("Ungültige Update-Version")
	}
	raw, e := readRegular(filepath.Join(dir, name+".sig"), 194)
	if e != nil {
		return nil, "", e
	}
	h, e := verifiedSignature(name, raw, key)
	if e != nil {
		return nil, "", e
	}
	b, e := verifiedUpdate(dir, name, h)
	return b, h, e
}
func trustKeyPath() (string, error) {
	c, _, e := stateDirs()
	if e != nil {
		return "", e
	}
	return filepath.Join(filepath.Dir(c), "update-publisher-v1.pub"), nil
}
func loadUpdateKey() (ed25519.PublicKey, error) {
	p, e := trustKeyPath()
	if e != nil {
		return nil, e
	}
	b, e := readRegular(p, 64)
	if e != nil {
		return nil, e
	}
	return parseUpdateKey(string(b))
}

// Never replace an enrolled key silently. Rotation is a separate local operation.
func enrollUpdateKey(s string) error {
	if _, e := parseUpdateKey(s); e != nil {
		return e
	}
	p, e := trustKeyPath()
	if e != nil {
		return e
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.WriteString(s)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		_ = os.Remove(p)
	}
	return e
}

// A forged higher-version file cannot hide a valid signed update.
func availableTrustedUpdate(dir string) (string, error) {
	key, e := loadUpdateKey()
	if os.IsNotExist(e) {
		return availableUpdate(dir)
	}
	if e != nil {
		return "", e
	}
	return selectUpdate(dir, func(n string) bool {
		raw, e := readRegular(filepath.Join(dir, n+".sig"), 194)
		if e != nil {
			return false
		}
		_, e = verifiedSignature(n, raw, key)
		return e == nil
	})
}
