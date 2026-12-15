package diagnostics

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/transport"
)

type DoctorOptions struct {
	Store   *config.Store
	BaseDir string
	Version string
	Request app.RequestOptions
	Probe   bool
}

type Check struct {
	// Let interactive views distinguish online and offline without parsing
	// the CLI summary or extending the public JSON contract.
	Session         ipgw.SessionState `json:"-"`
	FailureStage    string            `json:"failure_stage,omitempty"`
	SuspectedFakeIP bool              `json:"suspected_fake_ip,omitempty"`
	ID              string            `json:"id"`
	Status          string            `json:"status"`
	Summary         string            `json:"summary"`
}

type Report struct {
	Version    string  `json:"version"`
	OS         string  `json:"os"`
	Arch       string  `json:"arch"`
	ConfigPath string  `json:"config_path,omitempty"`
	Probed     bool    `json:"probed"`
	Checks     []Check `json:"checks"`
}

// Doctor emits checks in order and returns the first failure together with
// the complete report. Cancellation aborts the report. Only Probe is allowed
// to make a network request, and no check reads credentials.
func Doctor(ctx context.Context, gw Gateway, opts DoctorOptions, receive func(Check)) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if opts.Store == nil {
		return Report{}, configError(errors.New("missing configuration store"))
	}
	if opts.BaseDir == "" {
		opts.BaseDir = filepath.Dir(opts.Store.Path)
	}
	report := Report{
		Version: opts.Version, OS: runtime.GOOS, Arch: runtime.GOARCH, ConfigPath: opts.Store.Path,
		Probed: opts.Probe, Checks: make([]Check, 0, 5),
	}
	var firstErr error
	emit := func(check Check, err error) {
		if firstErr == nil {
			firstErr = err
		}
		report.Checks = append(report.Checks, check)
		if receive != nil && ctx.Err() == nil {
			receive(check)
		}
	}
	emit(Check{
		ID: "version", Status: "pass",
		Summary: fmt.Sprintf("IPGW-Meta %s (%s/%s, %s)", opts.Version, runtime.GOOS, runtime.GOARCH, runtime.Version()),
	}, nil)
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	cfg, check, err := checkConfig(opts.Store)
	emit(check, err)
	var profileBind string
	if err == nil && ctx.Err() == nil {
		bind, profiles, profileErr := checkProfiles(cfg, opts)
		profileBind = bind
		emit(profiles, profileErr)
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	emit(checkNetwork(ctx, gw, opts.Request, profileBind))
	if opts.Probe && ctx.Err() == nil {
		emit(checkGateway(ctx, gw, opts.Request))
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	return report, firstErr
}

func configError(err error) error {
	return &ipgw.Error{Code: ipgw.CodeConfig, Message: "configuration error", Cause: err}
}

func checkConfig(store *config.Store) (config.Config, Check, error) {
	check := Check{ID: "config", Status: "fail"}
	if store.MigrationJournal != "" {
		if _, err := os.Lstat(store.MigrationJournal); err == nil {
			check.Summary = "pending migration journal exists; recover migration before modifying profiles"
			return config.Config{}, check, configError(errors.New("pending migration journal exists"))
		} else if !errors.Is(err, os.ErrNotExist) {
			check.Summary = "unable to inspect migration journal"
			return config.Config{}, check, configError(err)
		}
	}
	cfg, found, err := store.Load()
	if err != nil {
		check.Summary = "configuration file is unreadable or invalid"
		return config.Config{}, check, configError(err)
	}
	if !found {
		check.Status = "warn"
		check.Summary = "no configuration file found yet; run 'ipgw-meta profile add' to create a profile"
	} else {
		check.Status = "pass"
		check.Summary = "configuration file is readable and valid"
	}
	return cfg, check, nil
}

func checkProfiles(cfg config.Config, opts DoctorOptions) (string, Check, error) {
	check := Check{ID: "profiles", Status: "pass"}
	if len(cfg.Profiles) == 0 {
		check.Status = "warn"
		check.Summary = "no profiles configured"
		return "", check, nil
	}
	counts := map[config.CredentialProvider]int{}
	issues := 0
	for _, p := range cfg.Profiles {
		counts[p.Credential.Provider]++
		// Never look up an environment variable, read a file's contents or
		// open a keyring. File inspection checks metadata only.
		if p.Credential.Provider == config.ProviderFile && config.InspectCredentialFile(p.Credential, opts.BaseDir) != nil {
			issues++
		}
	}
	parts := make([]string, 0, 4)
	for _, prov := range []config.CredentialProvider{config.ProviderKeyring, config.ProviderEnv, config.ProviderFile, config.ProviderPrompt} {
		if c := counts[prov]; c > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", prov, c))
		}
	}
	check.Summary = fmt.Sprintf("%d profile(s) configured (%s)", len(cfg.Profiles), strings.Join(parts, ", "))
	if cfg.DefaultProfile != "" {
		check.Summary += "; default configured"
	}
	if counts[config.ProviderEnv] > 0 {
		check.Summary += "; env values not checked"
	}
	if issues > 0 {
		check.Status = "warn"
		check.Summary += fmt.Sprintf("; %d profile(s) have unreadable credential files", issues)
	}
	if opts.Request.Profile == "" && cfg.DefaultProfile == "" {
		return "", check, nil
	}
	profile, _, err := cfg.Profile(opts.Request.Profile)
	if err != nil {
		check.Status = "fail"
		check.Summary = "requested profile does not exist"
		return "", check, configError(err)
	}
	return profile.Network.BindIP, check, nil
}

