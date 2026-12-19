package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

type commandRuntime struct {
	gateway         Gateway
	updater         Updater
	store           *config.Store
	paths           config.Paths
	render          renderer
	input           *os.File
	isTTY           bool
	profile         string
	bindIP          string
	version         string
	providerOptions config.ProviderOptions
}

func (r commandRuntime) runStatus(ctx context.Context, noArgs bool) int {
	status, err := r.gateway.Status(ctx, app.RequestOptions{Profile: r.profile, BindIP: r.bindIP})
	if err != nil {
		return r.render.failure("status", err)
	}
	wired := toWireStatus(status)
	if r.render.mode == outputHuman {
		r.printStatus(wired)
		if noArgs && wired.Session != string(ipgw.SessionOnline) {
			hasProfiles := false
			if r.store != nil {
				if cfg, _, loadErr := r.store.Load(); loadErr == nil && len(cfg.Profiles) > 0 {
					hasProfiles = true
				}
			}
			if hasProfiles {
				_, _ = fmt.Fprintln(r.render.out, "Next: run 'ipgw-meta login' to connect.")
			} else {
				_, _ = fmt.Fprintln(r.render.out, "Next: configure a profile with 'ipgw-meta profile add ...', then run 'ipgw-meta login'.")
			}
		}
	}
	return r.render.success("status", wired)
}

