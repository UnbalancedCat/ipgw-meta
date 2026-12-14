package webui

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

// Only these reduced points cross the persistence boundary. Proof is issued
// for the current window's successful queries and stripped before saving.
type billPoint struct {
	Key     string    `json:"key"`
	Date    string    `json:"date"`
	Bytes   int64     `json:"traffic_bytes"`
	Queried time.Time `json:"queried_at"`
	Proof   string    `json:"proof,omitempty"`
}
type billHistory struct {
	Enabled  bool        `json:"enabled"`
	Months   int         `json:"months"`
	Revision string      `json:"revision"`
	Points   []billPoint `json:"points"`
}
type trendFile struct {
	Version  int                    `json:"version"`
	Profiles map[string]billHistory `json:"profiles"`
}
type billScope struct {
	path, profile, user, key, bind string
}

var errHistoryChanged = errors.New("bill history binding or settings changed")
var errInvalidHistory = errors.New("invalid bill history")

func digest(parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		h.Write([]byte{0})
		h.Write([]byte(part))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Server) historyPath() string {
	dir, file, _, _ := s.resolvedConfigPaths()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "bill-history", "trends-"+digest(filepath.Clean(file))[:16]+".json")
}
func (s *Server) billScope(profile string) (billScope, error) {
	cfg, _, err := s.opts.Store.Load()
	if err != nil {
		return billScope{}, err
	}
	p, name, err := cfg.Profile(profile)
	if err != nil {
		return billScope{}, err
	}
	path := s.historyPath()
	return billScope{path, name, p.Username, digest(path, name, p.Username), p.Network.BindIP}, nil
}
func validRetention(n int) bool { return n == 3 || n == 6 || n == 12 || n == 24 }

var campusTime = time.FixedZone("UTC+8", 8*60*60)

// Keep campus calendar months, including the current month. Unknown
// source date formats stay in the online table without entering the series.
func billMonth(date string) (int, bool) {
	for _, layout := range []string{"2006-01", "2006-01-02", "2006-01-02 15:04", "2006-01-02 15:04:05", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, date, campusTime); err == nil {
			t = t.In(campusTime)
			return t.Year()*12 + int(t.Month()), true
		}
	}
	return 0, false
}
func (h *billHistory) merge(add []billPoint, now time.Time) {
	now = now.In(campusTime)
	current := now.Year()*12 + int(now.Month())
	points := make([]billPoint, 0, len(h.Points)+len(add))
	index := make(map[string]int)
	for _, list := range [][]billPoint{h.Points, add} {
		for _, p := range list {
			month, ok := billMonth(p.Date)
			if !ok || month > current || month <= current-h.Months || p.Bytes < 0 || !h.Enabled {
				continue
			}
			p.Proof = ""
			if i, exists := index[p.Key]; exists {
				if !points[i].Queried.After(p.Queried) {
					points[i] = p
				}
			} else {
				index[p.Key] = len(points)
				points = append(points, p)
			}
		}
	}
	h.Points = points
}

// Bind a reduced observation to this service, account and settings generation.
// An old browser tab cannot seed a new history after a clear or a rebind.
func (s *Server) observationProof(scope billScope, rev string, p billPoint) string {
	p.Proof = ""
	data, _ := json.Marshal(p)
	mac := hmac.New(sha256.New, []byte(s.trendKey))
	mac.Write([]byte(scope.key + ":" + rev + ":"))
	mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil))
}
func (s *Server) observedBills(scope billScope, rev string, records []ipgw.BillRecord, now time.Time) []billPoint {
	points := make([]billPoint, 0, len(records))
	for _, r := range records {
		if _, ok := billMonth(r.Date); !ok || r.TrafficBytes < 0 {
			continue
		}
		p := billPoint{Key: digest(scope.key, r.ID, r.Date), Date: r.Date, Bytes: r.TrafficBytes, Queried: now.UTC()}
		p.Proof = s.observationProof(scope, rev, p)
		points = append(points, p)
	}
	return points
}

func emptyHistory(key string) billHistory {
	return billHistory{Months: 12, Revision: digest(key, "initial"), Points: []billPoint{}}
}

