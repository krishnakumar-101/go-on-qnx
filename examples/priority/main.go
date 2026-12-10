//go:build qnx

// Priority shows QNX priority inheritance from Go.
//
// A server goroutine registers a name and waits for messages at the default
// priority. Clients at three different priorities send to it. While the
// server handles each message, the kernel runs it at that client's priority,
// so a low-priority server never holds up a high-priority client.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/krishnakumar-101/go-on-qnx/qnx"
)

func main() {
	name := fmt.Sprintf("goqnx-priority-%d", os.Getpid())
	server, err := qnx.Listen(name)
	if err != nil {
		log.Fatal(err)
	}
	defer server.Close()

	go func() {
		// Serve locks this goroutine to one thread, the thread whose
		// priority the kernel adjusts.
		err := server.Serve(64, func(m *qnx.Message, data []byte) {
			if m.IsPulse() {
				return
			}
			_, running, _ := qnx.ThreadSchedule()
			reply := fmt.Sprintf("server thread %d ran at priority %d for %q", qnx.ThreadID(), running, data[2:])
			m.Reply(0, []byte(reply))
		})
		if err != nil {
			log.Fatal(err)
		}
	}()

	conn, err := qnx.Dial(name)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	for _, priority := range []int{10, 21, 40} {
		restore, err := qnx.LockThread(qnx.FIFO, priority)
		if err != nil {
			log.Fatal(err)
		}
		// A message starts with a 16-bit type above the QNX I/O range.
		request := append([]byte{0x00, 0x10}, fmt.Sprintf("a client at priority %d", priority)...)
		reply := make([]byte, 128)
		_, err = conn.Send(request, reply)
		restore()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(string(trim(reply)))
	}
}

func trim(b []byte) []byte {
	for i, c := range b {
		if c == 0 {
			return b[:i]
		}
	}
	return b
}