func (r commandRuntime) runLogin(ctx context.Context, args []string, legacy bool) int {
	switchExisting := false
	method := ipgw.AuthMethodPassword
	var qrProvider ipgw.QRProvider
	qrProviderSet := false
	qrImage := false
	var legacyUsername, legacyPassword string
	usernameSet := false
	passwordSet := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-u" || arg == "--username":
			if !legacy {
				return r.render.failure("login", invalidArgument(fmt.Errorf("legacy username flags are only available in ipgw-legacy")))
			}
			if i+1 >= len(args) {
				return r.render.failure("login", invalidArgument(fmt.Errorf("username flag requires a value")))
			}
			i++
			legacyUsername = args[i]
			usernameSet = true
		case strings.HasPrefix(arg, "--username="):
			if !legacy {
				return r.render.failure("login", invalidArgument(fmt.Errorf("legacy username flags are only available in ipgw-legacy")))
			}
			legacyUsername = strings.TrimPrefix(arg, "--username=")
			usernameSet = true
		case legacy && strings.HasPrefix(arg, "-u") && !strings.HasPrefix(arg, "--") && len(arg) > 2:
			legacyUsername = strings.TrimPrefix(arg, "-u")
			usernameSet = true
		case arg == "-p" || arg == "--password":
			if !legacy {
				return r.render.failure("login", invalidArgument(fmt.Errorf("password flags are only available in ipgw-legacy")))
			}
			if i+1 >= len(args) {
				return r.render.failure("login", invalidArgument(fmt.Errorf("password flag requires a value")))
			}
			i++
			legacyPassword = args[i]
			passwordSet = true
		case strings.HasPrefix(arg, "--password="):
			if !legacy {
				return r.render.failure("login", invalidArgument(fmt.Errorf("password flags are only available in ipgw-legacy")))
			}
			legacyPassword = strings.TrimPrefix(arg, "--password=")
			passwordSet = true
		case legacy && strings.HasPrefix(arg, "-p") && !strings.HasPrefix(arg, "--") && len(arg) > 2:
			legacyPassword = strings.TrimPrefix(arg, "-p")
			passwordSet = true
		case arg == "--switch" || arg == "-s":
			switchExisting = true
		case arg == "--method" || arg == "--auth" || arg == "-m":
			if i+1 >= len(args) {
				return r.render.failure("login", invalidArgument(fmt.Errorf("--method requires password, qr, sms, or key")))
			}
			i++
			switch args[i] {
			case "password":
				method = ipgw.AuthMethodPassword
			case "qr", "terminal-qr":
				method = ipgw.AuthMethodTerminalQR
			case "sms":
				method = ipgw.AuthMethodSMS
			case "key":
				method = ipgw.AuthMethodKey
			default:
				return r.render.failure("login", invalidArgument(fmt.Errorf("unsupported auth method %q", args[i])))
			}
		case strings.HasPrefix(arg, "--method="):
			val := strings.TrimPrefix(arg, "--method=")
			switch val {
			case "password":
				method = ipgw.AuthMethodPassword
			case "qr", "terminal-qr":
				method = ipgw.AuthMethodTerminalQR
			case "sms":
				method = ipgw.AuthMethodSMS
			case "key":
				method = ipgw.AuthMethodKey
			default:
				return r.render.failure("login", invalidArgument(fmt.Errorf("unsupported auth method %q", val)))
			}
		case arg == "--qr-provider":
			if qrProviderSet {
				return r.render.failure("login", invalidArgument(fmt.Errorf("--qr-provider was specified more than once")))
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return r.render.failure("login", invalidArgument(fmt.Errorf("--qr-provider requires neu or wechat")))
			}
			i++
			parsed, err := parseQRProviderValue(args[i])
			if err != nil {
				return r.render.failure("login", invalidArgument(err))
			}
			qrProvider = parsed
			qrProviderSet = true
		case strings.HasPrefix(arg, "--qr-provider="):
			if qrProviderSet {
				return r.render.failure("login", invalidArgument(fmt.Errorf("--qr-provider was specified more than once")))
			}
			parsed, err := parseQRProviderValue(strings.TrimPrefix(arg, "--qr-provider="))
			if err != nil {
				return r.render.failure("login", invalidArgument(err))
			}
			qrProvider = parsed
			qrProviderSet = true
		case arg == "--qr-image":
			if qrImage {
				return r.render.failure("login", invalidArgument(fmt.Errorf("--qr-image was specified more than once")))
			}
			qrImage = true
		default:
			return r.render.failure("login", invalidArgument(fmt.Errorf("unknown login argument %q", arg)))
		}
	}
	if usernameSet && legacyUsername == "" {
		return r.render.failure("login", invalidArgument(fmt.Errorf("username must not be empty")))
	}
	if passwordSet {
		_, _ = fmt.Fprintln(r.render.err, "Warning: --password may be retained in shell history. Migrate this account to keyring, env, file, or prompt credentials.")
	}
	if passwordSet && legacyPassword == "" {
		return r.render.failure("login", invalidArgument(fmt.Errorf("password must not be empty")))
	}
	if method != ipgw.AuthMethodPassword && passwordSet {
		return r.render.failure("login", invalidArgument(fmt.Errorf("legacy password flags cannot be combined with QR login")))
	}
	if (qrProviderSet || qrImage) && method != ipgw.AuthMethodTerminalQR {
		return r.render.failure("login", invalidArgument(fmt.Errorf("--qr-provider and --qr-image require --method qr")))
	}
	if method == ipgw.AuthMethodTerminalQR && (r.render.mode == outputJSON || !r.isTTY) {
		return r.render.failure("login", terminalQRInteractionRequired())
	}
	if method == ipgw.AuthMethodSMS && (r.render.mode == outputJSON || !r.isTTY) {
		return r.render.failure("login", smsInteractionRequired())
	}
	options := app.LoginOptions{
		RequestOptions: app.RequestOptions{Profile: r.profile, BindIP: r.bindIP},
		Switch:         switchExisting, Method: method, QRProvider: qrProvider,
	}
	if usernameSet {
		options.ExpectedUsername = legacyUsername
	}
	if passwordSet {
		password := legacyPassword
		options.Credentials = ipgw.CredentialProviderFunc(func(ctx context.Context, _ ipgw.CredentialRequest) (ipgw.Credential, error) {
			if err := ctx.Err(); err != nil {
				return ipgw.Credential{}, err
			}
			return ipgw.Credential{Password: password}, nil
		})
	}
	if method == ipgw.AuthMethodTerminalQR && r.isTTY && r.render.mode == outputHuman {
		presenter := newQRPresenter(r.render.err, qrImage)
		defer presenter.Cleanup()
		options.Interactions = presenter
	}
	if method == ipgw.AuthMethodSMS && r.isTTY && r.render.mode == outputHuman {
		smsHandler := newSMSPresenter(r.input, r.render.err)
		defer smsHandler.Cleanup()
		options.SMSInteractions = smsHandler
	}
	result, err := r.gateway.Login(ctx, options)
	if err != nil {
		return r.render.failure("login", err)
	}
	wired := toWireLogin(result)
	if r.render.mode == outputHuman {
		r.printStatusWithOutcome("Login", wired.Outcome, wired.Status)
	}
	return r.render.success("login", wired)
}

func terminalQRInteractionRequired() error {
	return &ipgw.Error{
		Code:      ipgw.CodeInteractionRequired,
		Message:   "login requires human verification",
		Retryable: false,
		Details: ipgw.ErrorDetails{Interaction: &ipgw.InteractionDetails{
			Challenge:      ipgw.ChallengeQRApproval,
			OriginMethod:   ipgw.AuthMethodTerminalQR,
			Capability:     []ipgw.CapabilityStatus{ipgw.CapabilityObservedAnonymous, ipgw.CapabilitySyntheticCovered, ipgw.CapabilityLiveUnverified},
			SessionBinding: "cas_session",
			ResumeMode:     "retry_in_tty",
			TTYRequired:    true,
			HelpID:         "AUTH-QR-001",
		}},
	}
}

