//go:build windows

// The "automatic administrator" helper: an elevated copy of this program that
// lives only as long as TestLab runs. It is started once through Windows UAC
// and then receives jobs over a private pipe, so later jobs need no prompt.
package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const psPipePrefix = `\\.\pipe\GraetzlTestLab-`

type psHelperLink struct{ pipe, process syscall.Handle }

// helper is owned by the desktop loop goroutine.
var helper *psHelperLink

func pipeWrite(h syscall.Handle, b []byte) error {
	for len(b) > 0 {
		var n uint32
		if e := syscall.WriteFile(h, b, &n, nil); e != nil {
			return e
		}
		b = b[n:]
	}
	return nil
}
func pipeRead(h syscall.Handle, b []byte) error {
	for len(b) > 0 {
		var n uint32
		if e := syscall.ReadFile(h, b, &n, nil); e != nil {
			return e
		}
		if n == 0 {
			return errors.New("pipe closed")
		}
		b = b[n:]
	}
	return nil
}
func writeFrame(h syscall.Handle, b []byte) error {
	var n [4]byte
	binary.LittleEndian.PutUint32(n[:], uint32(len(b)))
	if e := pipeWrite(h, n[:]); e != nil {
		return e
	}
	return pipeWrite(h, b)
}
func readFrame(h syscall.Handle, max int) ([]byte, error) {
	var n [4]byte
	if e := pipeRead(h, n[:]); e != nil {
		return nil, e
	}
	size := int(binary.LittleEndian.Uint32(n[:]))
	if size <= 0 || size > max {
		return nil, errors.New("invalid frame")
	}
	b := make([]byte, size)
	return b, pipeRead(h, b)
}

func helperAlive() bool {
	if helper == nil {
		return false
	}
	if w, e := syscall.WaitForSingleObject(helper.process, 0); e != nil || w == 0 {
		stopHelper()
		return false
	}
	return true
}

// stopHelper closes the pipe; the helper then ends by itself.
func stopHelper() {
	if helper == nil {
		return
	}
	syscall.CloseHandle(helper.pipe)
	syscall.CloseHandle(helper.process)
	helper = nil
}

func startHelper() error {
	if helperAlive() {
		return nil
	}
	var n [16]byte
	if _, e := rand.Read(n[:]); e != nil {
		return e
	}
	name := psPipePrefix + hex.EncodeToString(n[:])
	wide, _ := syscall.UTF16PtrFromString(name)
	// duplex | first instance only; byte mode, no remote clients; one instance
	r, _, e := kernel32.NewProc("CreateNamedPipeW").Call(uintptr(unsafe.Pointer(wide)), 0x3|0x00080000, 0x8, 1, 1<<16, 1<<16, 0, 0)
	pipe := syscall.Handle(r)
	if pipe == syscall.InvalidHandle {
		return e
	}
	process, err := runElevated("--ps-helper "+name+" "+strconv.Itoa(os.Getpid()), 0)
	if err != nil {
		syscall.CloseHandle(pipe)
		return err
	}
	fail := func(err error) error {
		syscall.CloseHandle(pipe)
		syscall.CloseHandle(process)
		return err
	}
	connected := make(chan error, 1)
	go func() {
		ok, _, e := kernel32.NewProc("ConnectNamedPipe").Call(uintptr(pipe), 0)
		if ok == 0 && e != syscall.Errno(535) { // ERROR_PIPE_CONNECTED
			connected <- e
			return
		}
		connected <- nil
	}()
	deadline := time.Now().Add(30 * time.Second)
	for waiting := true; waiting; {
		select {
		case e := <-connected:
			if e != nil {
				return fail(e)
			}
			waiting = false
		case <-time.After(100 * time.Millisecond):
			w, _ := syscall.WaitForSingleObject(process, 0)
			if w == 0 || time.Now().After(deadline) {
				// Unblock the waiting ConnectNamedPipe, then give up.
				if c, e := syscall.CreateFile(wide, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0); e == nil {
					syscall.CloseHandle(c)
				}
				<-connected
				return fail(errors.New("administrator helper did not connect"))
			}
		}
	}
	var client uint32
	ok, _, e := kernel32.NewProc("GetNamedPipeClientProcessId").Call(uintptr(pipe), uintptr(unsafe.Pointer(&client)))
	want, _, _ := kernel32.NewProc("GetProcessId").Call(uintptr(process))
	if ok == 0 || uintptr(client) != want {
		return fail(errors.New("unexpected pipe client"))
	}
	helper = &psHelperLink{pipe, process}
	return nil
}

