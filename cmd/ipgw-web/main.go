package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/webui"
)

var (
	version     = "dev"
	coreVersion = ""
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ipgw-web", flag.ContinueOnError)
	fs.SetOutput(stderr)

	listenAddr := fs.String("listen", "", "TCP address to listen on (non-loopback requires IPGW_WEB_TOKEN or --token-file)")
	configPath := fs.String("config", os.Getenv("IPGW_CONFIG"), "Path to ipgw-meta config.yaml")
	webConfigPath := fs.String("web-config", os.Getenv("IPGW_WEB_CONFIG"), "Path to ipgw-web.yaml server config (defaults to <config-dir>/ipgw-web.yaml)")
	tokenFile := fs.String("token-file", "", "Path to a file containing the admin token (never pass tokens as CLI flags)")
	trustProxy := fs.Bool("trust-proxy", false, "Trust reverse-proxy headers (X-Forwarded-Host, X-Forwarded-Proto / Forwarded)")
	trustProxyHTTPS := fs.Bool("trust-proxy-https", false, "Alias of --trust-proxy for trusting HTTPS reverse-proxy headers")
	trustedProxies := fs.String("trusted-proxies", "", "Comma-separated trusted reverse-proxy IPs or CIDRs (empty trusts any proxy when --trust-proxy is enabled)")
	allowedOrigins := fs.String("allowed-origins", "", "Comma-separated allowed Origin/host patterns for mutating requests (e.g. https://*.zspace.cn)")
	clickjacking := fs.Bool("clickjacking-protection", true, "Enable X-Frame-Options: DENY / frame-ancestors clickjacking protection")
	keepAliveEnabled := fs.Bool("keepalive", false, "Enable background gateway keep-alive on startup")
	keepAliveProfile := fs.String("keepalive-profile", "", "Profile name for background keep-alive (defaults to default profile)")
	keepAliveInterval := fs.Int("keepalive-interval", 60, "Keep-alive check interval in seconds (min 15)")
	keepAliveAutoSwitch := fs.Bool("keepalive-auto-switch", false, "Allow keep-alive to logout a different online account")
	showVersion := fs.Bool("version", false, "Print version and exit")
	showVersionShort := fs.Bool("V", false, "Print version and exit")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *showVersion || *showVersionShort {
		_, _ = fmt.Fprintf(stdout, "IPGW-Meta WebUI %s\n", version)
		return 0
	}

	explicitFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		explicitFlags[f.Name] = true
	})

	webui.CleanupOldExecutable()

	adminToken, err := loadAdminToken(*tokenFile)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ipgw-web: %v\n", err)
		return 2
	}

	paths, err := config.DefaultPaths()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ipgw-web: resolve config paths: %v\n", err)
		return 2
	}
	if *configPath != "" {
		paths = config.WithConfigPath(paths, *configPath)
	}

	resolvedWebCfgPath := strings.TrimSpace(*webConfigPath)
	if resolvedWebCfgPath == "" {
		resolvedWebCfgPath = webui.DefaultWebConfigPath(paths.BaseDir)
	}
	webCfg, err := webui.LoadWebConfig(resolvedWebCfgPath, true)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ipgw-web: load web config: %v\n", err)
		return 2
	}

	var locks webui.WebConfigLocks

	// Precedence: CLI flags > Environment variables > ipgw-web.yaml > Defaults.
	if envListen := strings.TrimSpace(os.Getenv("IPGW_WEB_LISTEN")); envListen != "" {
		webCfg.Listen = envListen
	}
	if explicitFlags["listen"] && strings.TrimSpace(*listenAddr) != "" {
		webCfg.Listen = strings.TrimSpace(*listenAddr)
	}

	if v, ok := parseEnvBool("IPGW_WEB_TRUST_PROXY"); ok {
		webCfg.TrustProxy = v
		locks.TrustProxy = true
	} else if v, ok := parseEnvBool("IPGW_WEB_TRUST_PROXY_HTTPS"); ok {
		webCfg.TrustProxy = v
		locks.TrustProxy = true
	}
	if explicitFlags["trust-proxy"] {
		webCfg.TrustProxy = *trustProxy
		locks.TrustProxy = true
	}
	if explicitFlags["trust-proxy-https"] && *trustProxyHTTPS {
		webCfg.TrustProxy = true
		locks.TrustProxy = true
	}

	if envProxies, ok := os.LookupEnv("IPGW_WEB_TRUSTED_PROXIES"); ok && strings.TrimSpace(envProxies) != "" {
		webCfg.TrustedProxies = webui.ParseCSVList(envProxies)
		locks.TrustedProxies = true
	}
	if explicitFlags["trusted-proxies"] {
		webCfg.TrustedProxies = webui.ParseCSVList(*trustedProxies)
		locks.TrustedProxies = true
	}

	if envOrigins, ok := os.LookupEnv("IPGW_WEB_ALLOWED_ORIGINS"); ok && strings.TrimSpace(envOrigins) != "" {
		webCfg.AllowedOrigins = webui.ParseCSVList(envOrigins)
		locks.AllowedOrigins = true
	}
	if explicitFlags["allowed-origins"] {
		webCfg.AllowedOrigins = webui.ParseCSVList(*allowedOrigins)
		locks.AllowedOrigins = true
	}

	if v, ok := parseEnvBool("IPGW_WEB_CLICKJACKING_PROTECTION"); ok {
		webCfg.ClickjackingProtection = &v
		locks.ClickjackingProtection = true
	}
	if explicitFlags["clickjacking-protection"] {
		v := *clickjacking
		webCfg.ClickjackingProtection = &v
		locks.ClickjackingProtection = true
	}

	webCfg = webCfg.Normalized()
	if err := webui.ValidateWebConfig(webCfg); err != nil {
		_, _ = fmt.Fprintf(stderr, "ipgw-web: invalid web config: %v\n", err)
		return 2
	}

	svc := app.New(paths, nil, io.Discard)
	kaCfg := webui.DefaultKeepAliveConfig()
	kaCfg.Enabled = *keepAliveEnabled
	kaCfg.Profile = strings.TrimSpace(*keepAliveProfile)
	kaCfg.IntervalSeconds = *keepAliveInterval
	kaCfg.AutoSwitch = *keepAliveAutoSwitch

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv, err := webui.NewServer(webui.Options{
		ListenAddr:       webCfg.Listen,
		AdminToken:       adminToken,
		TrustProxyHTTPS:  webCfg.TrustProxy,
		WebConfig:        &webCfg,
		WebConfigPath:    resolvedWebCfgPath,
		WebConfigLocks:   locks,
		Version:          version,
		CoreVersion:      webui.NormalizeCoreVersion(coreVersion),
		ConfigBaseDir:    paths.BaseDir,
		ConfigFilePath:   paths.ConfigFile,
		KeepAlive:        kaCfg,
		Gateway:          svc,
		Store:            svc.Store,
		OnRequestRestart: stop,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ipgw-web: %v\n", err)
		return 2
	}

	authMode := "disabled (loopback)"
	if adminToken != "" {
		authMode = "admin token required"
	}
	_, _ = fmt.Fprintf(stderr, "ipgw-web %s listening on http://%s (auth: %s, trust_proxy: %v, keepalive: %v)\n",
		version, webCfg.Listen, authMode, webCfg.TrustProxy, kaCfg.Enabled)

	if err := srv.StartAndServe(ctx); err != nil {
		_, _ = fmt.Fprintf(stderr, "ipgw-web: server error: %v\n", err)
		return 1
	}
	return 0
}

func loadAdminToken(tokenFile string) (string, error) {
	if strings.TrimSpace(tokenFile) != "" {
		f, err := os.Open(tokenFile)
		if err != nil {
			return "", fmt.Errorf("read token file: %w", err)
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, 4096))
		if err != nil {
			return "", fmt.Errorf("read token file: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}
	return strings.TrimSpace(os.Getenv("IPGW_WEB_TOKEN")), nil
}

func parseEnvBool(key string) (bool, bool) {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return false, false
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}