type scanResult struct {
	Interface wireInterface `json:"interface"`
	Status    *wireStatus   `json:"status,omitempty"`
	Error     *wireError    `json:"error,omitempty"`
}

func (r commandRuntime) runNetworkScan(ctx context.Context) int {
	return r.runNetworkScanScope(ctx, "all")
}

func (r commandRuntime) runNetworkScanScope(ctx context.Context, scope string) int {
	if err := ctx.Err(); err != nil {
		return r.render.failure("network.scan", err)
	}
	interfaces, err := r.gateway.ListInterfaces(ctx)
	if err != nil {
		return r.render.failure("network.scan", err)
	}
	interfaces, err = selectScanInterfaces(ctx, scope, r.bindIP, interfaces)
	if err != nil {
		return r.render.failure("network.scan", err)
	}
	if err := ctx.Err(); err != nil {
		return r.render.failure("network.scan", err)
	}
	results := make([]scanResult, 0, len(interfaces))
	for idx, iface := range interfaces {
		if err := ctx.Err(); err != nil {
			r.clearTTYProgress()
			return r.render.failure("network.scan", err)
		}
		r.ttyProgress("Scanning interface %d/%d (%s)...", idx+1, len(interfaces), iface.Name)
		item := scanResult{Interface: wireInterface{Name: iface.Name, Index: iface.Index, IP: iface.IP.String()}}
		status, statusErr := r.gateway.Status(ctx, app.RequestOptions{Profile: r.profile, BindIP: iface.IP.String()})
		if err := ctx.Err(); err != nil {
			r.clearTTYProgress()
			return r.render.failure("network.scan", err)
		}
		if errors.Is(statusErr, context.Canceled) {
			r.clearTTYProgress()
			return r.render.failure("network.scan", statusErr)
		}
		if statusErr != nil {
			code, retryable, details := wireErrorOf(statusErr)
			item.Error = &wireError{Code: code, Message: wireErrorMessage(statusErr, code), Retryable: retryable, Details: details}
		} else {
			wired := toWireStatus(status)
			item.Status = &wired
		}
		results = append(results, item)
	}
	r.clearTTYProgress()
	if err := ctx.Err(); err != nil {
		return r.render.failure("network.scan", err)
	}
	if r.render.mode == outputHuman {
		if len(results) == 0 {
			_, _ = fmt.Fprintln(r.render.out, "No usable IPv4 interfaces found.")
		} else {
			p := r.palette()
			rows := make([][]string, 0, len(results))
			for _, item := range results {
				var state string
				if item.Error != nil {
					state = p.red("error=" + item.Error.Code)
				} else {
					raw := item.Status.Network + "/" + item.Status.Session
					if item.Status.Session == string(ipgw.SessionOnline) {
						state = p.green(raw)
					} else {
						state = p.dim(raw)
					}
				}
				rows = append(rows, []string{
					fmt.Sprintf("%d", item.Interface.Index),
					item.Interface.IP,
					state,
					item.Interface.Name,
				})
			}
			renderTable(r.render.out, p, []string{"INDEX", "IP", "STATUS", "INTERFACE"}, rows, []bool{true, false, false, false})
		}
	}
	return r.render.success("network.scan", map[string]any{"results": results})
}

func (r commandRuntime) runLogout(ctx context.Context, args []string) int {
	all := false
	yes := false
	for _, arg := range args {
		switch arg {
		case "-a", "--all":
			if all {
				return r.render.failure("logout", invalidArgument(fmt.Errorf("--all was specified more than once")))
			}
			all = true
		case "-y", "--yes":
			if yes {
				return r.render.failure("logout", invalidArgument(fmt.Errorf("--yes was specified more than once")))
			}
			yes = true
		default:
			return r.render.failure("logout", invalidArgument(fmt.Errorf("unknown logout argument")))
		}
	}
	if yes && !all {
		return r.render.failure("logout", invalidArgument(fmt.Errorf("--yes requires --all")))
	}
	if !all {
		result, err := r.gateway.Logout(ctx, app.RequestOptions{Profile: r.profile, BindIP: r.bindIP})
		if err != nil {
			return r.render.failure("logout", err)
		}
		wired := toWireLogout(result)
		if r.render.mode == outputHuman {
			r.printStatusWithOutcome("Logout", wired.Outcome, wired.Status)
		}
		return r.render.success("logout", wired)
	}
	return r.runLogoutAll(ctx, yes)
}

