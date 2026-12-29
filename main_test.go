package main

import (
	"context"
	"github.com/godbus/dbus/v5"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func frames(a *audio, n int, amp int16) {
	samples := make([]int16, 320*n)
	for i := range samples {
		samples[i] = amp
	}
	a.write(samples)
}
func TestPause(t *testing.T) {
	var a audio
	frames(&a, 15, 500)
	frames(&a, 70, 20) // 1.40 seconds, then speech resumes
	if a.gate.done {
		t.Fatal("short pause")
	}
	frames(&a, 14, 850)
	frames(&a, 74, 0) // 1.48 seconds
	if a.gate.done {
		t.Fatal("stopped early")
	}
	frames(&a, 1, 0)
	if !a.gate.done || !a.gate.heard {
		t.Fatal("missed end")
	}
}
func TestNoSpeech(t *testing.T) {
	var a audio
	frames(&a, 2, 500)
	frames(&a, 298, 35)
	if a.gate.heard || !a.gate.done {
		t.Fatal("click / silence")
	}
}
func TestLimit(t *testing.T) {
	var a audio
	frames(&a, 1600, 600)
	if !a.gate.done || len(a.data) != limit {
		t.Fatal("cap")
	}
}
func stub() *bridge {
	return &bridge{allowed: func(s dbus.Sender) bool { return s == ":1.1" }, open: func(a *audio) (func(), error) { frames(a, 18, 500); return func() {}, nil }, decode: func(context.Context, []byte) (string, error) { return "ok", nil }}
}
func TestOwnerAndOnce(t *testing.T) {
	b := stub()
	if ok, _ := b.Start(":1.2", "x"); ok {
		t.Fatal("wrong sender")
	}
	if ok, _ := b.Start(":1.1", "x"); !ok {
		t.Fatal("refused")
	}
	if ok, _ := b.Start(":1.1", "y"); ok {
		t.Fatal("overlap")
	}
	if result, _ := b.Finish(":1.2", "x"); result != "" {
		t.Fatal("wrong owner")
	}
	if result, _ := b.Finish(":1.1", "x"); result != "ok" {
		t.Fatal("no result")
	}
	if result, _ := b.Finish(":1.1", "x"); result != "" {
		t.Fatal("duplicate")
	}
}
func TestCancelLateResult(t *testing.T) {
	b := stub()
	entered := make(chan bool)
	out := make(chan string)
	b.decode = func(c context.Context, p []byte) (string, error) { close(entered); <-c.Done(); return "late", nil }
	b.Start(":1.1", "x")
	go func() { r, _ := b.Finish(":1.1", "x"); out <- r }()
	<-entered
	b.Cancel(":1.1", "x")
	if <-out != "" {
		t.Fatal("stale text")
	}
}
func TestVoiceWorker(t *testing.T) {
	if os.Getenv("TEST_VOICE") != "1" {
		t.Skip("set TEST_VOICE=1 with local speech sample")
	}
	pcm, e := os.ReadFile("../build/test.pcm")
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	for name, src := range map[string]string{"futo-keyboard-voice": "../build/voice-mac", "tiny_acft_q8_0.bin": "../upstream/voice/models/tiny_acft_q8_0.bin"} {
		p, _ := filepath.Abs(src)
		if e = os.Symlink(p, filepath.Join(dir, name)); e != nil {
			t.Fatal(e)
		}
	}
	b := stub()
	b.open = func(a *audio) (func(), error) {
		for i := 0; i+1 < len(pcm); i += 2 {
			a.write([]int16{int16(pcm[i]) | int16(pcm[i+1])<<8})
		}
		frames(a, 85, 0)
		return func() {}, nil
	}
	b.decode = func(c context.Context, p []byte) (string, error) { return recognize(c, dir, p) }
	b.Start(":1.1", "sentence")
	if v, _ := b.State(":1.1", "sentence"); v != 6 {
		t.Fatal("no auto finish")
	}
	got, _ := b.Finish(":1.1", "sentence")
	t.Log(got)
	if !strings.Contains(strings.ToLower(got), "camera") {
		t.Fatal("transcription")
	}
}
