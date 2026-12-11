//go:build qnx

package qnx

/*
#include <errno.h>
#include <pthread.h>
#include <sched.h>
#include <signal.h>
#include <stdint.h>
#include <string.h>
#include <sys/neutrino.h>
#include <sys/siginfo.h>
#include <time.h>

enum { TickPulse = _PULSE_CODE_MINAVAIL + 1 };

struct goqnx_ticker {
	int chid, coid;
	timer_t timer;
};

static int
goqnx_ticker_start(struct goqnx_ticker *t, int64_t period_ns)
{
	struct sigevent ev;
	struct itimerspec its;
	int e;

	t->chid = ChannelCreate(_NTO_CHF_PRIVATE | _NTO_CHF_FIXED_PRIORITY);
	if (t->chid == -1)
		return errno;
	t->coid = ConnectAttach(0, 0, t->chid, _NTO_SIDE_CHANNEL, _NTO_COF_CLOEXEC);
	if (t->coid == -1) {
		e = errno;
		ChannelDestroy(t->chid);
		return e;
	}
	SIGEV_PULSE_INIT(&ev, t->coid, SIGEV_PULSE_PRIO_INHERIT, TickPulse, 0);
	if (timer_create(CLOCK_MONOTONIC, &ev, &t->timer) == -1) {
		e = errno;
		ConnectDetach(t->coid);
		ChannelDestroy(t->chid);
		return e;
	}
	its.it_value.tv_sec = period_ns / 1000000000;
	its.it_value.tv_nsec = period_ns % 1000000000;
	its.it_interval = its.it_value;
	if (timer_settime(t->timer, 0, &its, NULL) == -1) {
		e = errno;
		timer_delete(t->timer);
		ConnectDetach(t->coid);
		ChannelDestroy(t->chid);
		return e;
	}
	return 0;
}

// goqnx_ticker_wait blocks until the next tick and reports the number of
// further ticks that expired before the thread ran.
static int
goqnx_ticker_wait(struct goqnx_ticker *t, int *overruns)
{
	struct _pulse pulse;
	int r;
	do {
		r = MsgReceivePulse_r(t->chid, &pulse, sizeof(pulse), NULL);
	} while (r == -EINTR);
	if (r < 0)
		return -r;
	r = timer_getoverrun(t->timer);
	*overruns = r < 0 ? 0 : r;
	return 0;
}

static void
goqnx_ticker_stop(struct goqnx_ticker *t)
{
	timer_delete(t->timer);
	ConnectDetach(t->coid);
	ChannelDestroy(t->chid);
}

// Keep elevated priority inside this native call. Returning to the Go
// scheduler at FIFO priority can starve the threads needed to finish a GC.
static int
goqnx_wait_fifo(struct goqnx_ticker *t, int priority, int *overruns,
                uint64_t *cycles, int *actual)
{
	pthread_t self = pthread_self();
	struct sched_param old, current, requested = { .sched_priority = priority };
	int policy, active;
	int err = pthread_getschedparam(self, &policy, &old);
	if (err != 0)
		return err;
	err = pthread_setschedparam(self, SCHED_FIFO, &requested);
	if (err != 0)
		return err;
	err = goqnx_ticker_wait(t, overruns);
	*cycles = ClockCycles();
	if (err == 0) {
		err = pthread_getschedparam(self, &active, &current);
		if (err == 0)
			*actual = current.sched_curpriority;
	}
	int restore = pthread_setschedparam(self, policy, &old);
	return restore != 0 ? restore : err;
}
*/
import "C"

import (
	"sync"
	"syscall"
	"time"
)

// A Ticker delivers periodic wakeups from a QNX kernel timer as pulses on a
// private channel. Unlike [time.Ticker] it wakes the thread that waits, at
// that thread's QNX priority, without passing through the Go scheduler's
// timers or run queues.
type Ticker struct {
	t    C.struct_goqnx_ticker
	once sync.Once
}

// NewTicker starts a kernel timer with the given period.
func NewTicker(period time.Duration) (*Ticker, error) {
	if period <= 0 {
		return nil, &OpError{"timer_settime", syscall.EINVAL}
	}
	t := new(Ticker)
	if e := C.goqnx_ticker_start(&t.t, C.int64_t(period)); e != 0 {
		return nil, &OpError{"timer_create", syscall.Errno(e)}
	}
	return t, nil
}

// Wait blocks until the next tick. It returns the number of additional ticks
// that expired before the calling thread ran, which is zero when the thread
// keeps up with the timer. Only one goroutine may call Wait.
func (t *Ticker) Wait() (overruns int, err error) {
	var n C.int
	if e := C.goqnx_ticker_wait(&t.t, &n); e != 0 {
		return 0, &OpError{"MsgReceivePulse", syscall.Errno(e)}
	}
	return int(n), nil
}

// WaitFIFO waits for a tick with the calling thread at the requested QNX
// FIFO priority. It samples ClockCycles and the current priority before
// restoring the thread's previous schedule, all within one native call.
// Only one goroutine may wait on a ticker at a time.
func (t *Ticker) WaitFIFO(priority int) (overruns int, cycles uint64, actual int, err error) {
	if priority <= 0 || int(C.int(priority)) != priority {
		return 0, 0, 0, &OpError{"WaitFIFO", syscall.EINVAL}
	}
	var n, p C.int
	var stamp C.uint64_t
	if e := C.goqnx_wait_fifo(&t.t, C.int(priority), &n, &stamp, &p); e != 0 {
		return 0, 0, 0, &OpError{"WaitFIFO", syscall.Errno(e)}
	}
	return int(n), uint64(stamp), int(p), nil
}

// Stop deletes the timer and its channel. A thread blocked in Wait returns
// an error.
func (t *Ticker) Stop() {
	t.once.Do(func() { C.goqnx_ticker_stop(&t.t) })
}
