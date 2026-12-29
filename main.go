//go:build !lab && !termtest

package main

import (
	"context"
	"github.com/godbus/dbus/v5"
	"os"
	"path/filepath"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	dir := filepath.Dir(exe)
	for _, name := range []string{"tiny_acft_q8_0.bin", "futo-keyboard-voice"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			os.Exit(1)
		}
	}
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		os.Exit(1)
	}
	defer bus.Close()
	allowed := func(sender dbus.Sender) bool {
		var owner string
		return bus.BusObject().Call("org.freedesktop.DBus.GetNameOwner", 0, "org.maliit.server").Store(&owner) == nil && owner == string(sender)
	}
	b := &bridge{allowed: allowed, open: microphone, decode: func(ctx context.Context, p []byte) (string, error) { return recognize(ctx, dir, p) }}
	if bus.Export(b, "/Dictation", service) != nil {
		os.Exit(1)
	}
	change := make(chan *dbus.Signal, 8)
	bus.Signal(change)
	if bus.AddMatchSignal(dbus.WithMatchSender("org.freedesktop.DBus"), dbus.WithMatchInterface("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, "org.maliit.server")) != nil {
		os.Exit(1)
	}
	result, err := bus.RequestName(service, dbus.NameFlagDoNotQueue)
	if err != nil || result != dbus.RequestNameReplyPrimaryOwner {
		os.Exit(1)
	}
	for sig := range change {
		if sig != nil && sig.Sender == "org.freedesktop.DBus" && len(sig.Body) == 3 && sig.Body[0] == "org.maliit.server" {
			b.mu.Lock()
			if s := b.active; s != nil && string(s.owner) == sig.Body[1] {
				b.drop(s)
			}
			b.mu.Unlock()
		}
	}
}
