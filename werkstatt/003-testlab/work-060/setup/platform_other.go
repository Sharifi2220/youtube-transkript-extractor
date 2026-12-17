//go:build !windows

package main

import "os"

func unsafeFile(st os.FileInfo) bool   { return st.Mode()&os.ModeSymlink != 0 }
func publishNew(src, dst string) error { return os.Link(src, dst) }
