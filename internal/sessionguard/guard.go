// Package sessionguard binds an interactive confirmation to the gateway
// identity observed before the user authorized a session change.
package sessionguard

import (
	"context"
	"net/netip"
)

type key struct{}

type identity struct {
	username string
	ip       netip.Addr
}

// WithExpected records the session being removed, not the requested login.
func WithExpected(ctx context.Context, username string, ip netip.Addr) context.Context {
	return context.WithValue(ctx, key{}, identity{username: username, ip: ip})
}

// Matches leaves ordinary calls unchanged. A guarded call must still see
// the same online account and IP, even if it would otherwise be a no-op.
func Matches(ctx context.Context, online bool, username string, ip netip.Addr) bool {
	want, guarded := ctx.Value(key{}).(identity)
	if !guarded {
		return true
	}
	return online && username != "" && ip.IsValid() && username == want.username && ip == want.ip
}
