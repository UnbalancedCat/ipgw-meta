package webui

import (
	"context"
	"errors"
	"sync"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
)

type QRLoginState string

const (
	QRStateIdle        QRLoginState = "idle"
	QRStateStarting    QRLoginState = "starting"
	QRStateWaitingScan QRLoginState = "waiting_scan"
	QRStateSucceeded   QRLoginState = "succeeded"
	QRStateFailed      QRLoginState = "failed"
	QRStateCanceled    QRLoginState = "canceled"
)

// QRLoginStatus contains only redacted state metadata; it NEVER includes
// the ephemeral QR payload (SEC-SECRET-001).
type QRLoginStatus struct {
	State     QRLoginState `json:"state"`
	Provider  string       `json:"provider,omitempty"`
	Outcome   string       `json:"outcome,omitempty"`
	ExpiresAt *time.Time   `json:"expires_at,omitempty"`
	ErrorCode string       `json:"error_code,omitempty"`
	Message   string       `json:"message,omitempty"`
}

// qrPromptWire is sent ONLY as a transient SSE event to the active client and
// is never logged, persisted, or stored in memory history.
type qrPromptWire struct {
	Provider       string    `json:"provider,omitempty"`
	Payload        string    `json:"payload"`
	ExpiresAt      time.Time `json:"expires_at"`
	PollIntervalMs int64     `json:"poll_interval_ms"`
}

const qrStartCooldown = 3 * time.Second

type QRLoginCoordinator struct {
	gateway Gateway
	broker  *EventBroker

	mu          sync.Mutex
	status      QRLoginStatus
	lastPrompt  *qrPromptWire // transient in-memory cache for unexpired reuse only; never logged/serialized in Status
	activeKey   string
	lastStartAt time.Time
	cancel      context.CancelFunc
	active      bool
}

func NewQRLoginCoordinator(gateway Gateway, broker *EventBroker) *QRLoginCoordinator {
	return &QRLoginCoordinator{
		gateway: gateway,
		broker:  broker,
		status:  QRLoginStatus{State: QRStateIdle},
	}
}

func (q *QRLoginCoordinator) Status() QRLoginStatus {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.status
}

func qrSessionKey(kind string, provider ipgw.QRProvider, profile, expectedUser, bindIP string) string {
	return kind + "|" + string(provider) + "|" + profile + "|" + expectedUser + "|" + bindIP
}

func (q *QRLoginCoordinator) Start(parentCtx context.Context, opts app.LoginOptions) (QRLoginStatus, error) {
	return q.StartWithOptions(parentCtx, opts, false)
}

