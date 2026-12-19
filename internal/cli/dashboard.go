package cli

import (
	"bufio"
	"context"
	"fmt"
	"strconv"
	"strings"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/dashboard"
)

func (r commandRuntime) runSession(ctx context.Context, args []string) int {
	if len(args) == 0 {
		return r.render.failure("session", invalidArgument(fmt.Errorf("usage: ipgw-meta session <list|kick>")))
	}
	switch args[0] {
	case "list":
		return r.runSessionList(ctx, args[1:])
	case "kick":
		return r.runSessionKick(ctx, args[1:])
	default:
		return r.render.failure("session", invalidArgument(fmt.Errorf("usage: ipgw-meta session <list|kick>")))
	}
}

func (r commandRuntime) runSessionList(ctx context.Context, args []string) int {
	const command = "session.list"
	auth, err := parseDashboardMethodArgs(args)
	if err != nil {
		return r.render.failure(command, invalidArgument(err))
	}
	if auth.method == ipgw.AuthMethodTerminalQR && (r.render.mode == outputJSON || !r.isTTY) {
		return r.render.failure(command, terminalQRInteractionRequired())
	}
	if auth.method == ipgw.AuthMethodSMS && (r.render.mode == outputJSON || !r.isTTY) {
		return r.render.failure(command, smsInteractionRequired())
	}
	session, err := r.openDashboard(ctx, auth, "", nil)
	if err != nil {
		return r.render.failure(command, err)
	}
	defer func() { _ = session.Close() }()

	sessions, err := session.ListSessions(ctx)
	if err != nil {
		return r.render.failure(command, err)
	}
	wired := toWireOnlineSessions(sessions)
	if r.render.mode == outputHuman {
		r.printOnlineSessions(wired)
	}
	return r.render.success(command, map[string]any{"sessions": wired})
}

func (r commandRuntime) runSessionKick(ctx context.Context, args []string) int {
	const command = "session.kick"
	parsed, err := parseMetaKickArgs(args)
	if err != nil {
		return r.render.failure(command, invalidArgument(err))
	}
	return r.executeKick(ctx, command, parsed.auth, "", nil, parsed.all, parsed.yes, parsed.ids)
}

func (r commandRuntime) runAccount(ctx context.Context, args []string) int {
	subcommand := "summary"
	subArgs := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "summary", "usage", "bills", "recharges":
			subcommand = args[0]
			subArgs = args[1:]
		default:
			return r.render.failure("account", invalidArgument(fmt.Errorf("usage: ipgw-meta account [summary|usage|bills|recharges]")))
		}
	}
	if subcommand == "summary" {
		const command = "account.summary"
		auth, err := parseDashboardMethodArgs(subArgs)
		if err != nil {
			return r.render.failure(command, invalidArgument(err))
		}
		if auth.method == ipgw.AuthMethodTerminalQR && (r.render.mode == outputJSON || !r.isTTY) {
			return r.render.failure(command, terminalQRInteractionRequired())
		}
		if auth.method == ipgw.AuthMethodSMS && (r.render.mode == outputJSON || !r.isTTY) {
			return r.render.failure(command, smsInteractionRequired())
		}
		session, err := r.openDashboard(ctx, auth, "", nil)
		if err != nil {
			return r.render.failure(command, err)
		}
		defer func() { _ = session.Close() }()

		r.ttyProgress("Fetching :8800 account summary...")
		summary, err := session.AccountSummary(ctx)
		r.clearTTYProgress()
		if err != nil {
			return r.render.failure(command, err)
		}
		wired := toWireAccountSummary(summary)
		if r.render.mode == outputHuman {
			r.printAccountSummary(wired)
		}
		return r.render.success(command, wired)
	}

	command := "account." + subcommand
	auth, page, err := parseDashboardPageAndMethodArgs(subArgs)
	if err != nil {
		return r.render.failure(command, invalidArgument(err))
	}
	if auth.method == ipgw.AuthMethodTerminalQR && (r.render.mode == outputJSON || !r.isTTY) {
		return r.render.failure(command, terminalQRInteractionRequired())
	}
	if auth.method == ipgw.AuthMethodSMS && (r.render.mode == outputJSON || !r.isTTY) {
		return r.render.failure(command, smsInteractionRequired())
	}
	session, err := r.openDashboard(ctx, auth, "", nil)
	if err != nil {
		return r.render.failure(command, err)
	}
	defer func() { _ = session.Close() }()

	pageReq := ipgw.PageRequest{Page: page}
	r.ttyProgress("Fetching :8800 %s (page %d)...", subcommand, page)
	defer r.clearTTYProgress()
	switch subcommand {
	case "usage":
		records, err := session.ListUsageHistory(ctx, pageReq)
		if err != nil {
			return r.render.failure(command, err)
		}
		wired := toWireUsageRecords(records)
		if r.render.mode == outputHuman {
			r.printUsageRecords(wired)
		}
		return r.render.success(command, map[string]any{"page": page, "records": wired})
	case "bills":
		records, err := session.ListBills(ctx, pageReq)
		if err != nil {
			return r.render.failure(command, err)
		}
		wired := toWireBillRecords(records)
		if r.render.mode == outputHuman {
			r.printBillRecords(wired)
		}
		return r.render.success(command, map[string]any{"page": page, "records": wired})
	case "recharges":
		records, err := session.ListRecharges(ctx, pageReq)
		if err != nil {
			return r.render.failure(command, err)
		}
		wired := toWireRechargeRecords(records)
		if r.render.mode == outputHuman {
			r.printRechargeRecords(wired)
		}
		return r.render.success(command, map[string]any{"page": page, "records": wired})
	default:
		return r.render.failure("account", invalidArgument(fmt.Errorf("usage: ipgw-meta account [summary|usage|bills|recharges]")))
	}
}

