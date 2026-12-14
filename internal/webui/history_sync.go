package webui

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/keepalive"
)

type historyProgress struct {
	Account     string `json:"account"`
	ID          string `json:"id"`
	State       string `json:"state"`
	Kind        string `json:"kind"`
	Page        int    `json:"page"`
	Count       int    `json:"count"`
	Full        bool   `json:"full"`
	Automatic   bool   `json:"automatic"`
	DailyFailed bool   `json:"daily_failed,omitempty"`
	officialAt  int64
	Message     string `json:"message"`
	Updated     int64  `json:"updated"`
}
type historyTask struct {
	progress historyProgress
	cancel   context.CancelFunc
	window   string
}
type historyManager struct {
	mu       sync.Mutex
	parent   context.Context
	jobs     map[string]historyTask
	wg       sync.WaitGroup
	interval time.Duration
}

func (s *Server) serveHistory(parent context.Context) func() {
	h := &s.history
	ctx, cancel := context.WithCancel(parent)
	h.mu.Lock()
	h.parent = ctx
	h.mu.Unlock()
	events, unsubscribe := s.broker.Subscribe()
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		defer unsubscribe()
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		s.scheduleHistory()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.scheduleHistory()
			case ev, ok := <-events:
				if !ok {
					return
				}
				if ev.Type == EventStatus {
					if st, ok := ExtractStatusPayload(ev.Data); ok {
						if v, ok := st.TrafficSnapshot(); ok {
							r := historyRow{Kind: "snapshots", Source: "gateway", At: stamp(v.ObservedAt), Date: localDay(v.ObservedAt), Value: v.Bytes, Observed: v.ObservedAt.UnixMilli()}
							r.Key = r.identity()
							s.observeHistory(v.Account, r)
						}
					}
				} else if ev.Type == EventDashboardData {
					if payload, ok := ev.Data.(map[string]any); ok {
						if v, ok := payload["summary"].(ipgw.AccountSummary); ok && v.Identity.Username != "" {
							s.observeHistory(accountKey(v.Identity.Username), packageRow(ctx, nil, v))
						}
					}
				}
			}
		}
	}()
	return func() { h.mu.Lock(); cancel(); h.mu.Unlock(); h.wg.Wait() }
}
func (s *Server) observeHistory(a string, r historyRow) {
	var p policy
	if s.historyTx(false, func(tx *sql.Tx) error { var e error; p, e = getPolicy(tx, a); return e }) == nil && !p.Archived && stored(p, r, false) {
		_ = s.saveRows(a, p.Revision, "", []historyRow{r}, false)
	}
}
func (s *Server) prepareCapture(r *http.Request, profile string) func(any, app.DashboardSession) {
	win := windowID(r)
	ignore := func(any, app.DashboardSession) {}
	scope, e := s.billScope(profile)
	if e != nil {
		return ignore
	}
	a := accountKey(scope.user)
	var p policy
	if s.historyTx(false, func(tx *sql.Tx) error { var err error; p, err = getPolicy(tx, a); return err }) != nil || p.Archived {
		return ignore
	}
	return func(data any, d app.DashboardSession) {
		curr, e := s.billScope(profile)
		if e != nil || curr.key != scope.key {
			return
		}
		rows := historyRows(data)
		if v, ok := data.(ipgw.AccountSummary); ok {
			if v.Identity.Username != scope.user || v.ObservedAt.IsZero() {
				return
			}
			rows = []historyRow{packageRow(r.Context(), d, v)}
		}
		_ = s.saveRows(a, p.Revision, win, rows, false)
	}
}
func officialDue(p policy, now time.Time) bool {
	_, enabled := p.Months["daily"]
	return enabled && localDay(time.Unix(p.OfficialAt, 0)) != localDay(now)
}

