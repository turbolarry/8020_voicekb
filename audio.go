// Offline voice service. Only the current org.maliit.server owner can start
// a stream. Audio stays in a bounded RAM buffer and a pipe to the recognizer.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/jfreymuth/pulse"
)

const service = "org.callback8020.Dictation"
const limit = 16000 * 30 * 2

type audio struct {
	mu     sync.Mutex
	data   []byte
	closed bool
	gate   endpoint
}

func (a *audio) write(samples []int16) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return len(samples), nil
	}
	for _, v := range samples {
		if len(a.data) >= limit || a.gate.done {
			break
		}
		a.gate.sample(v)
		a.data = binary.LittleEndian.AppendUint16(a.data, uint16(v))
	}
	return len(samples), nil
}
func (a *audio) finish() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closed = true
	p := a.data
	a.data = nil
	return p
}

type session struct {
	owner       dbus.Sender
	id          string
	audio       audio
	closeStream func()
	ctx         context.Context
	cancel      context.CancelFunc
	timer       *time.Timer
	working     bool
}
type bridge struct {
	mu      sync.Mutex
	active  *session
	allowed func(dbus.Sender) bool
	open    func(*audio) (func(), error)
	decode  func(context.Context, []byte) (string, error)
}

func microphone(a *audio) (func(), error) {
	c, err := pulse.NewClient(pulse.ClientApplicationName("8020 Dictation"), pulse.ClientServerString(filepath.Join("/run/user", strconv.Itoa(os.Getuid()), "pulse/native")))
	if err != nil {
		return nil, err
	}
	stream, err := c.NewRecord(pulse.Int16Writer(a.write), pulse.RecordMono, pulse.RecordSampleRate(16000), pulse.RecordBufferFragmentSize(3200))
	if err != nil {
		c.Close()
		return nil, err
	}
	if stream.SampleRate() != 16000 || stream.Channels() != 1 {
		stream.Close()
		c.Close()
		return nil, errors.New("format")
	}
	stream.Start()
	return func() { stream.Stop(); stream.Close(); c.Close() }, nil
}
func recognize(ctx context.Context, dir string, pcm []byte) (string, error) {
	if len(pcm) < 9600 || len(pcm) > limit {
		return "", errors.New("duration")
	}
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "futo-keyboard-voice"), filepath.Join(dir, "tiny_acft_q8_0.bin"), "/dev/stdin", "en")
	cmd.Stdin = bytes.NewReader(pcm)
	out, err := cmd.Output()
	defer clear(out)
	if err != nil {
		return "", err
	}
	return strings.Join(strings.Fields(string(out)), " "), nil
}
func (b *bridge) Start(sender dbus.Sender, id string) (bool, *dbus.Error) {
	if !b.allowed(sender) || len(id) == 0 || len(id) > 64 {
		return false, nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.active != nil {
		return false, nil
	}
	s := &session{owner: sender, id: id}
	closeStream, err := b.open(&s.audio)
	if err != nil {
		return false, nil
	}
	s.closeStream = closeStream
	s.ctx, s.cancel = context.WithCancel(context.Background())
	b.active = s
	s.timer = time.AfterFunc(31*time.Second, func() { b.abort(s) })
	return true, nil
}
func (b *bridge) drop(s *session) {
	s.timer.Stop()
	s.cancel()
	if s.closeStream != nil {
		s.closeStream()
		s.closeStream = nil
	}
	clear(s.audio.finish())
	b.active = nil
}
func (b *bridge) abort(s *session) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.active == s {
		b.drop(s)
	}
}
func (b *bridge) Cancel(sender dbus.Sender, id string) (bool, *dbus.Error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.active
	if s == nil || s.owner != sender || id != s.id {
		return false, nil
	}
	b.drop(s)
	return true, nil
}
func (b *bridge) Finish(sender dbus.Sender, id string) (string, *dbus.Error) {
	b.mu.Lock()
	s := b.active
	if s == nil || s.owner != sender || id != s.id || s.working {
		b.mu.Unlock()
		return "", nil
	}
	s.working = true
	s.timer.Stop()
	s.closeStream()
	s.closeStream = nil
	pcm := s.audio.finish()
	heard := s.audio.gate.heard
	b.mu.Unlock()
	defer clear(pcm)
	if !heard {
		b.abort(s)
		return "", nil
	}
	ctx, cancel := context.WithTimeout(s.ctx, 18*time.Second)
	defer cancel()
	text, err := b.decode(ctx, pcm)
	valid := err == nil && ctx.Err() == nil && b.allowed(sender)
	b.mu.Lock()
	defer b.mu.Unlock()
	if s != b.active {
		return "", nil
	}
	b.drop(s)
	if !valid {
		return "", nil
	}
	return text, nil
}