func (r commandRuntime) runLegacyKick(ctx context.Context, args []string) int {
	const command = "kick"
	var (
		username, password       string
		usernameSet, passwordSet bool
		all, yes                 bool
		ids                      []string
	)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-u" || arg == "--username":
			if i+1 >= len(args) {
				return r.render.failure(command, invalidArgument(fmt.Errorf("username flag requires a value")))
			}
			i++
			username = args[i]
			usernameSet = true
		case strings.HasPrefix(arg, "--username="):
			username = strings.TrimPrefix(arg, "--username=")
			usernameSet = true
		case strings.HasPrefix(arg, "-u") && !strings.HasPrefix(arg, "--") && len(arg) > 2:
			username = strings.TrimPrefix(arg, "-u")
			usernameSet = true
		case arg == "-p" || arg == "--password":
			if i+1 >= len(args) {
				return r.render.failure(command, invalidArgument(fmt.Errorf("password flag requires a value")))
			}
			i++
			password = args[i]
			passwordSet = true
		case strings.HasPrefix(arg, "--password="):
			password = strings.TrimPrefix(arg, "--password=")
			passwordSet = true
		case strings.HasPrefix(arg, "-p") && !strings.HasPrefix(arg, "--") && len(arg) > 2:
			password = strings.TrimPrefix(arg, "-p")
			passwordSet = true
		case arg == "-a" || arg == "--all":
			if all {
				return r.render.failure(command, invalidArgument(fmt.Errorf("--all was specified more than once")))
			}
			all = true
		case arg == "-y" || arg == "--yes":
			if yes {
				return r.render.failure(command, invalidArgument(fmt.Errorf("--yes was specified more than once")))
			}
			yes = true
		case strings.HasPrefix(arg, "-"):
			return r.render.failure(command, invalidArgument(fmt.Errorf("unknown kick flag")))
		default:
			ids = append(ids, arg)
		}
	}
	if usernameSet && strings.TrimSpace(username) == "" {
		return r.render.failure(command, invalidArgument(fmt.Errorf("username must not be empty")))
	}
	if passwordSet {
		_, _ = fmt.Fprintln(r.render.err, "Warning: --password may be retained in shell history. Migrate this account to keyring, env, file, or prompt credentials.")
		if password == "" {
			return r.render.failure(command, invalidArgument(fmt.Errorf("password must not be empty")))
		}
	}
	if err := validateKickTargetSelection(all, ids); err != nil {
		return r.render.failure(command, invalidArgument(err))
	}
	var creds ipgw.CredentialProvider
	if passwordSet {
		creds = staticPasswordProvider(password)
	}
	return r.executeKick(ctx, command, dashboardAuthArgs{method: ipgw.AuthMethodPassword}, username, creds, all, yes, ids)
}

