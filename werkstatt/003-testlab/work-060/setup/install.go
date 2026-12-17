package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
)

const version = "0.6.0"

func sha(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func ensureDir(p string) error {
	if !filepath.IsAbs(p) {
		return errors.New("Zielpfad nicht absolut")
	}
	st, e := os.Lstat(p)
	if e == nil {
		if !st.IsDir() || unsafeFile(st) {
			return errors.New("Unsicherer Zielordner")
		}
		if filepath.Dir(p) != p {
			return ensureExisting(filepath.Dir(p))
		}
		return nil
	}
	if !os.IsNotExist(e) {
		return e
	}
	parent := filepath.Dir(p)
	if parent == p {
		return e
	}
	if e = ensureDir(parent); e != nil {
		return e
	}
	if e = os.Mkdir(p, 0700); e != nil && !os.IsExist(e) {
		return e
	}
	return ensureExisting(p)
}
func ensureExisting(p string) error {
	for {
		st, e := os.Lstat(p)
		if e != nil {
			return e
		}
		if !st.IsDir() || unsafeFile(st) {
			return errors.New("Unsicherer Zielordner")
		}
		q := filepath.Dir(p)
		if q == p {
			return nil
		}
		p = q
	}
}
func verifyFile(p, expected string) error {
	st, e := os.Lstat(p)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() || unsafeFile(st) || st.Size() > 32*1024*1024 {
		return errors.New("Unsichere Zieldatei")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return e
	}
	if sha(b) != expected {
		return errors.New("Vorhandene Datei unterscheidet sich; nicht überschrieben")
	}
	return nil
}
func installPayload(root string, payload []byte, expected string) (string, error) {
	if len(payload) == 0 || sha(payload) != expected {
		return "", errors.New("Setup-Nutzlast beschädigt")
	}
	if !filepath.IsAbs(root) {
		return "", errors.New("Lokaler Zielordner fehlt")
	}
	dir := filepath.Join(root, "Programs", "GraetzlTestLab", version)
	if e := ensureDir(dir); e != nil {
		return "", e
	}
	target := filepath.Join(dir, "GraetzlTestLab.exe")
	if e := verifyFile(target, expected); e == nil {
		return target, nil
	} else if !os.IsNotExist(e) {
		return "", e
	}
	f, e := os.CreateTemp(dir, ".setup-*.tmp")
	if e != nil {
		return "", e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, e = f.Write(payload)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return "", e
	}
	if ce != nil {
		return "", ce
	}
	if e = verifyFile(tmp, expected); e != nil {
		return "", e
	}
	if e = ensureExisting(dir); e != nil {
		return "", e
	}
	if e = publishNew(tmp, target); e != nil {
		return "", e
	}
	if e = verifyFile(target, expected); e != nil {
		return "", e
	}
	return target, nil
}

// Release-managed predecessor identities: never recursively remove directories,
// never touch settings, queues, other products or an unrecognized binary.
var predecessors = map[string]string{
	"0.3.2": "efc11c2018d4d51336cac9bbcd91d269b1143024ef17a3628d6d4eb2810151d3",
	"0.3.1": "ea9dfda9104334eed8fc3deb8a0c37d1b5d83296651b1143cb5c023501b2b132",
	"0.3.0": "3e42e2e657d6134fc12fd899e486674745540245952be9b7d5b0c62f3c9ec3d4",
}

func predecessorPath(root, v string) string {
	return filepath.Join(root, "Programs", "GraetzlTestLab", v, "GraetzlTestLab.exe")
}
func removePredecessor(root, v, expected string) error {
	p := predecessorPath(root, v)
	if _, err := os.Lstat(p); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	if err := ensureExisting(filepath.Dir(p)); err != nil {
		return err
	}
	if err := verifyFile(p, expected); err != nil {
		return err
	}
	if err := os.Remove(p); err != nil {
		return err
	}
	// An empty release directory may be removed; other files are preserved.
	_ = os.Remove(filepath.Dir(p))
	return nil
}
