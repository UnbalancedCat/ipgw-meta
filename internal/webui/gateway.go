package webui

import (
	"context"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

// Gateway is the minimal subset of *app.Service used by the WebUI server and
// keep-alive scheduler. Keeping it as an interface allows hermetic tests.
type Gateway interface {
	Status(ctx context.Context, options app.RequestOptions) (ipgw.Status, error)
	Login(ctx context.Context, options app.LoginOptions) (ipgw.LoginResult, error)
	Logout(ctx context.Context, options app.RequestOptions) (ipgw.LogoutResult, error)
	ListInterfaces(ctx context.Context) ([]ipgw.Interface, error)
	OpenDashboard(ctx context.Context, options app.DashboardOptions) (app.DashboardSession, error)
}

// ProfileStore is the minimal subset of *config.Store used by the WebUI server.
type ProfileStore interface {
	Load() (config.Config, bool, error)
	Update(func(*config.Config) error) error
}