func (r commandRuntime) runLegacyInfo(ctx context.Context, args []string) int {
	if len(args) == 0 {
		return r.runStatus(ctx, false)
	}
	const command = "info"
	var (
		username, password       string
		usernameSet, passwordSet bool
		showAll                  bool
		showPackage              bool
		showDevice               bool
		showLog                  bool
		showBill                 bool
		showRecharge             bool
		logPage                  = 1
		billPage                 = 1
		rechargePage             = 1
	)
	consumeOptionalPage := func(index *int, inlineVal string, hasInline bool) (int, error) {
		if hasInline {
			return parsePositivePage(inlineVal)
		}
		if *index+1 < len(args) && !strings.HasPrefix(args[*index+1], "-") {
			p, err := parsePositivePage(args[*index+1])
			if err != nil {
				return 0, err
			}
			*index++
			return p, nil
		}
		return 1, nil
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-u" || arg == "--username":
			if i+1 >= len(args) {
				return r.render.failure(command, invalidArgument(fmt.Errorf("username flag requires a value")))
			}
			i++
			username = args[i]
			usernameSet = true
		case strings.HasPrefix(arg, "--username="):
			username = strings.TrimPrefix(arg, "--username=")
			usernameSet = true
		case strings.HasPrefix(arg, "-u") && !strings.HasPrefix(arg, "--") && len(arg) > 2:
			username = strings.TrimPrefix(arg, "-u")
			usernameSet = true
		case arg == "-p" || arg == "--password":
			if i+1 >= len(args) {
				return r.render.failure(command, invalidArgument(fmt.Errorf("password flag requires a value")))
			}
			i++
			password = args[i]
			passwordSet = true
		case strings.HasPrefix(arg, "--password="):
			password = strings.TrimPrefix(arg, "--password=")
			passwordSet = true
		case strings.HasPrefix(arg, "-p") && !strings.HasPrefix(arg, "--") && len(arg) > 2:
			password = strings.TrimPrefix(arg, "-p")
			passwordSet = true
		case arg == "-a" || arg == "--all":
			showAll = true
		case arg == "-i" || arg == "--package":
			showPackage = true
		case arg == "-d" || arg == "--device":
			showDevice = true
		case arg == "-l" || arg == "--log" || strings.HasPrefix(arg, "--log="):
			p, err := consumeOptionalPage(&i, strings.TrimPrefix(arg, "--log="), strings.HasPrefix(arg, "--log="))
			if err != nil {
				return r.render.failure(command, invalidArgument(err))
			}
			showLog = true
			logPage = p
		case arg == "-b" || arg == "--bill" || strings.HasPrefix(arg, "--bill="):
			p, err := consumeOptionalPage(&i, strings.TrimPrefix(arg, "--bill="), strings.HasPrefix(arg, "--bill="))
			if err != nil {
				return r.render.failure(command, invalidArgument(err))
			}
			showBill = true
			billPage = p
		case arg == "-r" || arg == "--recharge" || strings.HasPrefix(arg, "--recharge="):
			p, err := consumeOptionalPage(&i, strings.TrimPrefix(arg, "--recharge="), strings.HasPrefix(arg, "--recharge="))
			if err != nil {
				return r.render.failure(command, invalidArgument(err))
			}
			showRecharge = true
			rechargePage = p
		case strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && len(arg) > 2:
			for _, flagChar := range arg[1:] {
				switch flagChar {
				case 'a':
					showAll = true
				case 'i':
					showPackage = true
				case 'd':
					showDevice = true
				case 'l':
					showLog = true
				case 'b':
					showBill = true
				case 'r':
					showRecharge = true
				default:
					return r.render.failure(command, invalidArgument(fmt.Errorf("unknown legacy info flag")))
				}
			}
		default:
			return r.render.failure(command, invalidArgument(fmt.Errorf("unknown legacy info flag")))
		}
	}
	if usernameSet && strings.TrimSpace(username) == "" {
		return r.render.failure(command, invalidArgument(fmt.Errorf("username must not be empty")))
	}
	if passwordSet {
		_, _ = fmt.Fprintln(r.render.err, "Warning: --password may be retained in shell history. Migrate this account to keyring, env, file, or prompt credentials.")
		if password == "" {
			return r.render.failure(command, invalidArgument(fmt.Errorf("password must not be empty")))
		}
	}
	if showAll {
		showPackage = true
		showDevice = true
		showLog = true
		showBill = true
		showRecharge = true
	}
	if !showPackage && !showDevice && !showLog && !showBill && !showRecharge {
		showPackage = true
	}

	var creds ipgw.CredentialProvider
	if passwordSet {
		creds = staticPasswordProvider(password)
	}
	session, err := r.openDashboard(ctx, dashboardAuthArgs{method: ipgw.AuthMethodPassword}, username, creds)
	if err != nil {
		return r.render.failure(command, err)
	}
	defer func() { _ = session.Close() }()

	summary, err := session.AccountSummary(ctx)
	if err != nil {
		return r.render.failure(command, err)
	}
	wiredSummary := toWireAccountSummary(summary)

	var wiredSessions []wireOnlineSession
	if showDevice {
		sessions, err := session.ListSessions(ctx)
		if err != nil {
			return r.render.failure(command, err)
		}
		wiredSessions = toWireOnlineSessions(sessions)
	}
	var wiredUsage []wireUsageRecord
	if showLog {
		records, err := session.ListUsageHistory(ctx, ipgw.PageRequest{Page: logPage})
		if err != nil {
			return r.render.failure(command, err)
		}
		wiredUsage = toWireUsageRecords(records)
	}
	var wiredBills []wireBillRecord
	if showBill {
		records, err := session.ListBills(ctx, ipgw.PageRequest{Page: billPage})
		if err != nil {
			return r.render.failure(command, err)
		}
		wiredBills = toWireBillRecords(records)
	}
	var wiredRecharges []wireRechargeRecord
	if showRecharge {
		records, err := session.ListRecharges(ctx, ipgw.PageRequest{Page: rechargePage})
		if err != nil {
			return r.render.failure(command, err)
		}
		wiredRecharges = toWireRechargeRecords(records)
	}

	if r.render.mode == outputHuman {
		p := r.palette()
		multiSection := (boolToInt(showPackage) + boolToInt(showDevice) + boolToInt(showLog) + boolToInt(showBill) + boolToInt(showRecharge)) > 1
		if showPackage {
			if multiSection {
				_, _ = fmt.Fprintln(r.render.out, p.bold("ACCOUNT"))
			}
			r.printAccountSummary(wiredSummary)
		} else {
			rows := []kvRow{{Label: "Username", Value: wiredSummary.Identity.Username}}
			if wiredSummary.Identity.Name != "" {
				rows = append(rows, kvRow{Label: "Name", Value: wiredSummary.Identity.Name})
			}
			renderKV(r.render.out, p, rows)
		}
		if showDevice {
			_, _ = fmt.Fprintln(r.render.out)
			if multiSection {
				_, _ = fmt.Fprintln(r.render.out, p.bold("SESSIONS"))
			}
			r.printOnlineSessions(wiredSessions)
		}
		if showLog {
			_, _ = fmt.Fprintln(r.render.out)
			if multiSection {
				_, _ = fmt.Fprintln(r.render.out, p.bold("USAGE"))
			}
			r.printUsageRecords(wiredUsage)
		}
		if showBill {
			_, _ = fmt.Fprintln(r.render.out)
			if multiSection {
				_, _ = fmt.Fprintln(r.render.out, p.bold("BILLS"))
			}
			r.printBillRecords(wiredBills)
		}
		if showRecharge {
			_, _ = fmt.Fprintln(r.render.out)
			if multiSection {
				_, _ = fmt.Fprintln(r.render.out, p.bold("RECHARGES"))
			}
			r.printRechargeRecords(wiredRecharges)
		}
	}

	payload := map[string]any{"account": wiredSummary}
	if showDevice {
		payload["sessions"] = wiredSessions
	}
	if showLog {
		payload["usage"] = wiredUsage
	}
	if showBill {
		payload["bills"] = wiredBills
	}
	if showRecharge {
		payload["recharges"] = wiredRecharges
	}
	return r.render.success(command, payload)
}

