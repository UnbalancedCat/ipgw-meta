package tui

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/sessionguard"
)

// The SDK controls when credentials are actually needed. Bubble Tea remains
// the sole terminal reader; a worker never reads stdin or writes a prompt.
type secretRequest struct {
	label string
	reply chan string
}
type signIn struct {
	method  ipgw.AuthMethod
	qr      ipgw.QRProvider
	managed bool
}
type authTarget struct {
	request app.RequestOptions
	profile config.Profile
}
type changeApproval struct {
	current ipgw.Status
	next    *signIn // nil means logout only
}
type authDone struct {
	status      ipgw.Status
	description string
	err         error
}

func (m *model) authTarget() authTarget { return authTarget{m.pinned(), m.profile()} }
func (m *model) checkTarget(ctx context.Context, t authTarget) error {
	if t.request.Profile != "" {
		cfg, _, err := m.store.Load()
		if err != nil || cfg.Profiles[t.request.Profile] != t.profile {
			return &ipgw.Error{Code: ipgw.CodeConfig}
		}
	}
	if !m.validRoute(ctx, t.request) {
		return &ipgw.Error{Code: ipgw.CodeConfig}
	}
	return ctx.Err()
}
func (m *model) loginMenu() {
	if m.profile().Username == "" {
		m.change(accounts)
		m.feedback("Choose a profile or temporary account.", false)
		return
	}
	providers := []ipgw.QRProvider{ipgw.QRProviderNEU, ipgw.QRProviderWeChat}
	labels := []string{"QR / NEU App", "QR / WeChat"}
	if m.profile().QRProvider == config.QRProviderWeChat {
		providers[0], providers[1] = providers[1], providers[0]
		labels[0], labels[1] = labels[1], labels[0]
	}
	m.popup = &panel{title: "LOGIN", lines: []string{m.target(), m.route(), "Choose authentication method."},
		choices: append(labels, "Gateway Key", "Password"),
		choose: func(i int) {
			if i < 2 {
				m.login(signIn{method: ipgw.AuthMethodTerminalQR, qr: providers[i]}, nil)
				return
			}
			method := ipgw.AuthMethodKey
			if i == 3 {
				method = ipgw.AuthMethodPassword
			}
			m.source(method, func(a signIn) { m.login(a, nil) })
		},
	}
}
func (m *model) source(method ipgw.AuthMethod, start func(signIn)) {
	ref := m.profile().Credential
	choices := []string{"Enter once (hidden)"}
	lines := []string{m.target(), "Method  " + string(method)}
	if ref.Provider == config.ProviderEnv || ref.Provider == config.ProviderFile {
		choices = append(choices, "Use profile ("+string(ref.Provider)+")")
		lines = append(lines, "Check that the stored value matches this method.")
	} else if ref.Provider == config.ProviderKeyring {
		lines = append(lines, "Keyring is not available in this console.")
	}
	m.popup = &panel{title: "CREDENTIAL SOURCE", lines: lines, choices: choices, choose: func(i int) { start(signIn{method: method, managed: i == 1}) }}
}
func (m *model) credentials(t authTarget, a signIn, send emit) ipgw.CredentialProvider {
	if a.managed {
		return app.ManagedCredentials(t.profile.Credential, config.ProviderOptions{BaseDir: filepath.Dir(m.store.Path)})
	}
	return ipgw.CredentialProviderFunc(func(ctx context.Context, _ ipgw.CredentialRequest) (ipgw.Credential, error) {
		ask := secretRequest{label: strings.ToUpper(string(a.method)), reply: make(chan string, 1)}
		send(ask)
		select {
		case value := <-ask.reply:
			if ctx.Err() != nil {
				return ipgw.Credential{}, ctx.Err()
			}
			return ipgw.Credential{Password: value}, nil
		case <-ctx.Done():
			return ipgw.Credential{}, ctx.Err()
		}
	})
}
func (m *model) login(a signIn, approved *ipgw.Status) {
	t := m.authTarget()
	m.start("Signing in", func(ctx context.Context, send emit) any {
		if err := m.checkTarget(ctx, t); err != nil {
			return err
		}
		opts := app.LoginOptions{RequestOptions: t.request, ExpectedUsername: t.profile.Username, Method: a.method, QRProvider: a.qr, SwitchPolicy: app.SwitchForceRefuse}
		if approved != nil {
			ctx = sessionguard.WithExpected(ctx, approved.Username, approved.OnlineIP)
			opts.SwitchPolicy = app.SwitchForceLogout
		}
		if a.method == ipgw.AuthMethodTerminalQR {
			opts.Interactions = ipgw.InteractionHandlerFunc(func(ctx context.Context, prompt ipgw.QRCodePrompt) error {
				frame, err := newQRFrame(prompt)
				if err != nil {
					return err
				}
				send(frame)
				return ctx.Err()
			})
		} else {
			opts.Credentials = m.credentials(t, a, send)
		}
		result, err := m.gateway.Login(ctx, opts)
		if approved == nil && ipgw.IsCode(err, ipgw.CodeSessionConflict) && ctx.Err() == nil {
			current, e := m.gateway.Status(ctx, t.request)
			if e != nil {
				return e
			}
			if current.Session == ipgw.SessionOnline && current.Username != t.profile.Username {
				return changeApproval{current, &a}
			}
		}
		if err != nil {
			return authDone{err: err}
		}
		if result.Status.Session != ipgw.SessionOnline || result.Status.Username != t.profile.Username ||
			result.Outcome != ipgw.LoginAlreadyOnline && result.Outcome != ipgw.LoginLoggedIn {
			return authDone{err: &ipgw.Error{Code: ipgw.CodeAuthentication}}
		}
		description := "Signed in."
		if result.Outcome == ipgw.LoginAlreadyOnline {
			description = "Already online."
		}
		return authDone{status: result.Status, description: description}
	})
	m.exclusive = true
}
func (m *model) beforeLogout() {
	t := m.authTarget()
	m.start("Checking current session", func(ctx context.Context, _ emit) any {
		if err := m.checkTarget(ctx, t); err != nil {
			return err
		}
		st, err := m.gateway.Status(ctx, t.request)
		if err != nil {
			return err
		}
		if st.Session == ipgw.SessionOffline {
			return authDone{status: st, description: "Already offline."}
		}
		return changeApproval{current: st}
	})
	m.exclusive = true
}
func (m *model) logout(approved ipgw.Status) {
	t := m.authTarget()
	m.start("Signing out", func(ctx context.Context, _ emit) any {
		if err := m.checkTarget(ctx, t); err != nil {
			return err
		}
		ctx = sessionguard.WithExpected(ctx, approved.Username, approved.OnlineIP)
		res, err := m.gateway.Logout(ctx, t.request)
		return authDone{res.Status, "Signed out.", err}
	})
	m.exclusive = true
}

