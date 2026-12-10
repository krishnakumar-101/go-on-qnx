// Package qnx gives Go programs the QNX OS 8.0 primitives that make the
// system real-time: synchronous message passing with priority inheritance,
// pulses, named channels, kernel timers, thread scheduling and memory
// locking.
//
// It builds only with GOOS=qnx and cgo, using the Go toolchain from this
// repository and the QNX SDP 8.0 headers.
//
// # Messages
//
// A [Channel] receives; a [Conn] sends. [Conn.Send] blocks until the server
// replies, and [Conn.Pulse] sends a small message that never blocks. A
// server found by name is a [Listener], made with [Listen] and reached with
// [Dial]; both interoperate with name_attach and name_open in C.
//
// A message is a byte slice. Messages sent to a [Listener] must not begin
// with a little-endian uint16 in the range 0x100-0x1ff, which QNX reserves
// for I/O messages. The usual convention is a uint16 type field above that
// range.
//
// # Threads and priorities
//
// QNX schedules threads, not goroutines. A goroutine that needs a QNX
// priority must stay on one thread: call [LockThread], or use
// [Listener.Serve], which does so. While a thread is blocked in
// [Channel.Receive] the kernel raises it to the priority of the client it
// receives from, so a Go server handles each request at its caller's
// priority and a low-priority server does not delay a high-priority client.
//
// # Real-time priorities and the Go runtime
//
// A Go thread at a real-time priority is still a Go thread. The garbage
// collector stops it briefly, and it needs the runtime's other threads to
// make progress. Two rules follow.
//
// Keep hard deadlines out of the Go process. Put the control loop in a C
// process at a high priority and let Go talk to it with messages, as
// examples/servo does. Nothing the Go process does can then take the
// processor from the loop.
//
// Give a Go thread a real-time priority only when the process may run on more
// processors than it has such threads. The runtime sometimes waits for
// another of its threads by yielding, and on QNX a yield gives way only to
// threads of equal or higher priority. Confined to one CPU, a high-priority
// Go thread can wait forever for a collector thread that it never lets run.
package qnx
