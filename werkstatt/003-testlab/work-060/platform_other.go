//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func unsafeLink(st os.FileInfo) bool      { return st.Mode()&os.ModeSymlink != 0 }
func driveRoots() []string                { return nil }
func moveNoReplace(src, dst string) error { return os.Link(src, dst) }
func configureProbe(c *exec.Cmd)          {}
func configureInstall(c *exec.Cmd)        {}
func main()                               { consoleMain() }
func verifiedWingetAlias(p string) bool   { return false }
func oemToUTF8(b []byte) []byte           { return b }
