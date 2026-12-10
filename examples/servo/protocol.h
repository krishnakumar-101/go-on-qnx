/*
 * Messages between the servo controller (C) and its gateway (Go).
 * Every message starts with a 16-bit type above the QNX I/O message range.
 * Keep in step with examples/servo/gateway/protocol.go.
 */
#ifndef GOQNX_SERVO_PROTOCOL_H
#define GOQNX_SERVO_PROTOCOL_H

#include <stdint.h>

#define SERVO_NAME      "goqnx-servo"   /* the controller, registered with name_attach */
#define SERVO_EVENTS    "goqnx-events"  /* the gateway, to which the controller sends pulses */

enum {
	SERVO_GET_STATE = 0x1001,   /* -> struct servo_state */
	SERVO_SET_TARGET = 0x1002,  /* struct servo_target -> status 1 if clamped */
	SERVO_RESET_STATS = 0x1003, /* -> status */
};

/* Pulse codes sent to the gateway. The value is the control step number. */
enum {
	SERVO_EVENT_SETTLED = 1,    /* the position reached the target */
	SERVO_EVENT_CLAMPED = 2,    /* a target outside the travel limits was clamped */
};

#define SERVO_BUCKETS 8         /* histogram of wake-up lateness; upper bounds below */
#define SERVO_BUCKET_BOUNDS_US { 10, 25, 50, 100, 250, 500, 1000 }

struct servo_target {
	uint16_t type;
	uint16_t zero[3];
	double degrees;
};

struct servo_state {
	uint64_t steps;             /* control steps since start */
	uint64_t stat_steps;        /* control steps since the statistics were reset */
	uint64_t overruns;          /* timer periods missed entirely */
	uint64_t late;              /* steps that waited more than half a period too long */
	uint64_t latency_max_ns;
	uint64_t latency_sum_ns;
	uint64_t histogram[SERVO_BUCKETS];
	double target, position, velocity;
	int32_t priority;           /* control thread priority */
	int32_t period_us;
	int32_t cpu;                /* CPU the control thread last ran on */
	int32_t settled;
};

#endif
