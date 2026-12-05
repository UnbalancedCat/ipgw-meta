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

	defaultListen := envOrDefault("IPGW_WEB_LISTEN", "127.0.0.1:19234")
	defaultConfig := os.Getenv("IPGW_CONFIG")
	defaultTrustProxy := strings.EqualFold(os.Getenv("IPGW_WEB_TRUST_PROXY_HTTPS"), "true") || os.Getenv("IPGW_WEB_TRUST_PROXY_HTTPS") == "1"

	listenAddr := fs.String("listen", defaultListen, "TCP address to listen on (non-loopback requires IPGW_WEB_TOKEN or --token-file)")
	configPath := fs.String("config", defaultConfig, "Path to ipgw-meta config.yaml")
	tokenFile := fs.String("token-file", "", "Path to a file containing the admin token (never pass tokens as CLI flags)")
	trustProxyHTTPS := fs.Bool("trust-proxy-https", defaultTrustProxy, "Trust X-Forwarded-Proto: https from a reverse proxy")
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

	svc := app.New(paths, nil, io.Discard)
	kaCfg := webui.DefaultKeepAliveConfig()
	kaCfg.Enabled = *keepAliveEnabled
	kaCfg.Profile = strings.TrimSpace(*keepAliveProfile)
	kaCfg.IntervalSeconds = *keepAliveInterval
	kaCfg.AutoSwitch = *keepAliveAutoSwitch

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv, err := webui.NewServer(webui.Options{
		ListenAddr:       strings.TrimSpace(*listenAddr),
		AdminToken:       adminToken,
		TrustProxyHTTPS:  *trustProxyHTTPS,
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
	_, _ = fmt.Fprintf(stderr, "ipgw-web %s listening on http://%s (auth: %s, keepalive: %v)\n", version, strings.TrimSpace(*listenAddr), authMode, kaCfg.Enabled)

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

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