func (s *Server) scheduleHistory() {
	s.reconcileHistory()
	accounts, err := s.historyAccounts("")
	if err != nil {
		return
	}
	for _, x := range accounts {
		p := x.Policy
		_, usage := p.Months["usage"]
		_, snapshots := p.Months["snapshots"]
		if !usage && !snapshots && !officialDue(p, time.Now()) && localDay(time.Unix(p.Daily, 0)) == localDay(time.Now()) {
			continue
		}
		if p.Auto && !p.Archived && p.Pause == "" && p.Next <= time.Now().Unix() {
			_, _ = s.startHistory(x, historyRequest{Account: x.ID, Revision: p.Revision, Profile: p.Profile, Consent: true}, "", true)
		}
	}
}
func (s *Server) historyJobs(win string) map[string]historyProgress {
	h := &s.history
	h.mu.Lock()
	defer h.mu.Unlock()
	out := map[string]historyProgress{}
	for id, t := range h.jobs {
		if t.window == "" || t.window == win {
			out[id] = t.progress
		}
	}
	_ = s.historyTx(false, func(tx *sql.Tx) error {
		rows, e := tx.Query("SELECT body FROM vault.jobs WHERE until_ms>?", time.Now().UnixMilli())
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var raw string
			var p historyProgress
			if rows.Scan(&raw) == nil && json.Unmarshal([]byte(raw), &p) == nil {
				out[p.Account] = p
			}
		}
		return rows.Err()
	})
	return out
}
func (s *Server) stopWindow(win string) {
	h := &s.history
	h.mu.Lock()
	defer h.mu.Unlock()
	for a, t := range h.jobs {
		if win != "" && t.window == win {
			t.cancel()
			delete(h.jobs, a)
		}
	}
}
func (s *Server) stopHistory(a string) {
	h := &s.history
	h.mu.Lock()
	defer h.mu.Unlock()
	if t, ok := h.jobs[a]; ok {
		t.cancel()
		delete(h.jobs, a)
	}
}

var errInProgress = errors.New("history task already in progress")

