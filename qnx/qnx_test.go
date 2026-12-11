//go:build qnx

package qnx

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestSendReceiveReply(t *testing.T) {
	ch, err := NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 64)
		m, err := ch.Receive(buf)
		if err != nil {
			done <- err
			return
		}
		if m.IsPulse() || m.PID != os.Getpid() || string(buf[:m.N]) != "ping" {
			done <- fmt.Errorf("received %+v %q", m, buf[:m.N])
			return
		}
		done <- m.Reply(42, []byte("pong"))
	}()
	conn, err := Attach(0, ch.ID())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	reply := make([]byte, 16)
	status, err := conn.Send([]byte("ping"), reply)
	if err != nil || status != 42 || string(reply[:4]) != "pong" {
		t.Fatalf("Send = %d, %v, reply %q", status, err, reply[:4])
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestFail(t *testing.T) {
	ch, err := NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	go func() {
		m, err := ch.Receive(nil)
		if err == nil {
			m.Fail(syscall.ENOTSUP)
		}
	}()
	conn, err := Attach(0, ch.ID())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Send([]byte("x"), nil); !errors.Is(err, syscall.ENOTSUP) {
		t.Fatalf("Send = %v, want ENOTSUP", err)
	}
}

func TestPulse(t *testing.T) {
	ch, err := NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	conn, err := Attach(0, ch.ID())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// A pulse is queued, so no receiver has to be waiting.
	const value = 0x1122334455
	if err := conn.Pulse(PulsePriorityInherit, PulseCodeMin+5, value); err != nil {
		t.Fatal(err)
	}
	m, err := ch.Receive(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !m.IsPulse() || m.Code != PulseCodeMin+5 || m.Value != value {
		t.Fatalf("received %+v", m)
	}
	if err := m.Reply(0, nil); err == nil {
		t.Error("Reply to a pulse succeeded")
	}
}

// A server thread blocked in Receive runs at the priority of the client it
// receives from until it replies.
func TestPriorityInheritance(t *testing.T) {
	ch, err := NewChannel(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	type result struct {
		before, during, after, sender int
		err                           error
	}
	ready := make(chan struct{})
	done := make(chan result, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		var r result
		_, r.before, _ = ThreadSchedule()
		close(ready)
		m, err := ch.Receive(nil)
		if err != nil {
			done <- result{err: err}
			return
		}
		_, r.during, _ = ThreadSchedule()
		r.sender = m.Priority
		r.err = m.Reply(0, nil)
		_, r.after, _ = ThreadSchedule()
		done <- r
	}()
	<-ready
	time.Sleep(20 * time.Millisecond) // let the server block in Receive

	const prio = 30
	restore, err := LockThread(FIFO, prio)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := Attach(0, ch.ID())
	if err != nil {
		restore()
		t.Fatal(err)
	}
	_, err = conn.Send([]byte("x"), nil)
	restore()
	conn.Close()
	if err != nil {
		t.Fatal(err)
	}
	r := <-done
	if r.err != nil {
		t.Fatal(r.err)
	}
	t.Logf("server priority: %d before, %d while serving a priority-%d client, %d after reply", r.before, r.during, r.sender, r.after)
	if r.sender != prio || r.during != prio {
		t.Errorf("server ran at %d for a sender at %d; want both %d", r.during, r.sender, prio)
	}
	if r.before >= prio {
		t.Errorf("server started at priority %d, not below %d", r.before, prio)
	}
}

func TestLockThread(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	policy0, prio0, err := ThreadSchedule()
	if err != nil {
		t.Fatal(err)
	}
	restore, err := LockThread(FIFO, 25)
	if err != nil {
		t.Fatal(err)
	}
	policy, prio, _ := ThreadSchedule()
	restore()
	if policy != FIFO || prio != 25 {
		t.Errorf("after LockThread(FIFO, 25): %v %d", policy, prio)
	}
	if p, n, _ := ThreadSchedule(); p != policy0 || n != prio0 {
		t.Errorf("after restore: %v %d, want %v %d", p, n, policy0, prio0)
	}
}

func TestListenDial(t *testing.T) {
	name := fmt.Sprintf("goqnx-test-%d", os.Getpid())
	l, err := Listen(name)
	if err != nil {
		t.Fatal(err)
	}
	served := make(chan error, 1)
	go func() {
		served <- l.Serve(64, func(m *Message, data []byte) {
			if m.IsPulse() {
				return
			}
			m.Reply(len(data), append([]byte("echo:"), data...))
		})
	}()
	for i := range 3 {
		conn, err := Dial(name)
		if err != nil {
			t.Fatal(err)
		}
		req := []byte{0, 0x10, byte('a' + i)} // type 0x1000, above the I/O message range
		reply := make([]byte, 16)
		status, err := conn.Send(req, reply)
		if err != nil || status != len(req) || string(reply[:5+len(req)]) != "echo:"+string(req) {
			t.Fatalf("Send %d = %d, %v, %q", i, status, err, reply)
		}
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Dial(name + "-absent"); !errors.Is(err, syscall.ENOENT) {
		t.Errorf("Dial of an unregistered name = %v, want ENOENT", err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after Close")
	}
}

func TestWaitFIFORestoresSchedule(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	policy, priority, err := ThreadSchedule()
	if err != nil {
		t.Fatal(err)
	}
	tk, err := NewTicker(2 * time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer tk.Stop()
	if _, _, _, err := tk.WaitFIFO(0); !errors.Is(err, syscall.EINVAL) {
		t.Fatalf("invalid priority: %v", err)
	}
	prev := ClockCycles()
	for i := 0; i < 100; i++ {
		n, stamp, active, err := tk.WaitFIFO(40)
		if err != nil || n < 0 || stamp <= prev || active != 40 {
			t.Fatalf("tick %d: overruns=%d cycles=%d priority=%d err=%v", i, n, stamp, active, err)
		}
		prev = stamp
		if p, n, err := ThreadSchedule(); err != nil || p != policy || n != priority {
			t.Fatalf("after tick %d: %v %d %v, want %v %d", i, p, n, err, policy, priority)
		}
	}
}

func TestTicker(t *testing.T) {
	const period = 2 * time.Millisecond
	const ticks = 100
	restore, err := LockThread(FIFO, 20)
	if err != nil {
		t.Fatal(err)
	}
	defer restore()
	tk, err := NewTicker(period)
	if err != nil {
		t.Fatal(err)
	}
	defer tk.Stop()
	start := ClockCycles()
	missed := 0
	for range ticks {
		n, err := tk.Wait()
		if err != nil {
			t.Fatal(err)
		}
		missed += n
	}
	elapsed := CyclesToDuration(ClockCycles() - start)
	want := time.Duration(ticks+missed) * period
	t.Logf("%d ticks of %v in %v, %d overruns", ticks, period, elapsed, missed)
	if elapsed < want*8/10 || elapsed > want*15/10 {
		t.Errorf("elapsed %v, want about %v", elapsed, want)
	}
}

func TestClock(t *testing.T) {
	if CyclesPerSecond() == 0 || NumCPU() < 1 {
		t.Fatalf("cycles/s %d, CPUs %d", CyclesPerSecond(), NumCPU())
	}
	a := ClockCycles()
	time.Sleep(10 * time.Millisecond)
	d := CyclesToDuration(ClockCycles() - a)
	if d < 5*time.Millisecond || d > time.Second {
		t.Errorf("10ms sleep measured as %v", d)
	}
}

func TestLockMemory(t *testing.T) {
	if err := LockMemory(); err != nil {
		t.Fatal(err)
	}
}
