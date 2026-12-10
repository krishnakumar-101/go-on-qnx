//go:build qnx

package qnx

/*
#include <errno.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/dispatch.h>
#include <sys/iomsg.h>
#include <sys/neutrino.h>

struct goqnx_rcv {
	int64_t rcvid;
	int32_t pid, tid, scoid, coid;
	int16_t priority;
	int8_t code;
	int64_t value;
	int64_t msglen;
};

// goqnx_receive wraps MsgReceive so that the pulse and the sender details
// reach Go as plain integers.
static int
goqnx_receive(int chid, void *buf, size_t len, struct goqnx_rcv *out)
{
	struct _msg_info info;
	union {
		struct _pulse pulse;
		char pad[sizeof(struct _pulse)];
	} small;
	void *dst = buf;
	size_t n = len;
	rcvid_t rcvid;

	// A pulse is copied whole or not at all, so always leave room for one.
	if (len < sizeof(small)) {
		dst = &small;
		n = sizeof(small);
	}
	do {
		rcvid = MsgReceive(chid, dst, n, &info);
	} while (rcvid == -1 && errno == EINTR);
	if (rcvid == -1)
		return errno;
	memset(out, 0, sizeof(*out));
	out->rcvid = rcvid;
	if (rcvid == 0) {
		struct _pulse *p = dst;
		out->code = p->code;
		out->value = (int64_t)p->value.sival_ptr;
		out->scoid = p->scoid;
		return 0;
	}
	out->pid = info.pid;
	out->tid = info.tid;
	out->scoid = info.scoid;
	out->coid = info.coid;
	out->priority = info.priority;
	out->msglen = info.msglen;
	if (dst != buf && len > 0)
		memcpy(buf, dst, len);
	return 0;
}

static int
goqnx_send(int coid, const void *req, size_t reqlen, void *rep, size_t replen, long *status)
{
	long r;
	do {
		r = MsgSend_r(coid, req, reqlen, rep, replen);
	} while (r == -EINTR);
	if (r < 0)
		return (int)-r;
	*status = r;
	return 0;
}

static int goqnx_reply(int64_t rcvid, long status, const void *msg, size_t len) {
	return MsgReply(rcvid, status, msg, len) == -1 ? errno : 0;
}
static int goqnx_error(int64_t rcvid, int err) {
	return MsgError(rcvid, err) == -1 ? errno : 0;
}
static int goqnx_pulse(int coid, int prio, int code, int64_t value) {
	return MsgSendPulse(coid, prio, code, (long)value) == -1 ? errno : 0;
}
static int goqnx_channel(unsigned flags, int *chid) {
	*chid = ChannelCreate(flags);
	return *chid == -1 ? errno : 0;
}
static int goqnx_attach(pid_t pid, int chid, int *coid) {
	*coid = ConnectAttach(0, pid, chid, _NTO_SIDE_CHANNEL, _NTO_COF_CLOEXEC);
	return *coid == -1 ? errno : 0;
}
static int goqnx_name_attach(const char *name, unsigned flags, name_attach_t **out) {
	*out = name_attach(NULL, name, flags);
	return *out == NULL ? errno : 0;
}
static int goqnx_name_open(const char *name, int *coid) {
	*coid = name_open(name, 0);
	return *coid == -1 ? errno : 0;
}
static int goqnx_chid(name_attach_t *a) { return a->chid; }
*/
import "C"

import (
	"encoding/binary"
	"errors"
	"sync"
	"syscall"
	"unsafe"
)

// Pulse codes that the kernel reserves.
const (
	PulseCodeMin        = C._PULSE_CODE_MINAVAIL // lowest code for application pulses
	PulseCodeMax        = C._PULSE_CODE_MAXAVAIL // highest code for application pulses
	PulseCodeDisconnect = C._PULSE_CODE_DISCONNECT
	PulseCodeUnblock    = C._PULSE_CODE_UNBLOCK
)

// Channel flags for [NewChannel].
const (
	ChannelFixedPriority = C._NTO_CHF_FIXED_PRIORITY // do not inherit the sender's priority
	ChannelUnblock       = C._NTO_CHF_UNBLOCK        // deliver a pulse when a blocked client gives up
	ChannelDisconnect    = C._NTO_CHF_DISCONNECT     // deliver a pulse when a client detaches
	ChannelPrivate       = C._NTO_CHF_PRIVATE        // only this process may connect
)

// PulsePriorityInherit sends a pulse at the calling thread's priority.
const PulsePriorityInherit = C.SIGEV_PULSE_PRIO_INHERIT