func (r commandRuntime) runLogoutAll(ctx context.Context, yes bool) int {
	const command = "logout.all"
	if r.bindIP != "" {
		return r.render.failure(command, invalidArgument(fmt.Errorf("logout --all cannot be combined with --bind-ip")))
	}
	if !yes {
		if !r.isTTY || r.render.mode == outputJSON {
			return r.render.failure(command, invalidArgument(fmt.Errorf("logout --all requires --yes in non-interactive or JSON mode")))
		}
		ifaces, err := r.gateway.ListInterfaces(ctx)
		if err != nil {
			return r.render.failure(command, err)
		}
		seen := make(map[string]struct{}, len(ifaces))
		count := 0
		for _, iface := range ifaces {
			if !iface.IP.IsValid() || !iface.IP.Is4() {
				continue
			}
			key := iface.IP.String()
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			count++
		}
		if count == 0 {
			return r.render.failure(command, &ipgw.Error{Code: ipgw.CodeNetwork, Message: "no usable IPv4 interfaces found", Retryable: false})
		}
		confirmed, err := r.confirmInteractive(ctx, fmt.Sprintf("Log out all %d local IPv4 interface(s)? [y/N]: ", count))
		if err != nil {
			return r.render.failure(command, err)
		}
		if !confirmed {
			return r.render.failure(command, context.Canceled)
		}
	}

	result, err := r.gateway.LogoutAll(ctx)
	if len(result.Items) == 0 && err != nil {
		return r.render.failure(command, err)
	}
	wired := toWireLogoutAll(result)
	if r.render.mode == outputHuman {
		p := r.palette()
		rows := make([][]string, 0, len(wired.Items))
		for _, item := range wired.Items {
			var outcome string
			if item.Error != nil {
				outcome = p.red("error=" + item.Error.Code)
			} else if item.Outcome == string(ipgw.LogoutLoggedOut) {
				outcome = p.green(item.Outcome)
			} else {
				outcome = p.dim(item.Outcome)
			}
			rows = append(rows, []string{
				fmt.Sprintf("%d", item.Interface.Index),
				item.Interface.IP,
				outcome,
				item.Interface.Name,
			})
		}
		renderTable(r.render.out, p, []string{"INDEX", "IP", "OUTCOME", "INTERFACE"}, rows, []bool{true, false, false, false})
	}
	if err != nil {
		return r.render.failureWithDetails(command, err, wireErrorDetails{LogoutAll: &wired})
	}
	return r.render.success(command, wired)
}

func (r commandRuntime) confirmInteractive(ctx context.Context, prompt string) (bool, error) {
	if r.input == nil {
		return false, fmt.Errorf("interactive input is unavailable")
	}
	line, err := readCancelableLine(ctx, bufio.NewReader(r.input), r.render.err, prompt)
	if err != nil {
		return false, err
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true, nil
	default:
		return false, nil
	}
}

func toWireLogoutAll(result app.LogoutAllResult) wireLogoutAllResult {
	items := make([]wireLogoutAllItem, 0, len(result.Items))
	for _, item := range result.Items {
		wireItem := wireLogoutAllItem{
			Interface: wireInterface{
				Name:  item.Interface.Name,
				Index: item.Interface.Index,
				IP:    item.Interface.IP.String(),
			},
			Outcome: string(item.Outcome),
		}
		if item.Status != nil {
			st := toWireStatus(*item.Status)
			wireItem.Status = &st
		}
		if item.Error != nil {
			wireItem.Outcome = "failed"
			code, retryable, details := wireErrorOf(item.Error)
			wireItem.Error = &wireError{
				Code:      code,
				Message:   wireErrorMessage(item.Error, code),
				Retryable: retryable,
				Details:   details,
			}
		}
		items = append(items, wireItem)
	}
	return wireLogoutAllResult{
		Items:     items,
		Succeeded: result.Succeeded,
		Failed:    result.Failed,
	}
}

func (r commandRuntime) runNetworkList(ctx context.Context) int {
	interfaces, err := r.gateway.ListInterfaces(ctx)
	if err != nil {
		return r.render.failure("network.list", err)
	}
	wired := toWireInterfaces(interfaces)
	if r.render.mode == outputHuman {
		if len(wired) == 0 {
			_, _ = fmt.Fprintln(r.render.out, "No usable IPv4 interfaces found.")
		} else {
			rows := make([][]string, 0, len(wired))
			for _, iface := range wired {
				rows = append(rows, []string{fmt.Sprintf("%d", iface.Index), iface.IP, iface.Name})
			}
			renderTable(r.render.out, r.palette(), []string{"INDEX", "IP", "INTERFACE"}, rows, []bool{true, false, false})
		}
	}
	return r.render.success("network.list", map[string]any{"interfaces": wired})
}