func (r commandRuntime) executeKick(
	ctx context.Context,
	command string,
	auth dashboardAuthArgs,
	expectedUsername string,
	credentials ipgw.CredentialProvider,
	all, yes bool,
	ids []string,
) int {
	if auth.method == ipgw.AuthMethodTerminalQR && (r.render.mode == outputJSON || !r.isTTY) {
		return r.render.failure(command, terminalQRInteractionRequired())
	}
	if auth.method == ipgw.AuthMethodSMS && (r.render.mode == outputJSON || !r.isTTY) {
		return r.render.failure(command, smsInteractionRequired())
	}
	interactive := r.isTTY && r.render.mode == outputHuman
	if all && !yes && !interactive {
		return r.render.failure(command, invalidArgument(fmt.Errorf("--all requires --yes in non-interactive or JSON mode")))
	}

	session, err := r.openDashboard(ctx, auth, expectedUsername, credentials)
	if err != nil {
		return r.render.failure(command, err)
	}
	defer func() { _ = session.Close() }()

	var result ipgw.SessionKickResult
	if all {
		if !yes {
			sessions, listErr := session.ListSessions(ctx)
			if listErr != nil {
				return r.render.failure(command, listErr)
			}
			if len(sessions) == 0 {
				if r.render.mode == outputHuman {
					_, _ = fmt.Fprintln(r.render.out, "No online sessions found.")
				}
				return r.render.success(command, wireKickResult{Items: []wireKickItem{}})
			}
			confirmed, confirmErr := r.confirmKickAll(len(sessions))
			if confirmErr != nil {
				return r.render.failure(command, confirmErr)
			}
			if !confirmed {
				return r.render.failure(command, context.Canceled)
			}
		}
		result, err = session.KickAllSessions(ctx)
	} else {
		result, err = session.KickSessions(ctx, ids)
	}

	wired := toWireKickResult(result)
	if r.render.mode == outputHuman {
		r.printKickResult(wired)
	}
	if err != nil {
		return r.render.failureWithDetails(command, err, wireErrorDetails{Kick: &wired})
	}
	return r.render.success(command, wired)
}

