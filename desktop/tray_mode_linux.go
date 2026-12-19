package main

import (
	"context"
	"errors"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	sessionBusName    = "org.freedesktop.DBus"
	nameOwnerChanged  = sessionBusName + ".NameOwnerChanged"
	gnomeShellName    = "org.gnome.Shell"
	statusWatcherName = "org.kde.StatusNotifierWatcher"
	trayBusTimeout    = 2 * time.Second
	trayBusRetry      = 5 * time.Second
)

func watchTrayHost(ctx context.Context, setActive func(bool)) {
	for ctx.Err() == nil {
		watchTraySessionBus(ctx, setActive)
		if ctx.Err() != nil {
			return
		}
		setActive(false)
		timer := time.NewTimer(trayBusRetry)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func watchTraySessionBus(ctx context.Context, setActive func(bool)) {
	conn, err := dbus.SessionBusPrivateNoAutoStartup(dbus.WithContext(ctx))
	if err != nil {
		return
	}
	defer conn.Close()
	if !prepareTraySessionBus(ctx, conn) {
		return
	}

	changes := make(chan *dbus.Signal, 8)
	conn.Signal(changes)
	defer conn.RemoveSignal(changes)
	setup, cancel := context.WithTimeout(ctx, trayBusTimeout)
	for _, name := range []string{gnomeShellName, statusWatcherName} {
		err = conn.AddMatchSignalContext(setup,
			dbus.WithMatchSender(sessionBusName),
			dbus.WithMatchObjectPath("/org/freedesktop/DBus"),
			dbus.WithMatchInterface(sessionBusName),
			dbus.WithMatchMember("NameOwnerChanged"),
			dbus.WithMatchArg(0, name),
		)
		if err != nil {
			cancel()
			return
		}
	}
	cancel()

	for {
		probe, cancel := context.WithTimeout(ctx, trayBusTimeout)
		active, err := gnomeOwnsTray(probe, func(ctx context.Context, name string) (string, error) {
			return trayBusOwner(ctx, conn, name)
		})
		cancel()
		if err != nil || ctx.Err() != nil {
			return
		}
		setActive(active)

		// The app can start before GNOME's AppIndicator extension registers.
		// Subscribe before the first probe and recheck both owners on changes.
		if !waitForTrayOwnerChange(conn.Context(), changes) {
			return
		}
	}
}

func prepareTraySessionBus(ctx context.Context, conn *dbus.Conn) bool {
	deadline, cancel := context.WithTimeout(ctx, trayBusTimeout)
	defer cancel()
	// godbus Auth and Hello don't take a context. Closing this private
	// connection interrupts either call if the session bus stops responding.
	stop := context.AfterFunc(deadline, func() { _ = conn.Close() })
	defer stop()
	return conn.Auth(nil) == nil && conn.Hello() == nil && deadline.Err() == nil
}

func waitForTrayOwnerChange(ctx context.Context, changes <-chan *dbus.Signal) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case signal := <-changes:
			if signal == nil {
				return false
			}
			if signal.Name == nameOwnerChanged && len(signal.Body) == 3 {
				name, _ := signal.Body[0].(string)
				if name == gnomeShellName || name == statusWatcherName {
					return true
				}
			}
		}
	}
}

func trayBusOwner(ctx context.Context, conn *dbus.Conn, name string) (string, error) {
	var owner string
	err := conn.BusObject().CallWithContext(ctx, sessionBusName+".GetNameOwner", 0, name).Store(&owner)
	var busErr dbus.Error
	if errors.As(err, &busErr) && busErr.Name == sessionBusName+".Error.NameHasNoOwner" {
		return "", nil
	}
	return owner, err
}

func gnomeOwnsTray(ctx context.Context, owner func(context.Context, string) (string, error)) (bool, error) {
	gnome, err := owner(ctx, gnomeShellName)
	if err != nil || gnome == "" {
		return false, err
	}
	watcher, err := owner(ctx, statusWatcherName)
	return err == nil && gnome == watcher, err
}
