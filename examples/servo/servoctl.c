/*
 * servoctl: a hard real-time position controller for one simulated servo axis.
 *
 * The control thread wakes on a QNX kernel timer every period, measures with
 * ClockCycles() how much longer than a period it waited, and runs one step of
 * a PD controller against a second-order model of the axis. It takes no messages and makes no
 * blocking call other than the timer receive.
 *
 * The server thread registers a name and answers the gateway. It reads and
 * writes the shared state under a priority-inheriting mutex held for a few
 * dozen instructions, so a low-priority client cannot delay the control
 * thread: QNX raises the server to the control thread's priority while the
 * control thread waits for the mutex.
 *
 *   servoctl [-p priority] [-t period_us] [-d seconds]
 */
#include <errno.h>
#include <math.h>
#include <pthread.h>
#include <sched.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>
#include <sys/dispatch.h>
#include <sys/iomsg.h>
#include <sys/mman.h>
#include <sys/neutrino.h>
#include <sys/syspage.h>

#include "protocol.h"

enum { TICK = _PULSE_CODE_MINAVAIL + 1 };
enum { CALIBRATE = 500 };               /* steps used to measure the timer period */

static const uint64_t bounds_us[SERVO_BUCKETS - 1] = SERVO_BUCKET_BOUNDS_US;

static pthread_mutex_t lock;
static struct servo_state state;        /* guarded by lock */
static double target_request;           /* guarded by lock */
static int clamped_request;             /* guarded by lock */
static int priority = 50;
static int period_us = 1000;
static volatile sig_atomic_t stop;
static volatile int events = -1;        /* connection to the gateway, once found */

static void
fatal(const char *what)
{
	perror(what);
	exit(1);
}

static void *
control(void *arg)
{
	struct sched_param sp = { .sched_priority = priority };
	struct sigevent ev;
	struct itimerspec its;
	struct _pulse pulse;
	timer_t timer;
	uint64_t cps = SYSPAGE_ENTRY(qtime)->cycles_per_sec;
	uint64_t period_ns = (uint64_t)period_us * 1000ULL;
	uint64_t period_cycles = cps * (uint64_t)period_us / 1000000ULL;
	uint64_t now, prev = 0, first = 0, interval, late_ns, steps = 0;
	int chid, coid, overruns, bucket, settled, was_settled = 1, clamped;
	double dt = period_us / 1e6, position = 0, velocity = 0, target = 0;
	(void)arg;

	if (pthread_setschedparam(pthread_self(), SCHED_FIFO, &sp) != 0)
		fatal("pthread_setschedparam");
	if ((chid = ChannelCreate(_NTO_CHF_PRIVATE | _NTO_CHF_FIXED_PRIORITY)) == -1 ||
	    (coid = ConnectAttach(0, 0, chid, _NTO_SIDE_CHANNEL, 0)) == -1)
		fatal("ChannelCreate");
	SIGEV_PULSE_INIT(&ev, coid, SIGEV_PULSE_PRIO_INHERIT, TICK, 0);
	if (timer_create(CLOCK_MONOTONIC, &ev, &timer) == -1)
		fatal("timer_create");
	its.it_value.tv_sec = 0;
	its.it_value.tv_nsec = (long)period_ns;
	its.it_interval = its.it_value;
	if (timer_settime(timer, 0, &its, NULL) == -1)
		fatal("timer_settime");

	while (!stop) {
		if (MsgReceivePulse(chid, &pulse, sizeof(pulse), NULL) == -1) {
			if (errno == EINTR)
				continue;
			fatal("MsgReceivePulse");
		}
		now = ClockCycles();
		overruns = timer_getoverrun(timer);
		if (overruns < 0)
			overruns = 0;
		/*
		 * Lateness is the time since the previous wake-up beyond one
		 * period. The period is measured, over the first CALIBRATE
		 * steps, rather than assumed: the timer's clock and the cycle
		 * counter need not agree to the last part in a thousand, and
		 * a schedule computed from the nominal period would drift.
		 */
		late_ns = 0;
		if (prev != 0) {
			interval = (now - prev) / (uint64_t)(1 + overruns);
			if (interval > period_cycles)
				late_ns = (interval - period_cycles) * 1000000000ULL / cps;
		} else {
			first = now;
		}
		if (steps == CALIBRATE)
			period_cycles = (now - first) / CALIBRATE;
		prev = now;

		for (bucket = 0; bucket < SERVO_BUCKETS - 1; bucket++)
			if (late_ns < bounds_us[bucket] * 1000ULL)
				break;

		pthread_mutex_lock(&lock);
		target = target_request;
		clamped = clamped_request;
		clamped_request = 0;

		/* PD control of a unit-inertia axis with viscous friction. */
		{
			double torque = 400.0 * (target - position) - 40.0 * velocity;
			velocity += (torque - 2.0 * velocity) * dt;
			position += velocity * dt;
		}
		settled = fabs(target - position) < 0.05 && fabs(velocity) < 0.5;
		steps = ++state.steps;
		state.stat_steps++;
		state.overruns += (uint64_t)overruns;
		if (late_ns > period_ns / 2)
			state.late++;
		if (late_ns > state.latency_max_ns)
			state.latency_max_ns = late_ns;
		state.latency_sum_ns += late_ns;
		state.histogram[bucket]++;
		state.target = target;
		state.position = position;
		state.velocity = velocity;
		state.cpu = SchedGetCpuNum();
		state.settled = settled;
		pthread_mutex_unlock(&lock);

		/* A pulse never blocks the sender, so the gateway cannot delay this thread. */
		if (events != -1) {
			if (clamped)
				MsgSendPulse(events, priority, SERVO_EVENT_CLAMPED, (long)steps);
			if (settled && !was_settled)
				MsgSendPulse(events, priority, SERVO_EVENT_SETTLED, (long)steps);
		}
		was_settled = settled;
	}
	return NULL;
}

