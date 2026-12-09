package webui

import (
	"errors"
	"net/http"
)

// TrayMode is the Linux desktop's local tray preference or effective behavior.
type TrayMode string

const (
	TrayModeAuto       TrayMode = "auto"
	TrayModeMainWindow TrayMode = "main_window"
	TrayModePopover    TrayMode = "popover"
)

func (mode TrayMode) valid() bool {
	return mode == TrayModeAuto || mode == TrayModeMainWindow || mode == TrayModePopover
}

type TrayModeStatus struct {
	Available bool     `json:"available"`
	Mode      TrayMode `json:"mode,omitempty"`
	Effective TrayMode `json:"effective,omitempty"`
}

// TrayModeController is provided by the Linux desktop shell.
type TrayModeController interface {
	Status() TrayModeStatus
	SetMode(mode TrayMode) (TrayModeStatus, error)
}

func (s *StateStore) DesktopTrayMode() TrayMode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	mode := s.state.DesktopTrayMode
	if !mode.valid() {
		return TrayModeAuto
	}
	return mode
}

func (s *StateStore) SetDesktopTrayMode(mode TrayMode) error {
	if !mode.valid() {
		return errors.New("invalid desktop tray mode")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	previous := s.state.DesktopTrayMode
	s.state.DesktopTrayMode = mode
	if err := s.saveLocked(); err != nil {
		s.state.DesktopTrayMode = previous
		return err
	}
	return nil
}

func (s *Server) handleDesktopTrayModeGet(w http.ResponseWriter, _ *http.Request) {
	if s.opts.TrayMode == nil {
		writeOKJSON(w, http.StatusOK, TrayModeStatus{})
		return
	}
	writeOKJSON(w, http.StatusOK, s.opts.TrayMode.Status())
}

func (s *Server) handleDesktopTrayModePut(w http.ResponseWriter, r *http.Request) {
	if s.opts.TrayMode == nil {
		writeErrorJSON(w, http.StatusBadRequest, "unsupported", "tray mode is only available in the Linux desktop app", false)
		return
	}
	var req struct {
		Mode TrayMode `json:"mode"`
	}
	if err := decodeJSONBody(r, &req); err != nil || !req.Mode.valid() {
		writeErrorJSON(w, http.StatusBadRequest, "invalid_argument", "mode must be one of: auto, main_window, popover", false)
		return
	}
	status, err := s.opts.TrayMode.SetMode(req.Mode)
	if err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, "state_error", "failed to save tray mode", false)
		return
	}
	writeOKJSON(w, http.StatusOK, status)
}