func (r commandRuntime) runMigrate(args []string) int {
	const command = "profile.migrate"
	request, err := parseMigrationArguments(args)
	if err != nil {
		return r.render.failure(command, invalidArgument(err))
	}
	applyOptions := config.MigrationApplyOptions{
		ToolVersion: r.version, ProviderOptions: r.providerOptions,
	}
	// Recovery is the first migration-state operation. In particular, a stale
	// marker must never bypass rollback or committed-transaction cleanup.
	if err := config.RecoverPendingMigration(r.paths, applyOptions); err != nil {
		return r.render.failure(command, configFailure(err))
	}
	cfg, _, err := r.store.Load()
	if err != nil {
		return r.render.failure(command, configFailure(err))
	}
	plan, err := config.BuildMigrationPlan(r.paths, cfg)
	if err != nil {
		return r.render.failure(command, configFailure(err))
	}
	defer plan.Close()
	failPlan := func(err error) int {
		return r.render.failureWithDetails(command, configFailure(err), wireErrorDetails{Migration: migrationReport(plan)})
	}
	_, alreadyApplied, err := config.MigrationAlreadyApplied(r.paths.MigrationMarker)
	if err != nil {
		return failPlan(err)
	}
	if alreadyApplied {
		// A marker is only a hint. ApplyMigrationWithOptions takes its verified
		// fast path and checks the current config digest and source stamps.
		result, err := config.ApplyMigrationWithOptions(r.paths, r.store, cfg, plan, applyOptions)
		if err != nil {
			return failPlan(err)
		}
		if r.render.mode == outputHuman {
			_, _ = fmt.Fprintln(r.render.out, "Migration was already applied and verified; no changes were made.")
		}
		return r.render.success(command, map[string]any{"applied": false, "already_applied": true, "result": result})
	}
	if r.render.mode == outputHuman {
		r.printMigrationPlan(plan)
	}
	if len(plan.Sources) == 0 {
		if len(request.credentials) != 0 {
			return r.render.failure(command, invalidArgument(fmt.Errorf("credential mappings do not match a migration profile")))
		}
		return r.render.success(command, map[string]any{"applied": false, "plan": plan})
	}
	interactive := r.isTTY && r.render.mode == outputHuman
	var reader *bufio.Reader
	if interactive {
		if r.input == nil {
			return r.render.failure(command, configFailure(fmt.Errorf("migration input is unavailable")))
		}
		reader = bufio.NewReader(r.input)
	}
	if len(plan.Conflicts) > 0 {
		if !interactive {
			return failPlan(fmt.Errorf("migration has unresolved conflicts; rerun in a TTY to choose replace or skip"))
		}
		if err := r.resolveMigrationConflicts(&plan, reader); err != nil {
			return failPlan(err)
		}
	}
	if !interactive {
		if !request.yes {
			return failPlan(fmt.Errorf("non-interactive migration requires --yes and explicit credential mappings"))
		}
		if err := validateMigrationCredentialDecisions(plan, request.credentials, true, true); err != nil {
			return failPlan(err)
		}
		if err := resolveMigrationCredentialDecisions(&plan, request.credentials); err != nil {
			return failPlan(err)
		}
	} else {
		if err := validateMigrationCredentialDecisions(plan, request.credentials, false, false); err != nil {
			return failPlan(err)
		}
		if err := resolveMigrationCredentialDecisions(&plan, request.credentials); err != nil {
			return failPlan(err)
		}
		if err := r.resolveInteractiveMigrationCredentials(&plan, reader); err != nil {
			return failPlan(err)
		}
		if r.render.mode == outputHuman {
			_, _ = fmt.Fprintln(r.render.out, "Final credential decisions:")
			r.printMigrationProfiles(plan)
		}
		if !request.yes {
			confirmed, err := r.confirmMigration(reader)
			if err != nil {
				return failPlan(err)
			}
			if !confirmed {
				return r.render.success(command, map[string]any{"applied": false, "plan": plan})
			}
		}
	}
	result, err := config.ApplyMigrationWithOptions(r.paths, r.store, cfg, plan, applyOptions)
	if err != nil {
		return failPlan(err)
	}
	if r.render.mode == outputHuman {
		_, _ = fmt.Fprintf(r.render.out, "Migrated %d profile(s); private source backups were preserved.\n", len(result.AppliedProfiles))
	}
	return r.render.success(command, map[string]any{"applied": true, "already_applied": false, "result": result})
}