func (r commandRuntime) openDashboard(
	ctx context.Context,
	auth dashboardAuthArgs,
	expectedUsername string,
	credentials ipgw.CredentialProvider,
) (app.DashboardSession, error) {
	options := app.DashboardOptions{
		RequestOptions:   app.RequestOptions{Profile: r.profile, BindIP: r.bindIP},
		Method:           auth.method,
		QRProvider:       auth.qrProvider,
		ExpectedUsername: expectedUsername,
		Credentials:      credentials,
	}
	if auth.method == ipgw.AuthMethodTerminalQR && r.isTTY && r.render.mode == outputHuman {
		presenter := newQRPresenter(r.render.err, auth.qrImage)
		defer presenter.Cleanup()
		options.Interactions = presenter
	}
	if auth.method == ipgw.AuthMethodSMS && r.isTTY && r.render.mode == outputHuman {
		smsHandler := newSMSPresenter(r.input, r.render.err)
		defer smsHandler.Cleanup()
		options.SMSInteractions = smsHandler
	}
	return r.gateway.OpenDashboard(ctx, options)
}

func (r commandRuntime) confirmKickAll(count int) (bool, error) {
	if r.input == nil {
		return false, configFailure(fmt.Errorf("confirmation input is unavailable"))
	}
	_, _ = fmt.Fprintf(r.render.err, "Disconnect all %d online session(s)? [y/N]: ", count)
	reader := bufio.NewReader(r.input)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return false, err
	}
	answer := strings.TrimSpace(line)
	return strings.EqualFold(answer, "y") || strings.EqualFold(answer, "yes"), nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (r commandRuntime) printOnlineSessions(sessions []wireOnlineSession) {
	if len(sessions) == 0 {
		_, _ = fmt.Fprintln(r.render.out, "No online sessions found.")
		return
	}
	rows := make([][]string, 0, len(sessions))
	for _, session := range sessions {
		ip := "-"
		if session.IP != nil {
			ip = *session.IP
		}
		rows = append(rows, []string{
			session.ID,
			ip,
			session.StartedAt.UTC().Format("2006-01-02T15:04:05Z"),
			session.Location,
		})
	}
	renderTable(r.render.out, r.palette(), []string{"SID", "IP", "STARTED (UTC)", "LOCATION"}, rows, nil)
}

func (r commandRuntime) printAccountSummary(summary wireAccountSummary) {
	p := r.palette()
	rows := []kvRow{
		{Label: "Username", Value: summary.Identity.Username},
	}
	if summary.Identity.Name != "" {
		rows = append(rows, kvRow{Label: "Name", Value: summary.Identity.Name})
	}
	rows = append(rows,
		kvRow{Label: "Used Traffic", Value: formatBytesHuman(summary.Package.UsedTrafficBytes)},
		kvRow{Label: "Used Duration", Value: formatDurationHuman(summary.Package.UsedDurationSeconds)},
	)
	if summary.Package.PackageCost != nil {
		rows = append(rows, kvRow{Label: "Package Cost", Value: formatMoneyHuman(*summary.Package.PackageCost)})
	}
	if summary.Package.Balance != nil {
		rows = append(rows, kvRow{Label: "Balance", Value: formatMoneyHuman(*summary.Package.Balance)})
	}
	status := p.green("normal")
	if summary.Package.Overdue {
		status = p.red("overdue")
	}
	rows = append(rows,
		kvRow{Label: "Status", Value: status},
		kvRow{Label: "Online Sessions", Value: fmt.Sprintf("%d", summary.OnlineSessionCount)},
	)
	renderKV(r.render.out, p, rows)
}

func (r commandRuntime) printKickResult(result wireKickResult) {
	if len(result.Items) == 0 {
		_, _ = fmt.Fprintln(r.render.out, "No online sessions found.")
		return
	}
	p := r.palette()
	rows := make([][]string, 0, len(result.Items))
	hasErr := false
	for _, item := range result.Items {
		errCode := ""
		outcome := item.Outcome
		if item.Error != nil {
			hasErr = true
			errCode = p.red(item.Error.Code)
			outcome = p.red(item.Outcome)
		} else {
			outcome = p.green(item.Outcome)
		}
		rows = append(rows, []string{item.SessionID, outcome, errCode})
	}
	if hasErr {
		renderTable(r.render.out, p, []string{"SID", "OUTCOME", "ERROR"}, rows, nil)
		return
	}
	trimmed := make([][]string, 0, len(rows))
	for _, row := range rows {
		trimmed = append(trimmed, row[:2])
	}
	renderTable(r.render.out, p, []string{"SID", "OUTCOME"}, trimmed, nil)
}

