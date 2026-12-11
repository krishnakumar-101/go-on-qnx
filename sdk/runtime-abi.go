//go:build ignore

package runtime

/*
#if !defined(__QNXNTO__)
#error "Generate ABI definitions with the QNX SDP."
#endif

#include <errno.h>
#include <fcntl.h>
#include <stddef.h>
#include <stdint.h>
#include <sys/time.h>
#if defined(__aarch64__)
#include <aarch64/context.h>
typedef AARCH64_CPU_REGISTERS qnx_cpu_regs;
#elif defined(__x86_64__)
#include <x86_64/context.h>
typedef X86_64_CPU_REGISTERS qnx_cpu_regs;
#else
#error "Unsupported QNX architecture"
#endif
#include <poll.h>
#include <pthread.h>
#include <semaphore.h>
#include <signal.h>
#include <sys/mman.h>
#include <time.h>
#include <ucontext.h>
#include <unistd.h>

enum {
    qnx_siginfo_code = offsetof(siginfo_t, si_code),
    qnx_siginfo_addr = offsetof(siginfo_t, si_addr),
    qnx_sigaction_handler = offsetof(struct sigaction, sa_sigaction),
    qnx_ucontext_cpu = offsetof(ucontext_t, uc_mcontext.cpu),
};
_Static_assert(sizeof(pthread_attr_t) % 8 == 0, "Unexpected pthread_attr_t size");
_Static_assert(_Alignof(pthread_attr_t) <= _Alignof(uint64_t), "Unexpected pthread_attr_t alignment");
enum {
    qnx_stack_sp = offsetof(stack_t, ss_sp),
    qnx_stack_size = offsetof(stack_t, ss_size),
    qnx_stack_flags = offsetof(stack_t, ss_flags),
};
*/
import "C"

const (
	_EAGAIN    = C.EAGAIN
	_EINTR     = C.EINTR
	_ENOMEM    = C.ENOMEM
	_ETIMEDOUT = C.ETIMEDOUT

	_CLOCK_MONOTONIC = C.CLOCK_MONOTONIC
	_CLOCK_REALTIME  = C.CLOCK_REALTIME

	_PROT_NONE  = C.PROT_NONE
	_PROT_READ  = C.PROT_READ
	_PROT_WRITE = C.PROT_WRITE

	_MAP_ANON    = C.MAP_ANON
	_MAP_FIXED   = C.MAP_FIXED
	_MAP_PRIVATE = C.MAP_PRIVATE

	_O_RDONLY            = C.O_RDONLY
	_O_CLOEXEC           = C.O_CLOEXEC
	_O_CREAT             = C.O_CREAT
	_O_WRONLY            = C.O_WRONLY
	_O_TRUNC             = C.O_TRUNC
	_O_NONBLOCK          = C.O_NONBLOCK
	_F_GETFL             = C.F_GETFL
	_F_SETFL             = C.F_SETFL
	_POSIX_MADV_DONTNEED = C.POSIX_MADV_DONTNEED

	_POLLIN  = C.POLLIN
	_POLLOUT = C.POLLOUT
	_POLLERR = C.POLLERR
	_POLLHUP = C.POLLHUP

	_SA_SIGINFO             = C.SA_SIGINFO
	_SA_ONSTACK             = C.SA_ONSTACK
	_SS_DISABLE             = C.SS_DISABLE
	_SIG_BLOCK              = C.SIG_BLOCK
	_SIG_UNBLOCK            = C.SIG_UNBLOCK
	_SIG_SETMASK            = C.SIG_SETMASK
	_SI_USER                = C.SI_USER
	_NSIG                   = C._NSIG
	_ITIMER_PROF            = C.ITIMER_PROF
	_siginfoCodeOffset      = C.qnx_siginfo_code
	_siginfoAddrOffset      = C.qnx_siginfo_addr
	_sigactionHandlerOffset = C.qnx_sigaction_handler
	_uctxCPUOffset          = C.qnx_ucontext_cpu
	_SIGSEGV                = C.SIGSEGV
	_SIGURG                 = C.SIGURG
	_SIGIO                  = C.SIGIO
	_SIGHUP                 = C.SIGHUP
	_SIGINT                 = C.SIGINT
	_SIGQUIT                = C.SIGQUIT
	_SIGILL                 = C.SIGILL
	_SIGTRAP                = C.SIGTRAP
	_SIGABRT                = C.SIGABRT
	_SIGFPE                 = C.SIGFPE
	_SIGKILL                = C.SIGKILL
	_SIGBUS                 = C.SIGBUS
	_SIGSYS                 = C.SIGSYS
	_SIGPIPE                = C.SIGPIPE
	_SIGALRM                = C.SIGALRM
	_SIGTERM                = C.SIGTERM
	_SIGUSR1                = C.SIGUSR1
	_SIGUSR2                = C.SIGUSR2
	_SIGCHLD                = C.SIGCHLD
	_SIGWINCH               = C.SIGWINCH
	_SIGSTOP                = C.SIGSTOP
	_SIGTSTP                = C.SIGTSTP
	_SIGCONT                = C.SIGCONT
	_SIGTTIN                = C.SIGTTIN
	_SIGTTOU                = C.SIGTTOU
	_SIGVTALRM              = C.SIGVTALRM
	_SIGPROF                = C.SIGPROF
	_SIGXCPU                = C.SIGXCPU
	_SIGXFSZ                = C.SIGXFSZ
	_FPE_INTDIV             = C.FPE_INTDIV
	_FPE_INTOVF             = C.FPE_INTOVF
	_BUS_ADRALN             = C.BUS_ADRALN
	_BUS_ADRERR             = C.BUS_ADRERR
	_BUS_OBJERR             = C.BUS_OBJERR
	_SEGV_MAPERR            = C.SEGV_MAPERR
	_SEGV_ACCERR            = C.SEGV_ACCERR

	_SC_PAGESIZE         = C._SC_PAGESIZE
	_SC_NPROCESSORS_ONLN = C._SC_NPROCESSORS_ONLN

	_PTHREAD_CREATE_DETACHED = C.PTHREAD_CREATE_DETACHED
)

type timespec C.struct_timespec
type pollfd C.struct_pollfd
type pthread C.pthread_t
type pthreadattr [C.sizeof_pthread_attr_t / 8]uint64
type semt C.sem_t
type sigset C.sigset_t
type siginfo C.siginfo_t
type sigactiont C.struct_sigaction

type cpuRegs C.qnx_cpu_regs
type stackt C.stack_t
type timeval C.struct_timeval
type itimerval C.struct_itimerval
