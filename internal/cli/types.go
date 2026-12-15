package cli

import (
	"context"
	"io"
	"os"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/updater"
)

type Mode string

const (
	ModeMeta   Mode = "meta"
	ModeLegacy Mode = "legacy"
)

type Gateway interface {
	Status(context.Context, app.RequestOptions) (ipgw.Status, error)
	Login(context.Context, app.LoginOptions) (ipgw.LoginResult, error)
	Logout(context.Context, app.RequestOptions) (ipgw.LogoutResult, error)
	LogoutAll(context.Context) (app.LogoutAllResult, error)
	ListInterfaces(context.Context) ([]ipgw.Interface, error)
	OpenDashboard(context.Context, app.DashboardOptions) (app.DashboardSession, error)
}

type Updater interface {
	Check(context.Context) (updater.CheckResult, error)
	Apply(context.Context, updater.CheckResult) (updater.ApplyResult, error)
}

type GatewayFactory func(config.Paths) Gateway

// TUIOptions supplies the in-process console with the selected CLI target.
// Only the diagnostic terminal is exposed for rendering. Stdout stays untouched.
type TUIOptions struct {
	Gateway Gateway
	Paths   config.Paths
	Input   *os.File
	Output  io.Writer
	Version string
	Profile string
	BindIP  string
}

type Options struct {
	Mode            Mode
	Args            []string
	Paths           config.Paths
	ResolvePaths    func() (config.Paths, error)
	NewGateway      GatewayFactory
	RunTUI          func(context.Context, TUIOptions) error
	Updater         Updater
	Input           *os.File
	Out             io.Writer
	Err             io.Writer
	IsTTY           bool
	Version         string
	ProviderOptions *config.ProviderOptions
}

type globalOptions struct {
	output     outputMode
	configPath string
	profile    string
	bindIP     string
	version    bool
}

type outputMode string

const (
	outputHuman outputMode = "human"
	outputJSON  outputMode = "json"
)
