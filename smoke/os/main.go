package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

const childMarker = "GOQNX_SMOKE_CHILD"

func main() {
	if os.Getenv(childMarker) == "1" {
		fmt.Println("child environment received")
		return
	}
	if runtime.GOOS != "qnx" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		panic("expected qnx/amd64 or qnx/arm64")
	}

	dir, err := os.MkdirTemp("", "goqnx-os-")
	must(err)
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "proof")
	must(os.WriteFile(file, []byte("qnx"), 0600))
	data, err := os.ReadFile(file)
	must(err)
	if !bytes.Equal(data, []byte("qnx")) {
		panic("file contents differ")
	}
	must(os.Remove(file))

	self, err := os.Executable()
	must(err)
	command := exec.Command(self)
	command.Env = append(os.Environ(), childMarker+"=1")
	result, err := command.CombinedOutput()
	must(err)
	if string(result) != "child environment received\n" {
		panic("unexpected child output")
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGUSR1)
	defer signal.Stop(signals)
	process, err := os.FindProcess(os.Getpid())
	must(err)
	must(process.Signal(syscall.SIGUSR1))
	select {
	case <-signals:
	case <-time.After(5 * time.Second):
		panic("self-signal timed out")
	}
	fmt.Println("PASS temporary file, environment, os/exec and SIGUSR1")
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