func (r commandRuntime) printUsageRecords(records []wireUsageRecord) {
	if len(records) == 0 {
		_, _ = fmt.Fprintln(r.render.out, "No usage history records found.")
		return
	}
	rows := make([][]string, 0, len(records))
	for _, item := range records {
		ip := "-"
		if item.IP != nil {
			ip = *item.IP
		}
		period := item.StartedAt.UTC().Format("2006-01-02T15:04:05Z") + " - " + item.EndedAt.UTC().Format("2006-01-02T15:04:05Z")
		rows = append(rows, []string{
			period,
			ip,
			formatBytesHuman(item.TrafficBytes),
			formatDurationHuman(item.DurationSeconds),
		})
	}
	renderTable(r.render.out, r.palette(), []string{"PERIOD (UTC)", "IP", "TRAFFIC", "DURATION"}, rows, []bool{false, false, false, true})
}

func (r commandRuntime) printBillRecords(records []wireBillRecord) {
	if len(records) == 0 {
		_, _ = fmt.Fprintln(r.render.out, "No bill records found.")
		return
	}
	rows := make([][]string, 0, len(records))
	for _, item := range records {
		cost := "-"
		if item.Cost != nil {
			cost = formatMoneyHuman(*item.Cost)
		}
		rows = append(rows, []string{
			"#" + item.ID,
			item.Date,
			cost,
			formatBytesHuman(item.TrafficBytes),
			formatDurationHuman(item.DurationSeconds),
		})
	}
	renderTable(r.render.out, r.palette(), []string{"BILL ID", "DATE", "COST", "TRAFFIC", "DURATION"}, rows, []bool{false, false, true, false, true})
}

func (r commandRuntime) printRechargeRecords(records []wireRechargeRecord) {
	if len(records) == 0 {
		_, _ = fmt.Fprintln(r.render.out, "No recharge records found.")
		return
	}
	rows := make([][]string, 0, len(records))
	for _, item := range records {
		amount := "-"
		if item.Amount != nil {
			amount = formatMoneyHuman(*item.Amount)
		}
		rows = append(rows, []string{
			"#" + item.ID,
			item.PaidAt.UTC().Format("2006-01-02T15:04:05Z"),
			amount,
		})
	}
	renderTable(r.render.out, r.palette(), []string{"RECHARGE ID", "TIME (UTC)", "AMOUNT"}, rows, []bool{false, false, true})
}

type dashboardAuthArgs struct {
	method     ipgw.AuthMethod
	qrProvider ipgw.QRProvider
	qrImage    bool
}

func parseDashboardPageAndMethodArgs(args []string) (dashboardAuthArgs, int, error) {
	auth := dashboardAuthArgs{method: ipgw.AuthMethodPassword}
	page := 1
	methodSeen := false
	qrProviderSeen := false
	pageSeen := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--method" || arg == "-m":
			if methodSeen {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--method was specified more than once")
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--method requires password or qr")
			}
			i++
			parsed, err := parseAuthMethodValue(args[i])
			if err != nil {
				return dashboardAuthArgs{}, 0, err
			}
			auth.method = parsed
			methodSeen = true
		case strings.HasPrefix(arg, "--method="):
			if methodSeen {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--method was specified more than once")
			}
			parsed, err := parseAuthMethodValue(strings.TrimPrefix(arg, "--method="))
			if err != nil {
				return dashboardAuthArgs{}, 0, err
			}
			auth.method = parsed
			methodSeen = true
		case arg == "--qr-provider":
			if qrProviderSeen {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--qr-provider was specified more than once")
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--qr-provider requires neu or wechat")
			}
			i++
			parsed, err := parseQRProviderValue(args[i])
			if err != nil {
				return dashboardAuthArgs{}, 0, err
			}
			auth.qrProvider = parsed
			qrProviderSeen = true
		case strings.HasPrefix(arg, "--qr-provider="):
			if qrProviderSeen {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--qr-provider was specified more than once")
			}
			parsed, err := parseQRProviderValue(strings.TrimPrefix(arg, "--qr-provider="))
			if err != nil {
				return dashboardAuthArgs{}, 0, err
			}
			auth.qrProvider = parsed
			qrProviderSeen = true
		case arg == "--qr-image":
			if auth.qrImage {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--qr-image was specified more than once")
			}
			auth.qrImage = true
		case arg == "--page":
			if pageSeen {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--page was specified more than once")
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--page requires a positive integer")
			}
			i++
			parsed, err := parsePositivePage(args[i])
			if err != nil {
				return dashboardAuthArgs{}, 0, err
			}
			page = parsed
			pageSeen = true
		case strings.HasPrefix(arg, "--page="):
			if pageSeen {
				return dashboardAuthArgs{}, 0, fmt.Errorf("--page was specified more than once")
			}
			parsed, err := parsePositivePage(strings.TrimPrefix(arg, "--page="))
			if err != nil {
				return dashboardAuthArgs{}, 0, err
			}
			page = parsed
			pageSeen = true
		default:
			return dashboardAuthArgs{}, 0, fmt.Errorf("unknown command argument")
		}
	}
	if (qrProviderSeen || auth.qrImage) && auth.method != ipgw.AuthMethodTerminalQR {
		return dashboardAuthArgs{}, 0, fmt.Errorf("--qr-provider and --qr-image require --method qr")
	}
	return auth, page, nil
}

