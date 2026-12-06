package webui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/updater"
)

// --- 1.7.0 CAS SMS Login Handlers (ADR-0032) ---

func (s *Server) handleSMSStart(w http.ResponseWriter, r *http.Request) {
	if !IsSecureCredentialTransport(r, s.opts.TrustProxyHTTPS) {
		writeErrorJSON(w, http.StatusForbidden, "insecure_transport", "SMS login over plaintext non-loopback HTTP is forbidden; use loopback or HTTPS", false)
		return
	}
	var req struct {
		Profile          string `json:"profile"`
		ExpectedUsername string `json:"expected_username,omitempty"`
		BindIP           string `json:"bind_ip"`
		Switch           bool   `json:"switch"`
	}
	if err := decodeJSONBody(r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "invalid JSON request body", false)
		return
	}
	st, err := s.sms.Start(context.Background(), app.LoginOptions{
		RequestOptions: app.RequestOptions{
			Profile: strings.TrimSpace(req.Profile),
			BindIP:  strings.TrimSpace(req.BindIP),
		},
		ExpectedUsername: strings.TrimSpace(req.ExpectedUsername),
		Switch:           req.Switch,
		Method:           ipgw.AuthMethodSMS,
	})
	if err != nil {
		stCode, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, stCode, code, msg, retryable)
		return
	}
	writeOKJSON(w, http.StatusAccepted, st)
}