// ErrClosed is returned by operations on a closed channel or connection.
var ErrClosed = errors.New("qnx: use of closed channel or connection")

func errnoErr(e C.int) error {
	if e == 0 {
		return nil
	}
	return syscall.Errno(e)
}

func ptr(b []byte) unsafe.Pointer {
	if len(b) == 0 {
		return nil
	}
	return unsafe.Pointer(&b[0])
}

// A Channel receives messages and pulses. It is the server end of QNX
// message passing.
type Channel struct {
	mu     sync.Mutex
	chid   C.int
	closed bool
	name   *C.name_attach_t // set when created by Listen
}

// NewChannel creates a channel with the given ChannelXxx flags.
func NewChannel(flags uint) (*Channel, error) {
	var chid C.int
	if e := C.goqnx_channel(C.uint(flags), &chid); e != 0 {
		return nil, &OpError{"ChannelCreate", errnoErr(e)}
	}
	return &Channel{chid: chid}, nil
}

// ID returns the channel ID, which another process combines with this
// process's ID to [Attach].
func (c *Channel) ID() int { return int(c.chid) }

// Close destroys the channel. A thread blocked in Receive returns
// [ErrClosed], and a client blocked in Send fails.
func (c *Channel) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	c.closed = true
	if c.name != nil {
		if C.name_detach(c.name, 0) == -1 {
			return &OpError{"name_detach", syscall.EINVAL}
		}
		return nil
	}
	if r, err := C.ChannelDestroy(c.chid); r == -1 {
		return &OpError{"ChannelDestroy", err}
	}
	return nil
}

// A Message is one receive from a [Channel]: either a message awaiting a
// reply or a pulse.
type Message struct {
	rcvid int64

	// N is the number of bytes the sender sent, which may exceed the
	// number copied into the receive buffer.
	N int

	// Sender, for a message.
	PID, TID int
	Priority int // the sender's priority, inherited by the receiving thread
	Scoid    int // server connection ID: one per attached client

	// Pulse, when IsPulse reports true.
	Code  int   // pulse code
	Value int64 // pulse value
}

// IsPulse reports whether m is a pulse. A pulse takes no reply.
func (m *Message) IsPulse() bool { return m.rcvid == 0 }

// Receive blocks until a message or pulse arrives and copies up to len(buf)
// bytes of a message into buf.
//
// The calling thread inherits the sender's priority until it replies. Lock
// the goroutine to its thread to keep that priority while handling the
// message; see [LockThread].
func (c *Channel) Receive(buf []byte) (Message, error) {
	var out C.struct_goqnx_rcv
	if e := C.goqnx_receive(c.chid, ptr(buf), C.size_t(len(buf)), &out); e != 0 {
		c.mu.Lock()
		closed := c.closed
		c.mu.Unlock()
		if closed {
			return Message{}, ErrClosed
		}
		return Message{}, &OpError{"MsgReceive", errnoErr(e)}
	}
	return Message{
		rcvid:    int64(out.rcvid),
		N:        int(out.msglen),
		PID:      int(out.pid),
		TID:      int(out.tid),
		Priority: int(out.priority),
		Scoid:    int(out.scoid),
		Code:     int(out.code),
		Value:    int64(out.value),
	}, nil
}

// Reply unblocks the sender with a status and reply data.
func (m *Message) Reply(status int, data []byte) error {
	if m.IsPulse() {
		return &OpError{"MsgReply", syscall.EINVAL}
	}
	if e := C.goqnx_reply(C.int64_t(m.rcvid), C.long(status), ptr(data), C.size_t(len(data))); e != 0 {
		return &OpError{"MsgReply", errnoErr(e)}
	}
	return nil
}

// Fail unblocks the sender, whose Send returns errno.
func (m *Message) Fail(errno syscall.Errno) error {
	if m.IsPulse() {
		return &OpError{"MsgError", syscall.EINVAL}
	}
	if e := C.goqnx_error(C.int64_t(m.rcvid), C.int(errno)); e != 0 {
		return &OpError{"MsgError", errnoErr(e)}
	}
	return nil
}

// A Conn is a connection to a channel: the client end of message passing.
type Conn struct {
	coid  C.int
	named bool
	once  sync.Once
	err   error
}

// Attach connects to channel chid of process pid. A pid of 0 means this
// process.
func Attach(pid, chid int) (*Conn, error) {
	var coid C.int
	if e := C.goqnx_attach(C.pid_t(pid), C.int(chid), &coid); e != 0 {
		return nil, &OpError{"ConnectAttach", errnoErr(e)}
	}
	return &Conn{coid: coid}, nil
}