func runViaHelper(ctx context.Context, j Job, raw []byte, root string) Result {
	if !helperAlive() {
		return psRejected(j, raw, "FAILED", "Administrator helper is not running")
	}
	stage, e := os.MkdirTemp(root, "admin-")
	if e != nil {
		return psRejected(j, raw, "FAILED", e.Error())
	}
	lost := func(e error) Result {
		stopHelper()
		return psRejected(j, raw, "FAILED", "Administrator helper ended before returning a result: "+e.Error())
	}
	if e = writeFrame(helper.pipe, raw); e != nil {
		return lost(e)
	}
	if e = writeFrame(helper.pipe, []byte(stage)); e != nil {
		return lost(e)
	}
	// Cancel goes through a file: a synchronous pipe cannot read and write at once.
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		select {
		case <-ctx.Done():
			select {
			case <-finished:
			default:
				_ = publish(stage, "cancel", []byte("cancel"))
			}
		case <-finished:
		}
	}()
	b, e := readFrame(helper.pipe, 1<<20)
	if e != nil {
		return lost(e)
	}
	return elevatedResult(j, raw, stage, b)
}

// processImage returns the program file of a process.
func processImage(pid uint32) string {
	h, e := syscall.OpenProcess(0x1000, false, pid) // QUERY_LIMITED_INFORMATION
	if e != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	var p [32768]uint16
	n := uint32(len(p))
	ok, _, _ := kernel32.NewProc("QueryFullProcessImageNameW").Call(uintptr(h), 0, uintptr(unsafe.Pointer(&p[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(p[:n])
}

// psHelperMain is the elevated side: --ps-helper <pipe> <parent process id>.
func psHelperMain() {
	if len(os.Args) != 4 {
		return
	}
	if elevated, e := psElevated(); e != nil || !elevated {
		return
	}
	name := os.Args[2]
	parent, e := strconv.ParseUint(os.Args[3], 10, 32)
	if e != nil || !strings.HasPrefix(name, psPipePrefix) || len(name) != len(psPipePrefix)+32 {
		return
	}
	wide, _ := syscall.UTF16PtrFromString(name)
	// SECURITY_SQOS_PRESENT|SECURITY_IDENTIFICATION: the server may not act as us.
	h, e := syscall.CreateFile(wide, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0x00100000|0x00010000, 0)
	if e != nil {
		return
	}
	defer syscall.CloseHandle(h)
	// Accept jobs only from the TestLab that started us: same process id and
	// same program file.
	var server uint32
	ok, _, _ := kernel32.NewProc("GetNamedPipeServerProcessId").Call(uintptr(h), uintptr(unsafe.Pointer(&server)))
	self, e := os.Executable()
	if ok == 0 || e != nil || uint64(server) != parent || !strings.EqualFold(filepath.Clean(processImage(server)), filepath.Clean(self)) {
		return
	}
	for {
		raw, e := readFrame(h, 8192)
		if e != nil {
			return
		}
		stage, e := readFrame(h, 32768)
		if e != nil {
			return
		}
		j, err := validate(raw, time.Now())
		var r Result
		switch {
		case err != nil || j.Schema != 4 || !*j.Administrator:
			r = psRejected(j, raw, "FAILED", "Elevated helper refused the job")
		default:
			var ran bool
			if r, ran = runStaged(j, raw, string(stage)); !ran {
				r = psRejected(j, raw, "FAILED", "Elevated helper refused the stage folder")
			}
		}
		b, e := json.Marshal(r)
		if e != nil || writeFrame(h, b) != nil {
			return
		}
	}
}