// Always reload under the interprocess lock. No dashboard calls are made
// inside the transaction. Reconcile out-of-band profile changes on access.
func (s *Server) updateHistory(scope billScope, edit func(*billHistory) error) (billHistory, error) {
	result := emptyHistory(scope.key)
	path := s.historyPath()
	if path == "" {
		if edit != nil {
			return result, errInvalidHistory
		}
		return result, nil
	}
	if edit == nil {
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			return result, nil
		}
	}
	err := config.UpdatePrivateCache(path, func(data []byte) ([]byte, error) {
		file := trendFile{Version: 1, Profiles: make(map[string]billHistory)}
		if data != nil {
			dec := json.NewDecoder(bytes.NewReader(data))
			dec.DisallowUnknownFields()
			if !json.Valid(data) || dec.Decode(&file) != nil || file.Version != 1 || file.Profiles == nil {
				return nil, errInvalidHistory
			}
		}
		cfg, _, err := s.opts.Store.Load()
		if err != nil {
			return nil, err
		}
		valid := make(map[string]bool)
		for name, p := range cfg.Profiles {
			valid[digest(path, name, p.Username)] = true
		}
		now := time.Now()
		dirty := false
		for key, h := range file.Profiles {
			if !valid[key] {
				delete(file.Profiles, key)
				dirty = true
				continue
			}
			if !validRetention(h.Months) || h.Revision == "" {
				return nil, errInvalidHistory
			}
			n := len(h.Points)
			h.merge(nil, now)
			if len(h.Points) != n {
				dirty = true
			}
			file.Profiles[key] = h
		}
		if scope.key != "" {
			if !valid[scope.key] {
				return nil, errHistoryChanged
			}
			if h, ok := file.Profiles[scope.key]; ok {
				result = h
			}
			if edit != nil {
				if err := edit(&result); err != nil {
					return nil, err
				}
				result.merge(nil, now)
				file.Profiles[scope.key] = result
				dirty = true
			}
		}
		if !dirty {
			return nil, nil
		}
		return json.Marshal(file)
	})
	return result, err
}

func (s *Server) pruneBillHistory() {
	if _, err := s.updateHistory(billScope{}, nil); err != nil {
		s.logger.Log(LogWarn, "webui", "无法清理本地结算趋势，请检查存储目录")
	}
}

func (s *Server) handleBillHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	scope, err := s.billScope(strings.TrimSpace(r.URL.Query().Get("profile")))
	if err != nil {
		writeErrorJSON(w, 400, "config", "请先选择有效的账号配置", false)
		return
	}
	var edit func(*billHistory) error
	switch r.Method {
	case http.MethodPut:
		var req struct {
			Enabled  *bool       `json:"enabled"`
			Months   int         `json:"months"`
			Revision string      `json:"revision"`
			Include  []billPoint `json:"include,omitempty"`
		}
		if decodeJSONBody(r, &req) != nil || req.Enabled == nil || !validRetention(req.Months) || req.Revision == "" {
			writeErrorJSON(w, 400, "invalid_argument", "请选择有效的保存设置", false)
			return
		}
		edit = func(h *billHistory) error {
			if h.Revision != req.Revision {
				return errHistoryChanged
			}
			for _, p := range req.Include {
				if !hmac.Equal([]byte(p.Proof), []byte(s.observationProof(scope, h.Revision, p))) {
					return errHistoryChanged
				}
			}
			h.Enabled, h.Months, h.Revision = *req.Enabled, req.Months, rand.Text()
			h.merge(req.Include, time.Now())
			return nil
		}
	case http.MethodDelete:
		edit = func(h *billHistory) error {
			if r.URL.Query().Get("revision") != h.Revision {
				return errHistoryChanged
			}
			h.Points = nil
			h.Revision = rand.Text()
			return nil
		}
	}
	h, err := s.updateHistory(scope, edit)
	if errors.Is(err, errHistoryChanged) {
		writeErrorJSON(w, 409, "config", "账号或保存设置已变化，请重新读取历史设置", false)
		return
	}
	if err != nil {
		writeErrorJSON(w, 500, "state_error", "无法读写本地趋势，请检查历史文件或目录权限", false)
		return
	}
	writeOKJSON(w, 200, h)
}
