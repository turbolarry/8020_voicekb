package main

import "github.com/godbus/dbus/v5"

const quietMillis = 1500
const quietFrames = quietMillis / 20

// 20 ms frames. Ignore short clicks and allow natural pauses while talking.
type endpoint struct {
	sum                                 int64
	count, frames, voiced, quiet, level int
	heard, done                         bool
}

func (e *endpoint) sample(v int16) {
	e.sum += int64(v) * int64(v)
	e.count++
	if e.count < 320 {
		return
	}
	e.frames++
	power := e.sum / 320
	e.level = 0
	for _, threshold := range []int64{10000, 40000, 160000, 640000, 2560000} {
		if power > threshold {
			e.level++
		}
	}
	if power >= 180*180 {
		e.voiced++
		if e.voiced >= 4 {
			e.heard = true
		}
		e.quiet = 0
	} else {
		if e.voiced > 0 {
			e.voiced--
		}
		e.quiet++
	}
	e.done = (e.heard && e.quiet >= quietFrames) || (!e.heard && e.frames >= 300) || e.frames >= 1500
	e.count = 0
	e.sum = 0
}

// State is private to the starting caller. No audio or transcript broadcasts.
func (b *bridge) State(sender dbus.Sender, id string) (int32, *dbus.Error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.active
	if s == nil || s.owner != sender || id != s.id || s.working {
		return -1, nil
	}
	s.audio.mu.Lock()
	defer s.audio.mu.Unlock()
	if s.audio.gate.done {
		return 6, nil
	}
	return int32(s.audio.gate.level), nil
}