func (s *Server) handleSMSCaptcha(w http.ResponseWriter, r *http.Request) {
	if !IsSecureCredentialTransport(r, s.opts.TrustProxyHTTPS) {
		writeErrorJSON(w, http.StatusForbidden, "insecure_transport", "submitting phone or CAPTCHA over plaintext non-loopback HTTP is forbidden", false)
		return
	}
	var req struct {
		Phone       string `json:"phone"`
		CaptchaCode string `json:"captcha_code"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "invalid JSON request body", false)
		return
	}
	phone := strings.TrimSpace(req.Phone)
	captcha := strings.TrimSpace(req.CaptchaCode)
	if phone == "" || captcha == "" {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "phone and captcha_code are required", false)
		return
	}
	st, err := s.sms.SubmitCaptcha(phone, captcha)
	if err != nil {
		writeErrorJSON(w, http.StatusConflict, "invalid_state", err.Error(), false)
		return
	}
	writeOKJSON(w, http.StatusAccepted, st)
}

func (s *Server) handleSMSCode(w http.ResponseWriter, r *http.Request) {
	if !IsSecureCredentialTransport(r, s.opts.TrustProxyHTTPS) {
		writeErrorJSON(w, http.StatusForbidden, "insecure_transport", "submitting SMS verification code over plaintext non-loopback HTTP is forbidden", false)
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "invalid JSON request body", false)
		return
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "SMS verification code is required", false)
		return
	}
	st, err := s.sms.SubmitCode(code)
	if err != nil {
		writeErrorJSON(w, http.StatusConflict, "invalid_state", err.Error(), false)
		return
	}
	writeOKJSON(w, http.StatusAccepted, st)
}

func (s *Server) handleSMSStatus(w http.ResponseWriter, _ *http.Request) {
	writeOKJSON(w, http.StatusOK, s.sms.Status())
}

func (s *Server) handleSMSCancel(w http.ResponseWriter, _ *http.Request) {
	writeOKJSON(w, http.StatusOK, s.sms.Cancel())
}

// --- QR-Authenticated Self-Service Dashboard Fetch (for Gateway Key users) ---

func (s *Server) handleDashboardQRStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Profile          string `json:"profile"`
		ExpectedUsername string `json:"expected_username,omitempty"`
		BindIP           string `json:"bind_ip"`
		QRProvider       string `json:"qr_provider,omitempty"`
	}
	if err := decodeJSONBody(r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "invalid JSON request body", false)
		return
	}
	qrProvider, err := parseQRProvider(req.QRProvider)
	if err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", err.Error(), false)
		return
	}
	st, err := s.qr.StartDashboardFetch(context.Background(), app.DashboardOptions{
		RequestOptions: app.RequestOptions{
			Profile: strings.TrimSpace(req.Profile),
			BindIP:  strings.TrimSpace(req.BindIP),
		},
		ExpectedUsername: strings.TrimSpace(req.ExpectedUsername),
		Method:           ipgw.AuthMethodTerminalQR,
		QRProvider:       qrProvider,
	})
	if err != nil {
		stCode, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, stCode, code, msg, retryable)
		return
	}
	writeOKJSON(w, http.StatusAccepted, st)
}

// --- Paginated Account History (Usage / Bills / Recharges) ---

func parsePageQuery(r *http.Request) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("page"))
	if raw == "" {
		return 1, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("page must be a positive integer")
	}
	return n, nil
}

func (s *Server) handleAccountUsage(w http.ResponseWriter, r *http.Request) {
	page, err := parsePageQuery(r)
	if err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", err.Error(), false)
		return
	}
	opts, errStatus, errCode, errMsg := s.dashboardOptionsFromRequest(r)
	if errStatus != 0 {
		writeErrorJSON(w, errStatus, errCode, errMsg, false)
		return
	}
	dash, err := s.opts.Gateway.OpenDashboard(r.Context(), opts)
	if err != nil {
		st, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, st, code, msg, retryable)
		return
	}
	defer dash.Close()

	records, err := dash.ListUsageHistory(r.Context(), ipgw.PageRequest{Page: page})
	if err != nil {
		st, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, st, code, msg, retryable)
		return
	}
	writeOKJSON(w, http.StatusOK, map[string]any{"page": page, "records": records})
}

func (s *Server) handleAccountBills(w http.ResponseWriter, r *http.Request) {
	page, err := parsePageQuery(r)
	if err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", err.Error(), false)
		return
	}
	opts, errStatus, errCode, errMsg := s.dashboardOptionsFromRequest(r)
	if errStatus != 0 {
		writeErrorJSON(w, errStatus, errCode, errMsg, false)
		return
	}
	dash, err := s.opts.Gateway.OpenDashboard(r.Context(), opts)
	if err != nil {
		st, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, st, code, msg, retryable)
		return
	}
	defer dash.Close()

	records, err := dash.ListBills(r.Context(), ipgw.PageRequest{Page: page})
	if err != nil {
		st, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, st, code, msg, retryable)
		return
	}
	writeOKJSON(w, http.StatusOK, map[string]any{"page": page, "records": records})
}

func (s *Server) handleAccountRecharges(w http.ResponseWriter, r *http.Request) {
	page, err := parsePageQuery(r)
	if err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", err.Error(), false)
		return
	}
	opts, errStatus, errCode, errMsg := s.dashboardOptionsFromRequest(r)
	if errStatus != 0 {
		writeErrorJSON(w, errStatus, errCode, errMsg, false)
		return
	}
	dash, err := s.opts.Gateway.OpenDashboard(r.Context(), opts)
	if err != nil {
		st, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, st, code, msg, retryable)
		return
	}
	defer dash.Close()

	records, err := dash.ListRecharges(r.Context(), ipgw.PageRequest{Page: page})
	if err != nil {
		st, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, st, code, msg, retryable)
		return
	}
	writeOKJSON(w, http.StatusOK, map[string]any{"page": page, "records": records})
}

// --- Multi-NIC Network Scan ---

type networkScanItem struct {
	Interface ipgw.Interface `json:"interface"`
	Status    *ipgw.Status   `json:"status,omitempty"`
	Error     *apiErrorBody  `json:"error,omitempty"`
}

func (s *Server) handleNetworkScan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Scope  string `json:"scope"`
		BindIP string `json:"bind_ip"`
	}
	if err := decodeJSONBody(r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "invalid JSON request body", false)
		return
	}
	scope := strings.ToLower(strings.TrimSpace(req.Scope))
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "bound" {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "scope must be all or bound", false)
		return
	}
	bindIP := strings.TrimSpace(req.BindIP)
	if scope == "bound" && bindIP == "" {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "bind_ip is required when scope=bound", false)
		return
	}

	ifaces, err := s.opts.Gateway.ListInterfaces(r.Context())
	if err != nil {
		st, code, msg, retryable := httpStatusForError(err)
		writeErrorJSON(w, st, code, msg, retryable)
		return
	}

	selected := ifaces
	if scope == "bound" {
		selected = nil
		for _, iface := range ifaces {
			if iface.IP.String() == bindIP {
				selected = append(selected, iface)
			}
		}
		if len(selected) == 0 {
			writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "no local interface matches bind_ip", false)
			return
		}
	}

	results := make([]networkScanItem, 0, len(selected))
	for _, iface := range selected {
		probeCtx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		st, probeErr := s.opts.Gateway.Status(probeCtx, app.RequestOptions{BindIP: iface.IP.String()})
		cancel()

		item := networkScanItem{Interface: iface}
		if probeErr != nil {
			_, code, msg, retryable := httpStatusForError(probeErr)
			item.Error = &apiErrorBody{Code: code, Message: msg, Retryable: retryable}
		} else {
			stCopy := st
			item.Status = &stCopy
		}
		results = append(results, item)
	}
	writeOKJSON(w, http.StatusOK, map[string]any{"results": results})
}

// --- Preferences & Multi-NIC Keep-Alive Rules ---

func (s *Server) handlePreferencesGet(w http.ResponseWriter, _ *http.Request) {
	writeOKJSON(w, http.StatusOK, s.stateStore.Preferences())
}

func (s *Server) handlePreferencesPut(w http.ResponseWriter, r *http.Request) {
	var req Preferences
	if err := decodeJSONBody(r, &req); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "invalid preferences JSON", false)
		return
	}
	saved, err := s.stateStore.SetPreferences(req)
	if err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, "internal", "failed to save preferences", false)
		return
	}
	writeOKJSON(w, http.StatusOK, saved)
}

func (s *Server) handleKeepAliveRuleUpsert(w http.ResponseWriter, r *http.Request) {
	var rule KeepAliveRule
	if err := decodeJSONBody(r, &rule); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "invalid keep-alive rule JSON", false)
		return
	}
	snap, err := s.keepAlive.UpsertRule(rule)
	if err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", err.Error(), false)
		return
	}
	writeOKJSON(w, http.StatusOK, snap)
}

func (s *Server) handleKeepAliveRuleDelete(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "rule id is required", false)
		return
	}
	snap, err := s.keepAlive.DeleteRule(id)
	if err != nil {
		writeErrorJSON(w, http.StatusNotFound, "not_found", err.Error(), false)
		return
	}
	writeOKJSON(w, http.StatusOK, snap)
}

// --- Safe Read-Only Dual-Channel Update Check (UI ui-v* + Core v*) ---

const defaultUIReleasesURL = "https://api.github.com/repos/UnbalancedCat/ipgw-meta/releases?per_page=20"

type UpdateChannelResult struct {
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version,omitempty"`
	UpdateAvailable bool   `json:"update_available"`
	Platform        string `json:"platform"`
	ReleaseURL      string `json:"release_url,omitempty"`
	Error           string `json:"error,omitempty"`
}

type DualUpdateCheckResult struct {
	UI   UpdateChannelResult `json:"ui"`
	Core UpdateChannelResult `json:"core"`
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	checkCtx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	platform := runtime.GOOS + "-" + runtime.GOARCH
	result := DualUpdateCheckResult{
		UI: UpdateChannelResult{
			CurrentVersion: s.opts.Version,
			Platform:       platform,
		},
		Core: UpdateChannelResult{
			CurrentVersion: s.opts.CoreVersion,
			Platform:       platform,
		},
	}

	// 1. Check Core (v1.x) via ADR-0030 updater
	coreClient := s.opts.Updater
	if coreClient == nil {
		coreClient = updater.New(updater.Options{CurrentVersion: s.opts.CoreVersion})
	}
	if coreRes, err := coreClient.Check(checkCtx); err != nil {
		result.Core.Error = err.Error()
	} else {
		result.Core.CurrentVersion = coreRes.CurrentVersion
		result.Core.LatestVersion = coreRes.LatestVersion
		result.Core.UpdateAvailable = coreRes.UpdateAvailable
		result.Core.Platform = coreRes.Platform
		result.Core.ReleaseURL = coreRes.ReleaseURL
	}

	// 2. Check UI (ui-v*) via GitHub Releases list (HTTPS-only, bounded)
	uiURL := s.opts.UIReleasesURL
	if uiURL == "" {
		uiURL = defaultUIReleasesURL
	}
	if uiRes, err := checkUIRelease(checkCtx, uiURL, s.opts.Version, platform); err != nil {
		result.UI.Error = err.Error()
	} else {
		result.UI = uiRes
	}

	writeOKJSON(w, http.StatusOK, result)
}

type ReleaseNoteItem struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
	Body        string `json:"body,omitempty"`
	HTMLURL     string `json:"html_url,omitempty"`
	Prerelease  bool   `json:"prerelease,omitempty"`
}