func migrationReport(plan config.MigrationPlan) *wireMigrationReport {
	report := &wireMigrationReport{
		SourceCount: len(plan.Sources),
		Profiles:    make([]wireMigrationProfile, 0, len(plan.Profiles)),
		Conflicts:   make([]wireMigrationConflict, 0, len(plan.Conflicts)),
		Warnings:    append([]string(nil), plan.Warnings...),
	}
	for _, profile := range plan.Profiles {
		report.Profiles = append(report.Profiles, wireMigrationProfile{
			Name: profile.Name, Source: string(profile.Source),
			CredentialStatus:   string(profile.CredentialStatus),
			UsernameConfigured: profile.Username != "", Default: profile.Default,
		})
	}
	for _, conflict := range plan.Conflicts {
		report.Conflicts = append(report.Conflicts, wireMigrationConflict{
			Profile: conflict.Profile, Reason: conflict.Reason,
		})
	}
	return report
}

type migrationArguments struct {
	yes         bool
	credentials map[string]config.CredentialRef
}

func parseMigrationArguments(args []string) (migrationArguments, error) {
	result := migrationArguments{credentials: make(map[string]config.CredentialRef)}
	for index := 0; index < len(args); index++ {
		name, value, inline := splitLongFlag(args[index])
		switch name {
		case "--yes", "-y":
			if inline || result.yes {
				return migrationArguments{}, fmt.Errorf("--yes must be specified at most once without a value")
			}
			result.yes = true
		case "--credential":
			if !inline {
				if index+1 >= len(args) || strings.HasPrefix(args[index+1], "--") {
					return migrationArguments{}, fmt.Errorf("--credential requires PROFILE=PROVIDER")
				}
				index++
				value = args[index]
			}
			profile, reference, err := parseMigrationCredential(value)
			if err != nil {
				return migrationArguments{}, err
			}
			if _, duplicate := result.credentials[profile]; duplicate {
				return migrationArguments{}, fmt.Errorf("a migration profile may have only one --credential mapping")
			}
			result.credentials[profile] = reference
		default:
			return migrationArguments{}, fmt.Errorf("unknown profile migrate argument")
		}
	}
	return result, nil
}

func parseMigrationCredential(value string) (string, config.CredentialRef, error) {
	separator := strings.IndexByte(value, '=')
	if separator <= 0 || separator == len(value)-1 {
		return "", config.CredentialRef{}, fmt.Errorf("--credential must use PROFILE=keyring|env:VAR|file:ABS|prompt")
	}
	profile := value[:separator]
	if strings.TrimSpace(profile) != profile {
		return "", config.CredentialRef{}, fmt.Errorf("--credential contains an invalid profile name")
	}
	decision := value[separator+1:]
	var reference config.CredentialRef
	switch {
	case decision == "keyring":
		reference.Provider = config.ProviderKeyring
	case decision == "prompt":
		reference.Provider = config.ProviderPrompt
	case strings.HasPrefix(decision, "env:"):
		reference = config.CredentialRef{Provider: config.ProviderEnv, Reference: strings.TrimPrefix(decision, "env:")}
	case strings.HasPrefix(decision, "file:"):
		reference = config.CredentialRef{Provider: config.ProviderFile, Reference: strings.TrimPrefix(decision, "file:")}
	default:
		return "", config.CredentialRef{}, fmt.Errorf("--credential uses an unsupported provider")
	}
	if reference.Provider != config.ProviderKeyring {
		if err := reference.Validate(); err != nil {
			return "", config.CredentialRef{}, fmt.Errorf("--credential contains an invalid provider reference")
		}
	}
	if reference.Provider == config.ProviderFile {
		if !filepath.IsAbs(reference.Reference) {
			return "", config.CredentialRef{}, fmt.Errorf("--credential file reference must be an absolute path")
		}
		reference.Reference = filepath.Clean(reference.Reference)
	}
	return profile, reference, nil
}