// Send sends req and blocks until the server replies, copying the reply into
// reply. It returns the server's status.
//
// While the caller is blocked the server thread runs at no less than the
// caller's priority, so a high-priority Go thread is not delayed behind a
// low-priority server's other work.
func (c *Conn) Send(req, reply []byte) (status int, err error) {
	var st C.long
	if e := C.goqnx_send(c.coid, ptr(req), C.size_t(len(req)), ptr(reply), C.size_t(len(reply)), &st); e != 0 {
		return 0, &OpError{"MsgSend", errnoErr(e)}
	}
	return int(st), nil
}

// Pulse sends a pulse: a small message that never blocks the sender.
// Use [PulsePriorityInherit] to send at the calling thread's priority.
func (c *Conn) Pulse(priority, code int, value int64) error {
	if e := C.goqnx_pulse(c.coid, C.int(priority), C.int(code), C.int64_t(value)); e != 0 {
		return &OpError{"MsgSendPulse", errnoErr(e)}
	}
	return nil
}

// Close detaches the connection.
func (c *Conn) Close() error {
	c.once.Do(func() {
		var r C.int
		var err error
		if c.named {
			r, err = C.name_close(c.coid)
		} else {
			r, err = C.ConnectDetach(c.coid)
		}
		if r == -1 {
			c.err = &OpError{"ConnectDetach", err}
		}
	})
	return c.err
}

// A Listener is a channel registered under a name in the QNX path space,
// so that clients find it with [Dial] and need no process or channel ID.
type Listener struct {
	*Channel
	name string
}

// Listen registers name and returns its channel. The name appears under
// /dev/name/local. The process needs the pathspace ability, which root has.
func Listen(name string) (*Listener, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var a *C.name_attach_t
	if e := C.goqnx_name_attach(cname, 0, &a); e != 0 {
		return nil, &OpError{"name_attach", errnoErr(e)}
	}
	return &Listener{Channel: &Channel{chid: C.goqnx_chid(a), name: a}, name: name}, nil
}

// Name returns the registered name.
func (l *Listener) Name() string { return l.name }

// Receive is like [Channel.Receive], and also answers the connection
// messages that name_open and name_close generate, so the caller sees only
// application messages and pulses.
func (l *Listener) Receive(buf []byte) (Message, error) {
	var hdr [2]byte
	for {
		b := buf
		if len(b) < len(hdr) {
			b = hdr[:]
		}
		m, err := l.Channel.Receive(b)
		if err != nil {
			return m, err
		}
		if m.IsPulse() {
			if m.Code == PulseCodeDisconnect {
				// Release the server connection of a client that went away.
				C.ConnectDetach(C.int(m.Scoid))
				continue
			}
			return m, nil
		}
		if m.N >= len(hdr) {
			switch t := binary.LittleEndian.Uint16(b); {
			case t == C._IO_CONNECT:
				m.Reply(0, nil) // name_open
				continue
			case t > C._IO_BASE && t <= C._IO_MAX:
				m.Fail(syscall.ENOSYS)
				continue
			}
		}
		if len(buf) < len(hdr) {
			copy(buf, hdr[:])
		}
		return m, nil
	}
}

// Serve receives messages on the calling goroutine, locked to its thread,
// and calls handle for each. The thread runs handle at the sender's
// priority. Serve returns when the listener is closed.
//
// handle must reply to every message that is not a pulse.
func (l *Listener) Serve(bufSize int, handle func(m *Message, data []byte)) error {
	unlock := lockOSThread()
	defer unlock()
	buf := make([]byte, bufSize)
	for {
		m, err := l.Receive(buf)
		if err != nil {
			if errors.Is(err, ErrClosed) {
				return nil
			}
			return err
		}
		n := min(m.N, len(buf))
		if m.IsPulse() {
			n = 0
		}
		handle(&m, buf[:n])
	}
}

// Dial connects to the channel registered under name by [Listen] or by a C
// server's name_attach.
func Dial(name string) (*Conn, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var coid C.int
	if e := C.goqnx_name_open(cname, &coid); e != 0 {
		return nil, &OpError{"name_open", errnoErr(e)}
	}
	return &Conn{coid: coid, named: true}, nil
}

// OpError records a failed QNX kernel call.
type OpError struct {
	Op  string
	Err error
}

func (e *OpError) Error() string { return "qnx: " + e.Op + ": " + e.Err.Error() }
func (e *OpError) Unwrap() error { return e.Err }
