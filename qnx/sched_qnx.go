//go:build qnx

package qnx

/*
#include <errno.h>
#include <pthread.h>
#include <sched.h>
#include <stdint.h>
#include <sys/mman.h>
#include <sys/neutrino.h>
#include <sys/syspage.h>

static int goqnx_setsched(int policy, int prio) {
	struct sched_param p = { .sched_priority = prio };
	return pthread_setschedparam(pthread_self(), policy, &p);
}
static int goqnx_getsched(int *policy, int *prio) {
	struct sched_param p;
	int r = pthread_getschedparam(pthread_self(), policy, &p);
	// sched_curpriority includes a priority inherited from a client.
	*prio = p.sched_curpriority;
	return r;
}
static int goqnx_mlockall(void) {
	return mlockall(MCL_CURRENT | MCL_FUTURE) == -1 ? errno : 0;
}
static uint64_t goqnx_cps(void) { return SYSPAGE_ENTRY(qtime)->cycles_per_sec; }
static int goqnx_ncpu(void) { return _syspage_ptr->num_cpu; }
static int goqnx_tid(void) { return pthread_self(); }
*/
import "C"

import (
	"runtime"
	"syscall"
	"time"
)

// Policy is a QNX scheduling policy.
type Policy int

const (
	FIFO     Policy = C.SCHED_FIFO     // run until blocked or preempted by a higher priority
	RR       Policy = C.SCHED_RR       // FIFO with a timeslice among equal priorities
	Other    Policy = C.SCHED_OTHER    // the same as RR on QNX
	Sporadic Policy = C.SCHED_SPORADIC // budgeted execution at a high priority
)

func (p Policy) String() string {
	switch p {
	case FIFO:
		return "FIFO"
	case RR:
		return "RR"
	case Other:
		return "OTHER"
	case Sporadic:
		return "SPORADIC"
	}
	return "Policy(" + itoa(int(p)) + ")"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for ; n > 0; n /= 10 {
		i--
		b[i] = byte('0' + n%10)
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// Priorities. QNX priorities run from 1, the lowest, to 255. Unprivileged
// threads may use up to 63; the default for a new process is 10.
const (
	PriorityMin     = 1
	PriorityDefault = 10
	PriorityMaxUser = 63
)

func lockOSThread() func() {
	runtime.LockOSThread()
	return runtime.UnlockOSThread
}

// LockThread locks the calling goroutine to its thread and gives that thread
// the scheduling policy and priority. Call the returned function to restore
// the previous scheduling and unlock the goroutine.
//
// The Go scheduler runs every other goroutine on other threads, at the
// process's default priority, so they cannot delay this one.
func LockThread(policy Policy, priority int) (restore func(), err error) {
	runtime.LockOSThread()
	var oldPolicy, oldPrio C.int
	if e := C.goqnx_getsched(&oldPolicy, &oldPrio); e != 0 {
		runtime.UnlockOSThread()
		return nil, &OpError{"pthread_getschedparam", syscall.Errno(e)}
	}
	if e := C.goqnx_setsched(C.int(policy), C.int(priority)); e != 0 {
		runtime.UnlockOSThread()
		return nil, &OpError{"pthread_setschedparam", syscall.Errno(e)}
	}
	return func() {
		C.goqnx_setsched(oldPolicy, oldPrio)
		runtime.UnlockOSThread()
	}, nil
}

// ThreadSchedule returns the calling thread's policy and current priority,
// including a priority inherited from a message sender. It is meaningful
// only on a goroutine locked to its thread.
func ThreadSchedule() (Policy, int, error) {
	var policy, prio C.int
	if e := C.goqnx_getsched(&policy, &prio); e != 0 {
		return 0, 0, &OpError{"pthread_getschedparam", syscall.Errno(e)}
	}
	return Policy(policy), int(prio), nil
}

// ThreadID returns the calling thread's QNX thread ID.
func ThreadID() int { return int(C.goqnx_tid()) }

// LockMemory locks all current and future pages of the process into memory,
// so that no page fault delays a time-critical thread.
func LockMemory() error {
	if e := C.goqnx_mlockall(); e != 0 {
		return &OpError{"mlockall", syscall.Errno(e)}
	}
	return nil
}

// ClockCycles reads the free-running hardware counter. It costs no kernel
// call and is the usual way to timestamp events on QNX.
func ClockCycles() uint64 { return uint64(C.ClockCycles()) }

// CyclesPerSecond returns the rate of [ClockCycles].
func CyclesPerSecond() uint64 { return uint64(C.goqnx_cps()) }

// CyclesToDuration converts a ClockCycles difference to a duration.
func CyclesToDuration(cycles uint64) time.Duration {
	cps := CyclesPerSecond()
	sec := cycles / cps
	rem := cycles % cps
	return time.Duration(sec)*time.Second + time.Duration(rem*uint64(time.Second)/cps)
}

// NumCPU returns the number of processors in the system page.
func NumCPU() int { return int(C.goqnx_ncpu()) }