/* The gateway may start after the controller: look for it from a helper thread. */
static void *
find_gateway(void *arg)
{
	(void)arg;
	while (!stop && events == -1) {
		int coid = name_open(SERVO_EVENTS, 0);
		if (coid != -1)
			events = coid;
		else
			usleep(200000);
	}
	return NULL;
}

static void
on_signal(int sig)
{
	(void)sig;
	stop = 1;
}

int
main(int argc, char **argv)
{
	pthread_mutexattr_t attr;
	pthread_t thread, finder;
	name_attach_t *name;
	int opt, duration = 0;
	union {
		uint16_t type;
		struct _pulse pulse;
		struct servo_target target;
		char pad[64];
	} msg;

	while ((opt = getopt(argc, argv, "p:t:d:")) != -1) {
		switch (opt) {
		case 'p': priority = atoi(optarg); break;
		case 't': period_us = atoi(optarg); break;
		case 'd': duration = atoi(optarg); break;
		default:
			fprintf(stderr, "usage: servoctl [-p priority] [-t period_us] [-d seconds]\n");
			return 2;
		}
	}
	if (priority < 1 || priority > 255 || period_us < 100)
		return 2;
	if (mlockall(MCL_CURRENT | MCL_FUTURE) == -1)
		perror("mlockall");
	pthread_mutexattr_init(&attr);
	pthread_mutexattr_setprotocol(&attr, PTHREAD_PRIO_INHERIT);
	pthread_mutex_init(&lock, &attr);
	state.priority = priority;
	state.period_us = period_us;

	if ((name = name_attach(NULL, SERVO_NAME, 0)) == NULL)
		fatal("name_attach");
	signal(SIGTERM, on_signal);
	signal(SIGINT, on_signal);
	signal(SIGALRM, on_signal);
	if (duration > 0)
		alarm((unsigned)duration);
	if (pthread_create(&thread, NULL, control, NULL) != 0 ||
	    pthread_create(&finder, NULL, find_gateway, NULL) != 0)
		fatal("pthread_create");
	printf("servoctl: %d us period, control thread at priority %d, registered as %s\n",
	    period_us, priority, SERVO_NAME);
	fflush(stdout);

	while (!stop) {
		rcvid_t rcvid = MsgReceive(name->chid, &msg, sizeof(msg), NULL);
		if (rcvid == -1) {
			if (errno == EINTR)
				continue;
			fatal("MsgReceive");
		}
		if (rcvid == 0) {
			if (msg.pulse.code == _PULSE_CODE_DISCONNECT)
				ConnectDetach(msg.pulse.scoid);
			continue;
		}
		if (msg.type == _IO_CONNECT) {          /* name_open */
			MsgReply(rcvid, EOK, NULL, 0);
			continue;
		}
		if (msg.type > _IO_BASE && msg.type <= _IO_MAX) {
			MsgError(rcvid, ENOSYS);
			continue;
		}
		switch (msg.type) {
		case SERVO_GET_STATE: {
			struct servo_state copy;
			pthread_mutex_lock(&lock);
			copy = state;
			pthread_mutex_unlock(&lock);
			MsgReply(rcvid, EOK, &copy, sizeof(copy));
			break;
		}
		case SERVO_SET_TARGET: {
			double degrees = msg.target.degrees;
			int clamped = 0;
			if (!(degrees == degrees)) {            /* NaN */
				MsgError(rcvid, EINVAL);
				break;
			}
			if (degrees > 170.0) { degrees = 170.0; clamped = 1; }
			if (degrees < -170.0) { degrees = -170.0; clamped = 1; }
			pthread_mutex_lock(&lock);
			target_request = degrees;
			clamped_request = clamped;
			pthread_mutex_unlock(&lock);
			MsgReply(rcvid, clamped, NULL, 0);
			break;
		}
		case SERVO_RESET_STATS:
			pthread_mutex_lock(&lock);
			state.stat_steps = state.overruns = state.late = 0;
			state.latency_max_ns = state.latency_sum_ns = 0;
			memset(state.histogram, 0, sizeof(state.histogram));
			pthread_mutex_unlock(&lock);
			MsgReply(rcvid, EOK, NULL, 0);
			break;
		default:
			MsgError(rcvid, ENOSYS);
		}
	}
	pthread_join(thread, NULL);
	name_detach(name, 0);
	return 0;
}