func validateMigrationCredentialDecisions(plan config.MigrationPlan, decisions map[string]config.CredentialRef, requireComplete, automated bool) error {
	profiles := make(map[string]config.MigratedProfile, len(plan.Profiles))
	for _, profile := range plan.Profiles {
		profiles[profile.Name] = profile
	}
	for name, reference := range decisions {
		profile, exists := profiles[name]
		if !exists {
			return fmt.Errorf("a credential mapping does not match a migration profile")
		}
		if profile.CredentialStatus != config.MigrationCredentialPendingImportable && profile.CredentialStatus != config.MigrationCredentialPendingManual {
			return fmt.Errorf("a credential mapping targets an already resolved profile")
		}
		if automated && reference.Provider != config.ProviderEnv && reference.Provider != config.ProviderFile {
			return fmt.Errorf("non-interactive migration permits only env or file credential mappings")
		}
		if reference.Provider == config.ProviderKeyring && profile.CredentialStatus != config.MigrationCredentialPendingImportable {
			return fmt.Errorf("a manual legacy credential cannot be imported into keyring")
		}
	}
	if requireComplete {
		for _, profile := range plan.Profiles {
			if profile.CredentialStatus != config.MigrationCredentialPendingImportable && profile.CredentialStatus != config.MigrationCredentialPendingManual {
				continue
			}
			if _, exists := decisions[profile.Name]; !exists {
				return fmt.Errorf("every pending migration profile requires one explicit --credential mapping")
			}
		}
	}
	return nil
}

func resolveMigrationCredentialDecisions(plan *config.MigrationPlan, decisions map[string]config.CredentialRef) error {
	for _, profile := range plan.Profiles {
		reference, exists := decisions[profile.Name]
		if !exists {
			continue
		}
		if err := config.ResolveMigrationCredential(plan, profile.Name, reference); err != nil {
			return err
		}
	}
	return nil
}

func (r commandRuntime) resolveInteractiveMigrationCredentials(plan *config.MigrationPlan, reader *bufio.Reader) error {
	for index := range plan.Profiles {
		profile := plan.Profiles[index]
		if profile.CredentialStatus != config.MigrationCredentialPendingImportable && profile.CredentialStatus != config.MigrationCredentialPendingManual {
			continue
		}
		reference, err := r.promptMigrationCredential(reader, profile)
		if err != nil {
			return err
		}
		if err := config.ResolveMigrationCredential(plan, profile.Name, reference); err != nil {
			return err
		}
	}
	return nil
}

func (r commandRuntime) promptMigrationCredential(reader *bufio.Reader, profile config.MigratedProfile) (config.CredentialRef, error) {
	if reader == nil {
		return config.CredentialRef{}, fmt.Errorf("credential decision input is unavailable")
	}
	for {
		if profile.CredentialStatus == config.MigrationCredentialPendingImportable {
			_, _ = fmt.Fprintf(r.render.err, "Credential provider for %s [K]eyring/[e]nv/[f]ile/[p]rompt/[a]bort (default keyring): ", profile.Name)
		} else {
			_, _ = fmt.Fprintf(r.render.err, "Credential provider for %s [E]nv/[f]ile/[p]rompt/[a]bort (default prompt): ", profile.Name)
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			return config.CredentialRef{}, err
		}
		choice := strings.ToLower(strings.TrimSpace(line))
		if choice == "" {
			if profile.CredentialStatus == config.MigrationCredentialPendingImportable {
				choice = "k"
			} else {
				choice = "p"
			}
		}
		switch choice {
		case "k", "keyring":
			if profile.CredentialStatus == config.MigrationCredentialPendingImportable {
				return config.CredentialRef{Provider: config.ProviderKeyring}, nil
			}
			_, _ = fmt.Fprintln(r.render.err, "This source has no safely importable credential; choose env, file, or prompt.")
		case "e", "env":
			return r.promptMigrationReference(reader, config.ProviderEnv, "Environment variable name")
		case "f", "file":
			return r.promptMigrationReference(reader, config.ProviderFile, "Absolute credential file path")
		case "p", "prompt":
			return config.CredentialRef{Provider: config.ProviderPrompt}, nil
		case "a", "abort":
			return config.CredentialRef{}, fmt.Errorf("migration aborted before credentials were changed")
		default:
			_, _ = fmt.Fprintln(r.render.err, "Choose one of the listed providers.")
		}
	}
}

func (r commandRuntime) promptMigrationReference(reader *bufio.Reader, provider config.CredentialProvider, label string) (config.CredentialRef, error) {
	_, _ = fmt.Fprintf(r.render.err, "%s: ", label)
	line, err := reader.ReadString('\n')
	if err != nil {
		return config.CredentialRef{}, err
	}
	reference := config.CredentialRef{Provider: provider, Reference: strings.TrimSpace(line)}
	if provider == config.ProviderFile {
		if !filepath.IsAbs(reference.Reference) {
			return config.CredentialRef{}, fmt.Errorf("credential file path must be absolute")
		}
		reference.Reference = filepath.Clean(reference.Reference)
	}
	if err := reference.Validate(); err != nil {
		return config.CredentialRef{}, err
	}
	return reference, nil
}