func (q *QRLoginCoordinator) StartWithOptions(parentCtx context.Context, opts app.LoginOptions, forceRefresh bool) (QRLoginStatus, error) {
	provider := opts.QRProvider
	if provider == "" {
		provider = ipgw.QRProviderNEU
	}
	key := qrSessionKey("login", provider, opts.Profile, opts.ExpectedUsername, opts.BindIP)
	now := time.Now()

	q.mu.Lock()
	// Reuse unexpired active QR challenge for identical parameters unless forceRefresh is requested.
	if !forceRefresh && q.active && q.activeKey == key && q.status.State == QRStateWaitingScan && q.lastPrompt != nil && now.Before(q.lastPrompt.ExpiresAt.Add(-5*time.Second)) {
		st := q.status
		promptCopy := *q.lastPrompt
		q.mu.Unlock()
		q.broker.Publish(EventQRStatus, st)
		q.broker.Publish(EventQRPrompt, promptCopy)
		return st, nil
	}

	// Cooldown guard to avoid spamming NEU CAS QR creation endpoints.
	if !q.lastStartAt.IsZero() && now.Sub(q.lastStartAt) < qrStartCooldown && q.status.State != QRStateIdle && q.status.State != QRStateSucceeded && q.status.State != QRStateFailed && q.status.State != QRStateCanceled {
		st := q.status
		var promptCopy *qrPromptWire
		if q.lastPrompt != nil && now.Before(q.lastPrompt.ExpiresAt) {
			cp := *q.lastPrompt
			promptCopy = &cp
		}
		q.mu.Unlock()
		if promptCopy != nil {
			q.broker.Publish(EventQRPrompt, *promptCopy)
		}
		return st, nil
	}

	if q.active && q.cancel != nil {
		q.cancel()
	}
	runCtx, cancel := context.WithTimeout(parentCtx, 3*time.Minute)
	q.cancel = cancel
	q.active = true
	q.activeKey = key
	q.lastPrompt = nil
	q.lastStartAt = now
	q.status = QRLoginStatus{
		State:    QRStateStarting,
		Provider: string(provider),
		Message:  "正在获取登录二维码…",
	}
	snap := q.status
	q.mu.Unlock()

	q.broker.Publish(EventQRStatus, snap)

	opts.Method = ipgw.AuthMethodTerminalQR
	opts.QRProvider = provider
	opts.Interactions = ipgw.InteractionHandlerFunc(func(ctx context.Context, prompt ipgw.QRCodePrompt) error {
		exp := prompt.ExpiresAt
		p := prompt.Provider
		if p == "" {
			p = provider
		}
		scanHint := "请使用「智慧东大」App 扫码确认"
		if p == ipgw.QRProviderWeChat {
			scanHint = "请使用微信或企业微信扫码确认"
		}
		wire := qrPromptWire{
			Provider:       string(p),
			Payload:        prompt.Payload,
			ExpiresAt:      prompt.ExpiresAt,
			PollIntervalMs: prompt.PollInterval.Milliseconds(),
		}
		q.mu.Lock()
		q.lastPrompt = &wire
		q.status = QRLoginStatus{
			State:     QRStateWaitingScan,
			Provider:  string(p),
			ExpiresAt: &exp,
			Message:   scanHint,
		}
		st := q.status
		q.mu.Unlock()

		q.broker.Publish(EventQRStatus, st)
		// Ephemeral broadcast only: never recorded in Activity history or logs.
		q.broker.Publish(EventQRPrompt, wire)
		return nil
	})

	go func() {
		defer cancel()
		res, err := q.gateway.Login(runCtx, opts)

		q.mu.Lock()
		// Ignore stale completion if a newer session superseded this one.
		if q.activeKey != key {
			q.mu.Unlock()
			return
		}
		q.active = false
		q.cancel = nil
		q.lastPrompt = nil
		q.activeKey = ""
		if err != nil {
			if errors.Is(err, context.Canceled) {
				q.status = QRLoginStatus{
					State:   QRStateCanceled,
					Message: "QR login canceled",
				}
			} else {
				code, msg := classifyError(err)
				q.status = QRLoginStatus{
					State:     QRStateFailed,
					ErrorCode: code,
					Message:   msg,
				}
			}
			st := q.status
			q.mu.Unlock()
			q.broker.Publish(EventQRStatus, st)
			q.broker.RecordActivity("login_qr", string(st.State), st.ErrorCode, st.Message)
			return
		}

		msg := "扫码登录成功"
		actMsg := "QR login succeeded"
		if res.Outcome == ipgw.LoginAlreadyOnline {
			msg = "目标账号已在线，无需重复扫码"
			actMsg = "account already online (no QR scan needed)"
		}
		q.status = QRLoginStatus{
			State:   QRStateSucceeded,
			Outcome: string(res.Outcome),
			Message: msg,
		}
		st := q.status
		q.mu.Unlock()

		q.broker.Publish(EventStatus, res.Status)
		q.broker.Publish(EventQRStatus, st)
		q.broker.RecordActivity("login_qr", string(res.Outcome), "", actMsg)
	}()

	return snap, nil
}

func (q *QRLoginCoordinator) Cancel() QRLoginStatus {
	q.mu.Lock()
	if q.cancel != nil {
		q.cancel()
		q.cancel = nil
	}
	q.active = false
	q.lastPrompt = nil
	q.activeKey = ""
	q.status = QRLoginStatus{
		State:   QRStateCanceled,
		Message: "QR login canceled by user",
	}
	snap := q.status
	q.mu.Unlock()

	q.broker.Publish(EventQRStatus, snap)
	return snap
}