func (m *model) authResult(value any) {
	switch v := value.(type) {
	case secretRequest:
		m.popup = &panel{title: v.label, lines: []string{m.target(), "Hidden input / not saved"}, input: true, hidden: true, submit: func(value string) { v.reply <- value }}
	case *qrFrame:
		m.blocks = false
		m.qr = v
	case changeApproval:
		if m.status == nil || m.status.Username != v.current.Username || m.status.OnlineIP != v.current.OnlineIP {
			m.samples = history{}
		}
		m.status = &v.current
		m.stale = false
		title := "LOG OUT CURRENT ACCOUNT?"
		lines := []string{"Online  " + m.field(v.current.Username), "IP      " + m.field(v.current.OnlineIP.String()), "Route   " + m.route()}
		if v.next != nil {
			title = "SWITCH ACCOUNT?"
			lines = append(lines, "Target  "+m.target(), "Current login will be lost even if sign-in fails.")
		}
		lines = append(lines, "This can disconnect SSH.", "当前账号将下线，可能中断 SSH 连接。")
		m.confirm(title, lines, func() {
			if v.next == nil {
				m.logout(v.current)
			} else {
				m.login(*v.next, &v.current)
			}
		})
	case authDone:
		if v.err != nil {
			m.stale = true
			m.fail(v.err)
			if ipgw.IsCode(v.err, ipgw.CodeSessionConflict) {
				m.refresh()
			}
			return
		}
		if m.status == nil || m.status.Username != v.status.Username || m.status.OnlineIP != v.status.OnlineIP {
			m.samples = history{}
		}
		m.status = &v.status
		m.stale = false
		m.next = time.Now().Add(refreshPeriod)
		m.feedback(v.description, false)
	case deviceResult:
		m.deviceResult(v)
	}
}
