// This probe runs with a runtime overlay supplied by verify-poll-wakeup.
package main

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"time"
)

func main() {
	runtime.GOMAXPROCS(2)
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	go func() {
		if conn, err := ln.Accept(); err == nil {
			conn.Close()
		}
	}()
	// Let the poller block in accept before changing its descriptor set.
	time.Sleep(150 * time.Millisecond)
	for i := 0; i < 100; i++ {
		start := time.Now()
		r, w, err := os.Pipe()
		if err != nil {
			panic(err)
		}
		if err := r.SetReadDeadline(time.Now().Add(2 * time.Millisecond)); err != nil {
			panic(err)
		}
		var buf [1]byte
		if _, err := r.Read(buf[:]); !os.IsTimeout(err) {
			panic(fmt.Sprintf("expected read timeout, got %v", err))
		}
		r.Close()
		w.Close()
		if time.Since(start) > time.Second {
			panic("wakeup exceeded one second")
		}
	}
	fmt.Println("PASS 100 pipe deadlines with TCP accept pending", runtime.GOOS, runtime.GOARCH)
}
