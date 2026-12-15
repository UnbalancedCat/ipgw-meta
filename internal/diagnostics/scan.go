// Package diagnostics shares the read-only network and configuration checks
// between interactive and single-command clients.
package diagnostics

import (
	"context"
	"errors"
	"net/netip"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
)

type Gateway interface {
	ListInterfaces(context.Context) ([]ipgw.Interface, error)
	Status(context.Context, app.RequestOptions) (ipgw.Status, error)
}

type ScanOptions struct {
	Request app.RequestOptions
	Scope   string
	// Progress runs just before each request, with a one-based position.
	Progress func(position, total int, iface ipgw.Interface)
}

type ScanResult struct {
	Interface ipgw.Interface
	Status    ipgw.Status
	Err       error
}

// Scan reports one result per address in enumeration order. An individual
// timeout doesn't abort the scan, but cancellation or a parent deadline does.
func Scan(ctx context.Context, gateway Gateway, opts ScanOptions, receive func(ScanResult)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	interfaces, err := gateway.ListInterfaces(ctx)
	if err != nil {
		return err
	}
	interfaces, err = selectInterfaces(ctx, opts, interfaces)
	if err != nil {
		return err
	}
	for i, iface := range interfaces {
		if err := ctx.Err(); err != nil {
			return err
		}
		if opts.Progress != nil {
			opts.Progress(i+1, len(interfaces), iface)
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		status, statusErr := gateway.Status(ctx, app.RequestOptions{
			Profile: opts.Request.Profile, BindIP: iface.IP.String(), BindPolicy: app.BindExplicitIP,
		})
		if err := ctx.Err(); err != nil {
			return err
		}
		if errors.Is(statusErr, context.Canceled) {
			return statusErr
		}
		if receive != nil {
			receive(ScanResult{Interface: iface, Status: status, Err: statusErr})
		}
	}
	return ctx.Err()
}

// Bound scope always requires an explicit, unambiguous local address. It
// never resolves profile defaults and never probes an alternative interface.
func selectInterfaces(ctx context.Context, opts ScanOptions, interfaces []ipgw.Interface) ([]ipgw.Interface, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.Scope == "" || opts.Scope == "all" {
		return interfaces, nil
	}
	ip, err := netip.ParseAddr(opts.Request.BindIP)
	if opts.Scope != "bound" || (opts.Request.BindPolicy != app.BindInherit && opts.Request.BindPolicy != app.BindExplicitIP) ||
		err != nil || !ip.Is4() || ip.IsUnspecified() || ip.IsLoopback() || ip.IsMulticast() || ip.IsLinkLocalUnicast() {
		return nil, &ipgw.Error{Code: ipgw.CodeInvalidArgument, Message: "bound scan requires explicit usable IPv4"}
	}
	var matches []ipgw.Interface
	for _, iface := range interfaces {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if iface.IP == ip {
			matches = append(matches, iface)
		}
	}
	if len(matches) != 1 {
		return nil, &ipgw.Error{Code: ipgw.CodeInvalidArgument, Message: "bound scan requires one local address match"}
	}
	return matches, nil
}