func parsePositivePage(raw string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value < 1 {
		return 0, fmt.Errorf("page must be a positive integer")
	}
	return value, nil
}

type metaKickArgs struct {
	auth dashboardAuthArgs
	all  bool
	yes  bool
	ids  []string
}

func parseDashboardMethodArgs(args []string) (dashboardAuthArgs, error) {
	auth := dashboardAuthArgs{method: ipgw.AuthMethodPassword}
	methodSeen := false
	qrProviderSeen := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--method" || arg == "-m":
			if methodSeen {
				return dashboardAuthArgs{}, fmt.Errorf("--method was specified more than once")
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return dashboardAuthArgs{}, fmt.Errorf("--method requires password or qr")
			}
			i++
			parsed, err := parseAuthMethodValue(args[i])
			if err != nil {
				return dashboardAuthArgs{}, err
			}
			auth.method = parsed
			methodSeen = true
		case strings.HasPrefix(arg, "--method="):
			if methodSeen {
				return dashboardAuthArgs{}, fmt.Errorf("--method was specified more than once")
			}
			parsed, err := parseAuthMethodValue(strings.TrimPrefix(arg, "--method="))
			if err != nil {
				return dashboardAuthArgs{}, err
			}
			auth.method = parsed
			methodSeen = true
		case arg == "--qr-provider":
			if qrProviderSeen {
				return dashboardAuthArgs{}, fmt.Errorf("--qr-provider was specified more than once")
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return dashboardAuthArgs{}, fmt.Errorf("--qr-provider requires neu or wechat")
			}
			i++
			parsed, err := parseQRProviderValue(args[i])
			if err != nil {
				return dashboardAuthArgs{}, err
			}
			auth.qrProvider = parsed
			qrProviderSeen = true
		case strings.HasPrefix(arg, "--qr-provider="):
			if qrProviderSeen {
				return dashboardAuthArgs{}, fmt.Errorf("--qr-provider was specified more than once")
			}
			parsed, err := parseQRProviderValue(strings.TrimPrefix(arg, "--qr-provider="))
			if err != nil {
				return dashboardAuthArgs{}, err
			}
			auth.qrProvider = parsed
			qrProviderSeen = true
		case arg == "--qr-image":
			if auth.qrImage {
				return dashboardAuthArgs{}, fmt.Errorf("--qr-image was specified more than once")
			}
			auth.qrImage = true
		default:
			return dashboardAuthArgs{}, fmt.Errorf("unknown command argument")
		}
	}
	if (qrProviderSeen || auth.qrImage) && auth.method != ipgw.AuthMethodTerminalQR {
		return dashboardAuthArgs{}, fmt.Errorf("--qr-provider and --qr-image require --method qr")
	}
	return auth, nil
}