// StartDashboardFetch authenticates to the campus self-service dashboard via
// QR code (ideal for Gateway Key users who do not store a CAS password), loads
// AccountSummary and OnlineSessions in that single session, and broadcasts the
// result via EventDashboardData.
func (q *QRLoginCoordinator) StartDashboardFetch(parentCtx context.Context, opts app.DashboardOptions) (QRLoginStatus, error) {
	q.mu.Lock()
	if q.active && q.cancel != nil {
		q.cancel()
	}
	runCtx, cancel := context.WithTimeout(parentCtx, 3*time.Minute)
	q.cancel = cancel
	q.active = true
	provider := opts.QRProvider
	if provider == "" {
		provider = ipgw.QRProviderNEU
	}
	q.status = QRLoginStatus{
		State:    QRStateStarting,
		Provider: string(provider),
		Message:  "正在初始化自助服务扫码认证…",
	}
	snap := q.status
	q.mu.Unlock()

	q.broker.Publish(EventQRStatus, snap)

	opts.Method = ipgw.AuthMethodTerminalQR
	opts.QRProvider = provider
	opts.Interactions = ipgw.InteractionHandlerFunc(func(ctx context.Context, prompt ipgw.QRCodePrompt) error {
		exp := prompt.ExpiresAt
		p := prompt.Provider
		if p == "" {
			p = provider
		}
		scanHint := "请使用「智慧东大」App 扫码拉取自助服务"
		if p == ipgw.QRProviderWeChat {
			scanHint = "请使用微信或企业微信扫码拉取自助服务"
		}
		q.mu.Lock()
		q.status = QRLoginStatus{
			State:     QRStateWaitingScan,
			Provider:  string(p),
			ExpiresAt: &exp,
			Message:   scanHint,
		}
		st := q.status
		q.mu.Unlock()

		q.broker.Publish(EventQRStatus, st)
		q.broker.Publish(EventQRPrompt, qrPromptWire{
			Provider:       string(p),
			Payload:        prompt.Payload,
			ExpiresAt:      prompt.ExpiresAt,
			PollIntervalMs: prompt.PollInterval.Milliseconds(),
		})
		return nil
	})

	go func() {
		defer cancel()
		dash, err := q.gateway.OpenDashboard(runCtx, opts)
		if err != nil {
			q.finishDashboardErr(err)
			return
		}
		defer dash.Close()

		summary, sumErr := dash.AccountSummary(runCtx)
		sessions, sessErr := dash.ListSessions(runCtx)
		if sumErr != nil && sessErr != nil {
			q.finishDashboardErr(sumErr)
			return
		}

		payload := map[string]any{}
		if sumErr == nil {
			payload["summary"] = summary
		}
		if sessErr == nil {
			payload["sessions"] = sessions
		}

		q.mu.Lock()
		q.active = false
		q.cancel = nil
		q.status = QRLoginStatus{
			State:   QRStateSucceeded,
			Outcome: "dashboard_fetched",
			Message: "已通过扫码拉取自助服务数据",
		}
		st := q.status
		q.mu.Unlock()

		q.broker.Publish(EventDashboardData, payload)
		q.broker.Publish(EventQRStatus, st)
		q.broker.RecordActivity("dashboard_qr", "ok", "", "fetched self-service data via QR")
	}()

	return snap, nil
}

func (q *QRLoginCoordinator) finishDashboardErr(err error) {
	q.mu.Lock()
	q.active = false
	q.cancel = nil
	if errors.Is(err, context.Canceled) {
		q.status = QRLoginStatus{
			State:   QRStateCanceled,
			Message: "自助服务扫码已取消",
		}
	} else {
		code, msg := classifyError(err)
		q.status = QRLoginStatus{
			State:     QRStateFailed,
			ErrorCode: code,
			Message:   msg,
		}
	}
	st := q.status
	q.mu.Unlock()
	q.broker.Publish(EventQRStatus, st)
	q.broker.RecordActivity("dashboard_qr", string(st.State), st.ErrorCode, st.Message)
}