type ChangelogResponse struct {
	CurrentVersion     string            `json:"current_version"`
	LastSeenVersion    string            `json:"last_seen_version,omitempty"`
	ShouldShowWhatsNew bool              `json:"should_show_whats_new"`
	Releases           []ReleaseNoteItem `json:"releases"`
	Error              string            `json:"error,omitempty"`
}

func isTrackableReleaseVersion(ver string) bool {
	v := strings.TrimSpace(ver)
	if v == "" || v == "dev" || strings.HasPrefix(v, "dev-") {
		return false
	}
	return true
}

// fetchUIChangelogFn can be overridden in unit tests to avoid live network calls.
var fetchUIChangelogFn = fetchUIChangelog

func (s *Server) handleUpdateChangelog(w http.ResponseWriter, r *http.Request) {
	currentVersion := strings.TrimSpace(s.opts.Version)
	lastSeen := strings.TrimSpace(s.stateStore.LastSeenVersion())
	onlyCheck := strings.TrimSpace(r.URL.Query().Get("only_check")) == "1"

	shouldShow := false
	if isTrackableReleaseVersion(currentVersion) {
		if lastSeen == "" {
			// Fresh install: silently record current version without interrupting the user.
			_ = s.stateStore.SetLastSeenVersion(currentVersion)
			lastSeen = currentVersion
		} else if lastSeen != currentVersion {
			shouldShow = true
		}
	}

	resp := ChangelogResponse{
		CurrentVersion:     currentVersion,
		LastSeenVersion:    lastSeen,
		ShouldShowWhatsNew: shouldShow,
		Releases:           []ReleaseNoteItem{},
	}

	if onlyCheck && !shouldShow {
		writeOKJSON(w, http.StatusOK, resp)
		return
	}

	uiURL := s.opts.UIReleasesURL
	if uiURL == "" {
		uiURL = defaultUIReleasesURL
	}
	fetchCtx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	items, err := fetchUIChangelogFn(fetchCtx, uiURL, 5)
	if err != nil {
		resp.Error = err.Error()
	} else {
		resp.Releases = items
	}
	writeOKJSON(w, http.StatusOK, resp)
}