func parseMetaKickArgs(args []string) (metaKickArgs, error) {
	result := metaKickArgs{auth: dashboardAuthArgs{method: ipgw.AuthMethodPassword}}
	methodSeen := false
	qrProviderSeen := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--all" || arg == "-a":
			if result.all {
				return metaKickArgs{}, fmt.Errorf("--all was specified more than once")
			}
			result.all = true
		case arg == "--yes" || arg == "-y":
			if result.yes {
				return metaKickArgs{}, fmt.Errorf("--yes was specified more than once")
			}
			result.yes = true
		case arg == "--method" || arg == "-m":
			if methodSeen {
				return metaKickArgs{}, fmt.Errorf("--method was specified more than once")
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return metaKickArgs{}, fmt.Errorf("--method requires password or qr")
			}
			i++
			parsed, err := parseAuthMethodValue(args[i])
			if err != nil {
				return metaKickArgs{}, err
			}
			result.auth.method = parsed
			methodSeen = true
		case strings.HasPrefix(arg, "--method="):
			if methodSeen {
				return metaKickArgs{}, fmt.Errorf("--method was specified more than once")
			}
			parsed, err := parseAuthMethodValue(strings.TrimPrefix(arg, "--method="))
			if err != nil {
				return metaKickArgs{}, err
			}
			result.auth.method = parsed
			methodSeen = true
		case arg == "--qr-provider":
			if qrProviderSeen {
				return metaKickArgs{}, fmt.Errorf("--qr-provider was specified more than once")
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return metaKickArgs{}, fmt.Errorf("--qr-provider requires neu or wechat")
			}
			i++
			parsed, err := parseQRProviderValue(args[i])
			if err != nil {
				return metaKickArgs{}, err
			}
			result.auth.qrProvider = parsed
			qrProviderSeen = true
		case strings.HasPrefix(arg, "--qr-provider="):
			if qrProviderSeen {
				return metaKickArgs{}, fmt.Errorf("--qr-provider was specified more than once")
			}
			parsed, err := parseQRProviderValue(strings.TrimPrefix(arg, "--qr-provider="))
			if err != nil {
				return metaKickArgs{}, err
			}
			result.auth.qrProvider = parsed
			qrProviderSeen = true
		case arg == "--qr-image":
			if result.auth.qrImage {
				return metaKickArgs{}, fmt.Errorf("--qr-image was specified more than once")
			}
			result.auth.qrImage = true
		case strings.HasPrefix(arg, "-"):
			return metaKickArgs{}, fmt.Errorf("unknown kick flag")
		default:
			result.ids = append(result.ids, arg)
		}
	}
	if (qrProviderSeen || result.auth.qrImage) && result.auth.method != ipgw.AuthMethodTerminalQR {
		return metaKickArgs{}, fmt.Errorf("--qr-provider and --qr-image require --method qr")
	}
	if err := validateKickTargetSelection(result.all, result.ids); err != nil {
		return metaKickArgs{}, err
	}
	return result, nil
}

func validateKickTargetSelection(all bool, ids []string) error {
	if all && len(ids) > 0 {
		return fmt.Errorf("cannot combine --all with explicit session IDs")
	}
	if !all && len(ids) == 0 {
		return fmt.Errorf("specify at least one session ID or --all")
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		trimmed := strings.TrimSpace(id)
		if !dashboard.ValidSessionID(trimmed) {
			return fmt.Errorf("session ID must contain only digits")
		}
		if _, dup := seen[trimmed]; dup {
			return fmt.Errorf("duplicate session ID specified")
		}
		seen[trimmed] = struct{}{}
	}
	return nil
}

func parseAuthMethodValue(raw string) (ipgw.AuthMethod, error) {
	switch raw {
	case "password":
		return ipgw.AuthMethodPassword, nil
	case "qr":
		return ipgw.AuthMethodTerminalQR, nil
	case "sms":
		return ipgw.AuthMethodSMS, nil
	default:
		return "", fmt.Errorf("--method must be password, qr, or sms")
	}
}

func staticPasswordProvider(password string) ipgw.CredentialProvider {
	return ipgw.CredentialProviderFunc(func(ctx context.Context, _ ipgw.CredentialRequest) (ipgw.Credential, error) {
		if err := ctx.Err(); err != nil {
			return ipgw.Credential{}, err
		}
		return ipgw.Credential{Password: password}, nil
	})
}

func unsupportedError(message string) error {
	return &ipgw.Error{Code: ipgw.CodeUnsupported, Message: message}
}

func formatBytesHuman(bytes int64) string {
	switch {
	case bytes >= 1000*1000*1000:
		return fmt.Sprintf("%.2f GB (%d B)", float64(bytes)/1e9, bytes)
	case bytes >= 1000*1000:
		return fmt.Sprintf("%.2f MB (%d B)", float64(bytes)/1e6, bytes)
	case bytes >= 1000:
		return fmt.Sprintf("%.2f KB (%d B)", float64(bytes)/1e3, bytes)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func formatDurationHuman(seconds int64) string {
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	return fmt.Sprintf("%d:%02d:%02d", h, m, s)
}

func formatMoneyHuman(money ipgw.Money) string {
	sign := ""
	minor := money.MinorUnits
	if minor < 0 {
		sign = "-"
		minor = -minor
	}
	currency := money.Currency
	if currency == "" {
		currency = "CNY"
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, minor/100, minor%100, currency)
}