func checkNetwork(ctx context.Context, gw Gateway, request app.RequestOptions, profileBind string) (Check, error) {
	check := Check{ID: "network", Status: "fail"}
	ifaces, err := gw.ListInterfaces(ctx)
	if err != nil {
		check.Summary = "failed to enumerate local IPv4 interfaces"
		return check, err
	}
	bind, err := app.ResolveBindIP(request, profileBind)
	if err != nil {
		check.Summary = "invalid IPv4 binding policy"
		return check, configError(err)
	}
	ips := make(map[string]bool, len(ifaces))
	for _, iface := range ifaces {
		if iface.IP.Is4() {
			ips[iface.IP.String()] = true
		}
	}
	switch {
	case len(ips) == 0:
		check.Status = "warn"
		check.Summary = "no active non-loopback IPv4 interfaces detected"
	case bind == "":
		check.Status = "pass"
		check.Summary = fmt.Sprintf("%d active IPv4 interface(s) available", len(ips))
	case ips[bind]:
		check.Status = "pass"
		check.Summary = fmt.Sprintf("%d active IPv4 interface(s); bound IPv4 is present", len(ips))
	default:
		check.Status = "warn"
		check.Summary = fmt.Sprintf("%d active IPv4 interface(s); configured bind IPv4 is not currently active", len(ips))
	}
	return check, nil
}

var probeAdvice = map[string]string{
	"dns":           "DNS 解析失败，请检查当前网络的 DNS 配置",
	"tcp":           "TCP 连接失败，请检查网卡绑定、路由和网关端口",
	"tls":           "TLS 握手失败，请检查系统时间与证书信任",
	"http":          "HTTP 响应异常，请检查网关服务和网络策略",
	"gateway_parse": "网关响应无法解析，请核对客户端版本与协议兼容性",
	"unknown":       "无法定位失败阶段，请先检查本机配置与网络",
}

func ValidFailureStage(stage string) bool {
	_, ok := probeAdvice[stage]
	return ok
}

func checkGateway(ctx context.Context, gw Gateway, request app.RequestOptions) (Check, error) {
	probeCtx, trace := transport.WithProbe(ctx)
	status, err := gw.Status(probeCtx, request)
	if err == nil {
		return Check{
			ID: "gateway", Status: "pass", Session: status.Session,
			Summary: fmt.Sprintf("gateway reachable (network=%s, session=%s)", status.Network, status.Session),
		}, nil
	}
	stage, fake := trace.Failure()
	code := ipgw.CodeOf(err)
	// A gateway implementation can supply arbitrary error text or codes.
	// Summaries may only include public error codes and known advice.
	switch code {
	case ipgw.CodeProtocolChanged:
		var sdk *ipgw.Error
		if errors.As(err, &sdk) && sdk.Details.ProtocolPart == "gateway_status" {
			stage, fake = "gateway_parse", false
		}
	case ipgw.CodeInvalidArgument, ipgw.CodeConfig, ipgw.CodeNetwork, ipgw.CodeAuthentication,
		ipgw.CodeSessionConflict, ipgw.CodeInteractionRequired, ipgw.CodeUnsupported:
	default:
		code = ipgw.CodeInternal
	}
	summary := fmt.Sprintf("%s (%s)", probeAdvice[stage], code)
	if fake {
		summary += "。疑似 Fake-IP，请核对分流与 DNS 规则"
	}
	return Check{ID: "gateway", Status: "fail", FailureStage: stage, SuspectedFakeIP: fake, Summary: summary}, err
}
