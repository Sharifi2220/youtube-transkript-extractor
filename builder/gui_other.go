//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func hideCommand(c *exec.Cmd) {}
func guiMain()                { fmt.Println("Windows 10/11 erforderlich.") }
