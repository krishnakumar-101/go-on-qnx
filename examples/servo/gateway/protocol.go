//go:build qnx

package main

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/krishnakumar-101/go-on-qnx/qnx"
)

// Keep in step with examples/servo/protocol.h.
const (
	servoName  = "goqnx-servo"
	eventsName = "goqnx-events"

	msgGetState   = 0x1001
	msgSetTarget  = 0x1002
	msgResetStats = 0x1003

	eventSettled = 1
	eventClamped = 2

	buckets   = 8
	stateSize = 6*8 + buckets*8 + 3*8 + 4*4
)

// bucketBoundsUS are the upper bounds of the latency histogram, in
// microseconds. The last bucket has no upper bound.
var bucketBoundsUS = [buckets - 1]uint64{10, 25, 50, 100, 250, 500, 1000}

// State mirrors struct servo_state.
type State struct {
	Steps        uint64          `json:"steps"`
	StatSteps    uint64          `json:"stat_steps"`
	Overruns     uint64          `json:"overruns"`
	Late         uint64          `json:"late"`
	LatencyMaxNS uint64          `json:"latency_max_ns"`
	LatencySumNS uint64          `json:"latency_sum_ns"`
	Histogram    [buckets]uint64 `json:"histogram"`
	Target       float64         `json:"target_deg"`
	Position     float64         `json:"position_deg"`
	Velocity     float64         `json:"velocity_deg_s"`
	Priority     int32           `json:"priority"`
	PeriodUS     int32           `json:"period_us"`
	CPU          int32           `json:"cpu"`
	Settled      bool            `json:"settled"`
}

func getState(c *qnx.Conn) (State, error) {
	var req [2]byte
	binary.LittleEndian.PutUint16(req[:], msgGetState)
	var b [stateSize]byte
	if _, err := c.Send(req[:], b[:]); err != nil {
		return State{}, err
	}
	le := binary.LittleEndian
	s := State{
		Steps:        le.Uint64(b[0:]),
		StatSteps:    le.Uint64(b[8:]),
		Overruns:     le.Uint64(b[16:]),
		Late:         le.Uint64(b[24:]),
		LatencyMaxNS: le.Uint64(b[32:]),
		LatencySumNS: le.Uint64(b[40:]),
	}
	off := 48
	for i := range s.Histogram {
		s.Histogram[i] = le.Uint64(b[off:])
		off += 8
	}
	s.Target = math.Float64frombits(le.Uint64(b[off:]))
	s.Position = math.Float64frombits(le.Uint64(b[off+8:]))
	s.Velocity = math.Float64frombits(le.Uint64(b[off+16:]))
	off += 24
	s.Priority = int32(le.Uint32(b[off:]))
	s.PeriodUS = int32(le.Uint32(b[off+4:]))
	s.CPU = int32(le.Uint32(b[off+8:]))
	s.Settled = le.Uint32(b[off+12:]) != 0
	return s, nil
}

// setTarget asks the controller to move to degrees and reports whether the
// controller clamped the request to its travel limits.
func setTarget(c *qnx.Conn, degrees float64) (clamped bool, err error) {
	var req [16]byte
	binary.LittleEndian.PutUint16(req[:], msgSetTarget)
	binary.LittleEndian.PutUint64(req[8:], math.Float64bits(degrees))
	status, err := c.Send(req[:], nil)
	return status != 0, err
}

func resetStats(c *qnx.Conn) error {
	var req [2]byte
	binary.LittleEndian.PutUint16(req[:], msgResetStats)
	_, err := c.Send(req[:], nil)
	return err
}

func eventName(code int) string {
	switch code {
	case eventSettled:
		return "settled"
	case eventClamped:
		return "clamped"
	}
	return fmt.Sprintf("code-%d", code)
}