func (s *Server) startHistory(x historyAccount, req historyRequest, win string, auto bool) (any, error) {
	h := &s.history
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.jobs == nil {
		h.jobs = map[string]historyTask{}
	}
	if req.Action == "cancel" {
		if t, ok := h.jobs[x.ID]; ok && (t.window == "" || t.window == win) && req.First == t.progress.ID {
			t.cancel()
		}
		if len(x.Policy.Months) > 0 && req.First != "" {
			err := s.historyTx(false, func(tx *sql.Tx) error {
				res, e := tx.Exec("DELETE FROM vault.jobs WHERE a=? AND owner=?", x.ID, req.First)
				if e != nil {
					return e
				}
				if n, _ := res.RowsAffected(); n == 1 && x.Policy.Auto {
					q, err := getPolicy(tx, x.ID)
					if err != nil {
						return err
					}
					q.Next = time.Now().Add(time.Duration(q.Hours) * time.Hour).Unix()
					return savePolicy(tx, x.ID, q)
				}
				return e
			})
			return true, err
		}
		return true, nil
	}
	if t, ok := h.jobs[x.ID]; ok && t.progress.State == "running" {
		return nil, errInProgress
	}
	if req.Action != "" {
		return nil, errParams
	}
	if req.Revision != x.Policy.Revision || x.Policy.Archived {
		return nil, errHistoryChanged
	}
	cfg, _, err := s.opts.Store.Load()
	if err != nil {
		return nil, err
	}
	src, exists := cfg.Profiles[req.Profile]
	if !exists || src.Username != x.User || (!validKind(req.Filter.Kind) && req.Filter.Kind != "") {
		return nil, errParams
	}
	binding := sourceBinding(req.Profile, src)
	if auto && (!x.Policy.Auto || x.Policy.Pause != "" || binding != x.Policy.Binding || !unattended(src)) {
		return nil, errHistoryChanged
	}
	if req.Password == "" && (!req.Consent || src.Credential.Provider == config.ProviderPrompt) {
		return nil, errParams
	}
	ctx := h.parent
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p := historyProgress{Account: x.ID, ID: rand.Text(), State: "running", Kind: "snapshots", Automatic: auto, Full: req.Full, Updated: time.Now().Unix()}
	durable := len(x.Policy.Months) > 0
	ownerWin := win
	if durable {
		err = s.historyTx(true, func(tx *sql.Tx) error {
			current, e := getPolicy(tx, x.ID)
			if e != nil {
				return e
			}
			if current.Revision != req.Revision || auto && (!current.Auto || current.Pause != "" || current.Binding != binding || current.Next > time.Now().Unix()) {
				return errHistoryChanged
			}
			result, e := tx.Exec("INSERT INTO vault.jobs VALUES(?,?,?,?) ON CONFLICT(a) DO UPDATE SET owner=excluded.owner,until_ms=excluded.until_ms,body=excluded.body WHERE until_ms<=?", x.ID, p.ID, time.Now().Add(2*time.Minute).UnixMilli(), encoded(p), time.Now().UnixMilli())
			if e != nil {
				return e
			}
			n, e := result.RowsAffected()
			if n != 1 {
				return errInProgress
			}
			return e
		})
		if err != nil {
			return nil, err
		}
		ownerWin = ""
	}
	ctx, cancel := context.WithCancel(ctx)
	h.jobs[x.ID] = historyTask{p, cancel, ownerWin}
	h.wg.Add(1)
	go func(p historyProgress) {
		defer h.wg.Done()
		defer cancel()
		err := s.runHistory(ctx, x, req, src, win, &p)
		s.finishHistory(x, p, err)
	}(p)
	return p, nil
}
func (s *Server) publishProgress(p historyProgress) {
	h := &s.history
	h.mu.Lock()
	t := h.jobs[p.Account]
	if t.progress.ID == p.ID {
		t.progress = p
		h.jobs[p.Account] = t
	}
	h.mu.Unlock()
	if t.window == "" && t.progress.ID == p.ID {
		s.broker.Publish("history_sync", p)
	}
}
func (s *Server) checkHistory(ctx context.Context, x historyAccount, name, binding string, p historyProgress) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	cfg, _, err := s.opts.Store.Load()
	if err != nil {
		return err
	}
	if v, ok := cfg.Profiles[name]; !ok || sourceBinding(name, v) != binding {
		return errHistoryChanged
	}
	if len(x.Policy.Months) > 0 {
		err = s.historyTx(false, func(tx *sql.Tx) error {
			res, err := tx.Exec("UPDATE vault.jobs SET until_ms=?,body=? WHERE a=? AND owner=?", time.Now().Add(2*time.Minute).UnixMilli(), encoded(p), x.ID, p.ID)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n != 1 {
				return context.Canceled
			}
			return nil
		})
	}
	return err
}
func (s *Server) finishHistory(x historyAccount, p historyProgress, err error) {
	p.Updated = time.Now().Unix()
	var limited interface{ RetryAfter() time.Duration }
	throttled := errors.As(err, &limited)
	switch {
	case err == nil && p.DailyFailed:
		p.State = "partial"
		p.Message = "官方日统计未更新，已保留本地数据"
	case err == nil:
		p.State = "done"
		p.Message = "同步完成"
	case errors.Is(err, context.Canceled):
		p.State = "canceled"
		p.Message = "已取消，保留已获取记录"
	case throttled:
		p.State = "partial"
		p.Message = "自助服务暂时限流，进度已保留。建议 " + time.Now().Add(limited.RetryAfter()).In(campusTime).Format("01-02 15:04:05") + " 后继续"
	case keepalive.Retryable(err):
		p.State = "partial"
		p.Message = "网络暂不可用，已保留进度"
	case errors.Is(err, errHistoryChanged):
		p.State = "paused"
		p.Message = "账号或设置已变化"
	default:
		p.State = "paused"
		p.Message = "同步暂停，请检查自助服务认证、数据格式与存储空间"
		if ipgw.BusinessHelpIDOf(err) == "CAS-CREDENTIALS-001" {
			p.Message = "统一认证拒绝，请检查账号和密码"
		}
	}
	if len(x.Policy.Months) > 0 {
		e := s.historyTx(false, func(tx *sql.Tx) error {
			result, e := tx.Exec("DELETE FROM vault.jobs WHERE a=? AND owner=?", x.ID, p.ID)
			if e != nil {
				return e
			}
			if n, _ := result.RowsAffected(); n != 1 || !p.Automatic && !throttled {
				return nil
			}
			q, e := getPolicy(tx, x.ID)
			if e != nil || q.Revision != x.Policy.Revision {
				return e
			}
			now := time.Now()
			q.Next = now.Add(time.Duration(q.Hours) * time.Hour).Unix()
			if !q.Auto {
				return nil
			}
			if p.officialAt > 0 {
				q.OfficialAt = p.officialAt
			}
			if err == nil {
				if q.Daily == 0 || localDay(time.Unix(q.Daily, 0)) != localDay(now) {
					q.Daily = now.Unix()
				}
				q.Failures = 0
			} else if keepalive.Retryable(err) {
				q.Failures++
				if throttled {
					q.Next = now.Add(max(limited.RetryAfter(), time.Minute)).Unix()
				} else {
					q.Next = now.Add(min(6*time.Hour, time.Minute*(5<<min(q.Failures-1, 7)))).Unix()
				}
			} else if !errors.Is(err, context.Canceled) {
				q.Pause = p.Message
			}
			return savePolicy(tx, x.ID, q)
		})
		if e != nil {
			p.State = "paused"
			p.Message = "保存进度失败，请检查磁盘和权限"
		}
	}
	s.publishProgress(p)
}

