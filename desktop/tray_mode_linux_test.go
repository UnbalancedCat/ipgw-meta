package main

import (
	"context"
	"errors"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestTrayHostOwners(t *testing.T) {
	for _, tt := range []struct {
		name    string
		gnome   string
		watcher string
		err     error
		want    bool
	}{
		{name: "GNOME AppIndicator", gnome: ":1.32", watcher: ":1.32", want: true},
		{name: "another tray host", gnome: ":1.32", watcher: ":1.33"},
		{name: "KDE", watcher: ":1.33"},
		{name: "GNOME without AppIndicator yet", gnome: ":1.32"},
		{name: "bus unavailable", err: context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := gnomeOwnsTray(context.Background(), func(_ context.Context, name string) (string, error) {
				if name == gnomeShellName {
					return tt.gnome, tt.err
				}
				if name == statusWatcherName {
					return tt.watcher, nil
				}
				t.Fatalf("unexpected bus name %q", name)
				return "", nil
			})
			if got != tt.want || !errors.Is(err, tt.err) {
				t.Fatalf("gnomeOwnsTray() = (%t, %v), want (%t, %v)", got, err, tt.want, tt.err)
			}
		})
	}
}

func TestTrayHostRechecksWhenOwnerChanges(t *testing.T) {
	changes := make(chan *dbus.Signal, 2)
	changes <- &dbus.Signal{Name: "org.freedesktop.DBus.NameAcquired", Body: []any{":1.32"}}
	changes <- &dbus.Signal{Name: nameOwnerChanged, Body: []any{statusWatcherName, "", ":1.32"}}
	close(changes)
	if !waitForTrayOwnerChange(context.Background(), changes) {
		t.Fatal("watcher registration should trigger an update")
	}
	if waitForTrayOwnerChange(context.Background(), changes) {
		t.Fatal("disconnected bus should stop the listener")
	}
}
