package webui

import (
	"encoding/json"
	"sync"
	"time"
)

const (
	EventStatus        = "status"
	EventAutostart     = "autostart"
	EventPreferences   = "preferences"
	EventKeepAlive     = "keepalive"
	EventQRPrompt      = "qr_prompt"
	EventQRStatus      = "qr_status"
	EventSMSCaptcha    = "sms_captcha"
	EventSMSStatus     = "sms_status"
	EventDashboardData = "dashboard_data"
	EventActivity      = "activity"
)

// Event is a structured SSE message. Ephemeral events (like EventQRPrompt) are
// never stored in history.
type Event struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Data      any       `json:"data"`
}

// ActivityEntry is a sanitized, secret-free operational log entry compliant
// with SEC-LOG-001.
type ActivityEntry struct {
	ID        int64     `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`
	Outcome   string    `json:"outcome"`
	ErrorCode string    `json:"error_code,omitempty"`
	Message   string    `json:"message,omitempty"`
}

type EventBroker struct {
	mu           sync.RWMutex
	subscribers  map[chan Event]struct{}
	closed       bool
	activities   []ActivityEntry
	nextID       int64
	maxHistory   int
	activityHook func(ActivityEntry)
}

func NewEventBroker(maxHistory int) *EventBroker {
	if maxHistory <= 0 {
		maxHistory = 50
	}
	return &EventBroker{
		subscribers: make(map[chan Event]struct{}),
		maxHistory:  maxHistory,
	}
}

func (b *EventBroker) SetActivityHook(fn func(ActivityEntry)) {
	b.mu.Lock()
	b.activityHook = fn
	b.mu.Unlock()
}

func (b *EventBroker) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 32)
	b.mu.Lock()
	if b.closed {
		close(ch)
		b.mu.Unlock()
		return ch, func() {}
	}
	b.subscribers[ch] = struct{}{}
	b.mu.Unlock()

	cancel := func() {
		b.mu.Lock()
		if _, ok := b.subscribers[ch]; ok {
			delete(b.subscribers, ch)
			close(ch)
		}
		b.mu.Unlock()
	}
	return ch, cancel
}

// CloseAll terminates all active SSE subscriber channels immediately so
// http.Server.Shutdown does not block waiting on long-lived SSE streams.
func (b *EventBroker) CloseAll() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for ch := range b.subscribers {
		delete(b.subscribers, ch)
		close(ch)
	}
}

func (b *EventBroker) Publish(eventType string, data any) {
	ev := Event{
		Type:      eventType,
		Timestamp: time.Now().UTC(),
		Data:      data,
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.subscribers {
		select {
		case ch <- ev:
		default:
			// Slow consumer: drop event rather than blocking backend workers.
		}
	}
}

// RecordActivity appends a sanitized activity entry to the bounded ring buffer
// and broadcasts it to connected SSE subscribers.
func (b *EventBroker) RecordActivity(action, outcome, errorCode, message string) ActivityEntry {
	b.mu.Lock()
	b.nextID++
	entry := ActivityEntry{
		ID:        b.nextID,
		Timestamp: time.Now().UTC(),
		Action:    action,
		Outcome:   outcome,
		ErrorCode: errorCode,
		Message:   message,
	}
	b.activities = append(b.activities, entry)
	if len(b.activities) > b.maxHistory {
		b.activities = b.activities[len(b.activities)-b.maxHistory:]
	}
	hook := b.activityHook
	b.mu.Unlock()

	if hook != nil {
		hook(entry)
	}
	b.Publish(EventActivity, entry)
	return entry
}

func (b *EventBroker) Activities() []ActivityEntry {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]ActivityEntry, len(b.activities))
	copy(out, b.activities)
	return out
}

func marshalSSE(ev Event) ([]byte, error) {
	return json.Marshal(ev)
}