func (s *Server) handleUpdateChangelogSeen(w http.ResponseWriter, _ *http.Request) {
	currentVersion := strings.TrimSpace(s.opts.Version)
	if isTrackableReleaseVersion(currentVersion) {
		if err := s.stateStore.SetLastSeenVersion(currentVersion); err != nil {
			writeErrorJSON(w, http.StatusInternalServerError, "internal", "failed to persist seen version", false)
			return
		}
	}
	writeOKJSON(w, http.StatusOK, map[string]any{
		"last_seen_version": s.stateStore.LastSeenVersion(),
	})
}

func fetchUIChangelog(ctx context.Context, rawURL string, limit int) ([]ReleaseNoteItem, error) {
	if limit <= 0 {
		limit = 5
	}
	u, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(u.Scheme, "https") {
		return nil, errors.New("UI changelog URL must use HTTPS")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "IPGW-Meta-WebUI/1 (+https://github.com/UnbalancedCat/ipgw-meta)")
	req.Header.Set("Accept", "application/vnd.github+json")

	httpClient := &http.Client{Timeout: 12 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release list request failed with status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	var releases []struct {
		TagName     string `json:"tag_name"`
		Name        string `json:"name"`
		PublishedAt string `json:"published_at"`
		Body        string `json:"body"`
		HTMLURL     string `json:"html_url"`
		Draft       bool   `json:"draft"`
		Prerelease  bool   `json:"prerelease"`
	}
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, errors.New("invalid release list JSON")
	}

	out := make([]ReleaseNoteItem, 0, limit)
	for _, rel := range releases {
		if rel.Draft || !strings.HasPrefix(rel.TagName, "ui-v") {
			continue
		}
		notes := strings.TrimSpace(rel.Body)
		if len(notes) > 4000 {
			notes = notes[:4000] + "\n…"
		}
		out = append(out, ReleaseNoteItem{
			TagName:     rel.TagName,
			Name:        strings.TrimSpace(rel.Name),
			PublishedAt: rel.PublishedAt,
			Body:        notes,
			HTMLURL:     rel.HTMLURL,
			Prerelease:  rel.Prerelease,
		})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func checkUIRelease(ctx context.Context, rawURL, currentVersion, platform string) (UpdateChannelResult, error) {
	res := UpdateChannelResult{
		CurrentVersion: currentVersion,
		Platform:       platform,
	}
	u, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(u.Scheme, "https") {
		return res, errors.New("UI release check URL must use HTTPS")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return res, err
	}
	req.Header.Set("User-Agent", "IPGW-Meta-WebUI/1 (+https://github.com/UnbalancedCat/ipgw-meta)")
	req.Header.Set("Accept", "application/vnd.github+json")

	httpClient := &http.Client{Timeout: 12 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return res, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return res, fmt.Errorf("release list request failed with status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return res, err
	}

	var releases []struct {
		TagName    string `json:"tag_name"`
		HTMLURL    string `json:"html_url"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.Unmarshal(body, &releases); err != nil {
		return res, errors.New("invalid release list JSON")
	}

	curVer, hasCurVer := parseSimpleSemVer(strings.TrimPrefix(strings.TrimPrefix(currentVersion, "ui-v"), "v"))
	allowPrerelease := !hasCurVer || curVer.prerelease != ""

	var bestTag, bestURL string
	var bestVer simpleSemVer
	hasBest := false

	for _, rel := range releases {
		if rel.Draft {
			continue
		}
		if rel.Prerelease && !allowPrerelease {
			continue
		}
		if !strings.HasPrefix(rel.TagName, "ui-v") {
			continue
		}
		v, ok := parseSimpleSemVer(strings.TrimPrefix(rel.TagName, "ui-v"))
		if !ok {
			continue
		}
		if v.prerelease != "" && !allowPrerelease {
			continue
		}
		if !hasBest || compareSimpleSemVer(v, bestVer) > 0 {
			bestVer = v
			bestTag = rel.TagName
			bestURL = rel.HTMLURL
			hasBest = true
		}
	}

	if !hasBest {
		res.LatestVersion = ""
		res.UpdateAvailable = false
		return res, nil
	}
	res.LatestVersion = bestTag
	res.ReleaseURL = bestURL
	if !hasCurVer {
		res.UpdateAvailable = true
	} else {
		res.UpdateAvailable = compareSimpleSemVer(bestVer, curVer) > 0
	}
	return res, nil
}

type simpleSemVer struct {
	core       [3]int
	prerelease string
}

func parseSimpleSemVer(raw string) (simpleSemVer, bool) {
	s := strings.TrimSpace(raw)
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	pre := ""
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
		if pre == "" {
			return simpleSemVer{}, false
		}
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return simpleSemVer{}, false
	}
	var out simpleSemVer
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return simpleSemVer{}, false
		}
		out.core[i] = n
	}
	out.prerelease = pre
	return out, true
}

func compareSimpleSemVer(a, b simpleSemVer) int {
	for i := 0; i < 3; i++ {
		if a.core[i] != b.core[i] {
			if a.core[i] > b.core[i] {
				return 1
			}
			return -1
		}
	}
	// Release > prerelease
	if a.prerelease == "" && b.prerelease == "" {
		return 0
	}
	if a.prerelease == "" {
		return 1
	}
	if b.prerelease == "" {
		return -1
	}
	ap := strings.Split(a.prerelease, ".")
	bp := strings.Split(b.prerelease, ".")
	limit := len(ap)
	if len(bp) < limit {
		limit = len(bp)
	}
	for i := 0; i < limit; i++ {
		if ap[i] == bp[i] {
			continue
		}
		an, aErr := strconv.Atoi(ap[i])
		bn, bErr := strconv.Atoi(bp[i])
		switch {
		case aErr == nil && bErr == nil:
			if an > bn {
				return 1
			}
			return -1
		case aErr == nil:
			return -1
		case bErr == nil:
			return 1
		default:
			if ap[i] > bp[i] {
				return 1
			}
			return -1
		}
	}
	if len(ap) > len(bp) {
		return 1
	}
	if len(ap) < len(bp) {
		return -1
	}
	return 0
}

// --- Secure Profile Secret Provisioning Helpers ---

func (s *Server) provisionProfileSecret(provider config.CredentialProvider, profileName, reference, secret string) (string, error) {
	if secret == "" {
		return reference, nil
	}
	switch provider {
	case config.ProviderKeyring:
		opts := config.ProviderOptions{Keyring: s.opts.Keyring}
		if reference == "" {
			freshRef, err := config.NewOpaqueKeyringReference("profile-")
			if err != nil {
				return "", err
			}
			ref := config.CredentialRef{Provider: config.ProviderKeyring, Reference: freshRef}
			if err := config.SetFreshKeyringPassword(ref, secret, opts); err != nil {
				return "", err
			}
			return freshRef, nil
		}
		ref := config.CredentialRef{Provider: config.ProviderKeyring, Reference: reference}
		if err := config.SetKeyringPassword(ref, secret, opts); err != nil {
			return "", err
		}
		return reference, nil

	case config.ProviderFile:
		if strings.TrimSpace(s.opts.ConfigBaseDir) == "" {
			return "", errors.New("config base directory is unavailable for file credential storage")
		}
		rel := strings.TrimSpace(reference)
		if rel == "" {
			rel = filepath.Join("secrets", profileName+".secret")
		}
		if filepath.IsAbs(rel) {
			return "", errors.New("file credential reference must be a relative path inside the config directory when writing from WebUI")
		}
		clean := filepath.Clean(rel)
		if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return "", errors.New("file credential reference must not escape the config directory")
		}
		target := filepath.Join(s.opts.ConfigBaseDir, clean)
		if err := config.WritePrivateFile(target, []byte(secret)); err != nil {
			return "", fmt.Errorf("write restricted credential file: %w", err)
		}
		return filepath.ToSlash(clean), nil

	default:
		return "", fmt.Errorf("saving a secret is only supported for keyring or file providers")
	}
}
