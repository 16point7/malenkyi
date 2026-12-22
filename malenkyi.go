package malenkyi

import (
	"errors"
	"sync/atomic"
	"time"
)

var (
	ErrInvalidMachineID = errors.New("machine ID must be in the range [0, 1023]")
	ErrInvalidEpoch     = errors.New("epoch must not be in the future or more than 2^41-1 milliseconds (~69.7 years) in the past")
)

const (
	numTsBits        = 41
	numMachineIDBits = 10
	numSeqBits       = 12

	maxTs        = (1 << numTsBits) - 1
	maxMachineID = (1 << numMachineIDBits) - 1
	maxSequence  = (1 << numSeqBits) - 1

	maxClockSleep = 10 * time.Millisecond
)

// ID schema:
//
// a                       b                           c             d
// 0 - 00000000000000000000000000000000000000000 - 0000000000 - 000000000000
//
// a)  1 bit : signed bit, always zero
// b) 41 bits: milliseconds since epoch, ~ 69.684 years
// c) 10 bits: machine ID, [0,1023]
// d) 12 bits: sequence, [0,4095]

// ID generator.
// Safe for concurrent use.
type Generator struct {
	machineID int64
	epochMs   int64
	// Last issued timestamp and sequence stored as (timestamp<<numSeqBits) | sequence.
	prevseq atomic.Int64
}

func NewGenerator(epoch time.Time, machineID uint16) (*Generator, error) {
	if machineID > maxMachineID {
		return nil, ErrInvalidMachineID
	}

	now := time.Now()

	if epoch.After(now) || epoch.Before(now.Add(-maxTs*time.Millisecond)) {
		return nil, ErrInvalidEpoch
	}

	return &Generator{machineID: int64(machineID), epochMs: epoch.UnixMilli()}, nil
}

// NextID returns the next unique ID. It is safe for concurrent use.
//
// At most 4096 IDs can be issued per millisecond. If the sequence for the current
// millisecond is exhausted, NextID blocks, by spinning, until the next millisecond.
// Reaching this limit requires a sustained rate of ~4.1 million IDs per second or
// a burst of 4096 IDs within a millisecond, which is unlikely unless generating IDs
// in a tight loop.
//
// If the clock moves backwards, NextID blocks, by sleeping in short intervals, until
// the clock has caught up with the last issued timestamp. This should be rare on a
// properly configured server, where the clock is slewed rather than stepped and the
// generator is initialized after the clock has been synchronized.
//
// NextID panics if the time since epoch overflows 41 bits (~69.7 years).
func (g *Generator) NextID() int64 {
	for {
		prev := g.prevseq.Load()
		prevMs := prev >> numSeqBits

		now := time.Now().UnixMilli() - g.epochMs
		if now > maxTs {
			panic("timestamp overflowed 41 bits")
		}

		var next int64

		switch {
		case now > prevMs:
			next = now << numSeqBits
		case now < prevMs:
			time.Sleep(time.Duration(min(prevMs-now, maxClockSleep.Milliseconds())) * time.Millisecond)
			continue
		case prev&maxSequence == maxSequence:
			continue
		default:
			next = prev + 1
		}

		if g.prevseq.CompareAndSwap(prev, next) {
			return (now << (numMachineIDBits + numSeqBits)) | (g.machineID << numSeqBits) | (next & maxSequence)
		}
	}
}

func (g *Generator) Time(id int64) time.Time {
	return time.UnixMilli(g.epochMs).Add(time.Millisecond * time.Duration(id>>(numMachineIDBits+numSeqBits)))
}

func (g *Generator) MachineID(id int64) uint16 {
	return uint16((id >> numSeqBits) & maxMachineID)
}

func (g *Generator) Sequence(id int64) uint16 {
	return uint16(maxSequence & id)
}

func (g *Generator) Decompose(id int64) (ts time.Time, machineID, seq uint16) {
	return g.Time(id), g.MachineID(id), g.Sequence(id)
}