type coverageInfo struct {
	Page     int    `json:"page"`
	First    string `json:"first,omitempty"`
	Last     string `json:"last,omitempty"`
	Updated  int64  `json:"updated"`
	Complete bool   `json:"complete"`
	From     string `json:"from,omitempty"`
	To       string `json:"to,omitempty"`
}

func (s *Server) runHistory(ctx context.Context, x historyAccount, req historyRequest, src config.Profile, win string, p *historyProgress) error {
	b := sourceBinding(req.Profile, src)
	check := func() error { return s.checkHistory(ctx, x, req.Profile, b, *p) }
	if err := check(); err != nil {
		return err
	}
	opts := app.DashboardOptions{RequestOptions: app.RequestOptions{Profile: req.Profile, BindIP: src.Network.BindIP}, ExpectedUsername: x.User, Method: ipgw.AuthMethodPassword}
	if req.Password != "" {
		pw := req.Password
		opts.Credentials = ipgw.CredentialProviderFunc(func(context.Context, ipgw.CredentialRequest) (ipgw.Credential, error) {
			return ipgw.Credential{Password: pw}, nil
		})
	} else {
		_, file, _, _ := s.resolvedConfigPaths()
		opts.Credentials = app.ManagedCredentials(src.Credential, config.ProviderOptions{BaseDir: filepath.Dir(file), Keyring: s.opts.Keyring})
	}
	dash, err := s.opts.Gateway.OpenDashboard(ctx, opts)
	if err != nil {
		return err
	}
	defer dash.Close()
	summary, err := dash.AccountSummary(ctx)
	if err != nil {
		return err
	}
	if summary.Identity.Username != x.User || summary.ObservedAt.IsZero() {
		return errHistoryChanged
	}
	if err = check(); err != nil {
		return err
	}
	if err = s.saveRows(x.ID, x.Policy.Revision, win, []historyRow{packageRow(ctx, dash, summary)}, false); err != nil {
		return err
	}
	interval := s.history.interval
	if interval == 0 {
		interval = time.Second
	}
	wait := func() error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
			return check()
		}
	}
	// The official series has no pagination. Never request it on every page,
	// or on behalf of a profile that only authorized automatic detail sync.
	scope := req.Filter.Kind
	wantDaily := scope == "" || scope == "usage" || scope == "daily"
	if p.Automatic {
		wantDaily = officialDue(x.Policy, time.Now())
	}
	if wantDaily {
		p.Kind = "daily"
		if err = wait(); err != nil {
			return err
		}
		days, dailyErr := dash.ListDailyTraffic(ctx)
		if err = check(); err != nil {
			return err
		}
		rows := historyRows(days)
		for _, r := range rows {
			if !r.validate() {
				dailyErr = errInvalidHistory
				break
			}
		}
		if dailyErr != nil {
			p.DailyFailed = true
			var limited interface{ RetryAfter() time.Duration }
			if scope == "daily" || p.Automatic && len(x.Policy.Months) == 1 || errors.As(dailyErr, &limited) || ipgw.IsCode(dailyErr, ipgw.CodeAuthentication) {
				return dailyErr
			}
			// A changed statistics page need not block independent reports.
		} else {
			if err = s.saveRows(x.ID, x.Policy.Revision, win, rows, p.Full); err != nil {
				return err
			}
			p.officialAt = time.Now().Unix()
			p.Count += len(rows)
			p.Page = 1
			p.Updated = p.officialAt
			s.publishProgress(*p)
		}
	}
	for _, kind := range []string{"bills", "recharges", "usage"} {
		if req.Filter.Kind != "" && req.Filter.Kind != kind {
			continue
		}
		_, persist := x.Policy.Months[kind]
		if p.Automatic && (!persist || kind != "usage" && localDay(time.Unix(x.Policy.Daily, 0)) == localDay(time.Now())) {
			continue
		}
		p.Kind = kind
		p.Page = 0
		var prev coverageInfo
		if persist {
			err = s.historyTx(false, func(tx *sql.Tx) error {
				var raw string
				e := tx.QueryRow("SELECT body FROM vault.coverage WHERE a=? AND k=?", x.ID, kind).Scan(&raw)
				if errors.Is(e, sql.ErrNoRows) {
					return nil
				}
				if e != nil {
					return e
				}
				return json.Unmarshal([]byte(raw), &prev)
			})
			if err != nil {
				return err
			}
		}
		seq := usageSequence{}
		seen := make(map[string]bool)
		cursor := coverageInfo{}
		descending := true
		last := ""
		known := 0
		resume := p.Full && prev.Page > 2 && !prev.Complete
		for n := 1; ; n++ {
			if n > 1000000 {
				return errInvalidHistory
			}
			if err = wait(); err != nil {
				return err
			}
			page := ipgw.PageRequest{Page: n}
			var data any
			switch kind {
			case "bills":
				data, err = dash.ListBills(ctx, page)
			case "recharges":
				data, err = dash.ListRecharges(ctx, page)
			case "usage":
				data, err = dash.ListUsageHistory(ctx, page)
			}
			if err != nil {
				return err
			}
			if err = check(); err != nil {
				return err
			}
			rows := historyRows(data)
			fingerprint := pageHash(rows)
			if resume && n == prev.Page {
				resume = false
				if fingerprint != prev.Last {
					n = 1
					continue
				}
				cursor = prev
			}
			if resume && n == 1 && fingerprint != prev.First {
				resume = false
			}
			repeated := seen[fingerprint]
			seen[fingerprint] = true
			count := len(rows)
			if repeated {
				rows = nil
			}
			for _, r := range rows {
				if r.Date == "" || last != "" && last < r.At {
					descending = false
				}
				last = r.At
				if r.Date != "" && (cursor.From == "" || r.Date < cursor.From) {
					cursor.From = r.Date
				}
				if r.Date > cursor.To {
					cursor.To = r.Date
				}
			}
			rows = seq.merge(rows)
			if !p.Full && count == 10 && descending {
				all, err := s.allKnown(x.ID, win, rows)
				if err != nil {
					return err
				}
				if all {
					known++
				} else {
					known = 0
				}
			}
			if err = s.saveRows(x.ID, x.Policy.Revision, win, rows, p.Full); err != nil {
				return err
			}
			p.Page = n
			p.Count += len(rows)
			p.Updated = time.Now().Unix()
			s.publishProgress(*p)
			if n == 1 {
				cursor.First = fingerprint
			}
			cursor.Page = n
			cursor.Last = fingerprint
			cursor.Updated = p.Updated
			cursor.Complete = count < 10 || repeated
			if persist && cursor.From != "" {
				cursor.From = max(cursor.From, cutoff(x.Policy.Months[kind], time.Now()))
			}
			if (persist || win != "") && !resume && (p.Full || !prev.Complete && cursor.Page >= prev.Page || cursor.Complete) {
				err = s.historyTx(false, func(tx *sql.Tx) error {
					current, e := getPolicy(tx, x.ID)
					if e != nil {
						return e
					}
					if current.Revision != x.Policy.Revision {
						return errHistoryChanged
					}
					if !persist {
						_, e = tx.Exec("INSERT OR REPLACE INTO window_coverage SELECT ?,?,?,?,? WHERE NOT EXISTS(SELECT 1 FROM closed_windows WHERE win=?)", win, x.ID, kind, encoded(cursor), time.Now().Add(24*time.Hour).Unix(), win)
						return e
					}
					_, e = tx.Exec("INSERT OR REPLACE INTO vault.coverage VALUES(?,?,?)", x.ID, kind, encoded(cursor))
					return e
				})
				if err != nil {
					return err
				}
			}
			if cursor.Complete || known >= 2 || !p.Full && n >= 5 {
				break
			}
			if resume && n == 1 {
				n = prev.Page - 1
			}
		}
	}
	return nil
}
func pageHash(rows []historyRow) string {
	values := make([]string, len(rows))
	for i, r := range rows {
		r.Observed = 0
		values[i] = encoded(r)
	}
	return digest(values...)
}
func (s *Server) allKnown(a, win string, rows []historyRow) (bool, error) {
	known := true
	err := s.historyTx(false, func(tx *sql.Tx) error {
		for _, r := range rows {
			var n int
			if e := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM vault.records WHERE a=? AND k=? AND id=? UNION ALL SELECT 1 FROM staged WHERE win=? AND a=? AND k=? AND id=?)", a, r.Kind, r.Key, win, a, r.Kind, r.Key).Scan(&n); e != nil {
				return e
			}
			if n == 0 {
				known = false
				break
			}
		}
		return nil
	})
	return known, err
}