func (r commandRuntime) resolveMigrationConflicts(plan *config.MigrationPlan, reader *bufio.Reader) error {
	if reader == nil {
		return fmt.Errorf("conflict input is unavailable")
	}
	reasons := make(map[string][]string)
	var names []string
	for _, conflict := range plan.Conflicts {
		if _, exists := reasons[conflict.Profile]; !exists {
			names = append(names, conflict.Profile)
		}
		reasons[conflict.Profile] = append(reasons[conflict.Profile], conflict.Reason)
	}
	for _, name := range names {
		_, _ = fmt.Fprintf(r.render.err, "Migration conflict for %s (%s): [r]eplace/[s]kip/[a]bort: ", name, strings.Join(reasons[name], "; "))
		line, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "r", "replace":
			config.ResolveMigrationConflict(plan, name, true)
		case "s", "skip":
			config.ResolveMigrationConflict(plan, name, false)
		default:
			return fmt.Errorf("migration aborted with unresolved conflict %q", name)
		}
	}
	return nil
}

func (r commandRuntime) runVersion() int {
	if r.render.mode == outputHuman {
		_, _ = fmt.Fprintf(r.render.out, "IPGW-Meta %s\n", r.version)
	}
	return r.render.success("version", map[string]string{"version": r.version})
}

func (r commandRuntime) printStatus(status wireStatus) {
	r.printStatusWithOutcome("", "", status)
}

func (r commandRuntime) printStatusWithOutcome(label, outcome string, status wireStatus) {
	p := r.palette()
	rows := make([]kvRow, 0, 5)
	if label != "" {
		styledOutcome := outcome
		switch outcome {
		case string(ipgw.LoginLoggedIn), string(ipgw.LoginAlreadyOnline):
			styledOutcome = p.green(outcome)
		case string(ipgw.LogoutLoggedOut), string(ipgw.LogoutAlreadyOffline):
			styledOutcome = p.dim(outcome)
		}
		rows = append(rows, kvRow{Label: label, Value: styledOutcome})
	}
	sessionVal := status.Session
	if status.Session == string(ipgw.SessionOnline) {
		sessionVal = p.green(status.Session)
	} else {
		sessionVal = p.dim(status.Session)
	}
	rows = append(rows,
		kvRow{Label: "Network", Value: status.Network},
		kvRow{Label: "Session", Value: sessionVal},
	)
	if status.Username != nil {
		rows = append(rows, kvRow{Label: "Username", Value: *status.Username})
	}
	if status.OnlineIP != nil {
		rows = append(rows, kvRow{Label: "Online IP", Value: *status.OnlineIP})
	}
	renderKV(r.render.out, p, rows)
}

func (r commandRuntime) printMigrationPlan(plan config.MigrationPlan) {
	_, _ = fmt.Fprintf(r.render.out, "Migration preview: %d source(s), %d profile(s), %d conflict(s)\n", len(plan.Sources), len(plan.Profiles), len(plan.Conflicts))
	r.printMigrationProfiles(plan)
	for _, warning := range plan.Warnings {
		_, _ = fmt.Fprintf(r.render.out, "  warning: %s\n", warning)
	}
}

func (r commandRuntime) printMigrationProfiles(plan config.MigrationPlan) {
	for _, profile := range plan.Profiles {
		provider := string(profile.Credential.Provider)
		if provider == "" {
			provider = string(profile.CredentialStatus)
		}
		_, _ = fmt.Fprintf(r.render.out, "  %s -> %s (%s)\n", profile.Source, profile.Name, provider)
	}
}

func (r commandRuntime) confirmMigration(reader *bufio.Reader) (bool, error) {
	if reader == nil {
		return false, fmt.Errorf("confirmation input is unavailable")
	}
	_, _ = fmt.Fprint(r.render.err, "Apply this migration and create backups? [y/N]: ")
	line, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	return strings.EqualFold(strings.TrimSpace(line), "y") || strings.EqualFold(strings.TrimSpace(line), "yes"), nil
}

func (r commandRuntime) printMetaHelp() {
	_, _ = fmt.Fprintln(r.render.out, "Usage: ipgw-meta [--output human|json] [--profile NAME] [--bind-ip IP] [--version] <status|login|logout|network|profile>")
	_, _ = fmt.Fprintln(r.render.out, "  login [--method password|qr] [--switch]")
	_, _ = fmt.Fprintln(r.render.out, "  network <list|scan>")
	_, _ = fmt.Fprintln(r.render.out, "  profile <list|show|add|update|remove|migrate>")
}

func (r commandRuntime) printLegacyHelp() {
	_, _ = fmt.Fprintln(r.render.out, "Usage: ipgw-legacy [--version] <login|logout|test|info|kick|config>; no arguments performs legacy login")
}
