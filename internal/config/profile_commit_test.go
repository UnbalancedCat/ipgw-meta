package config

import (
	"errors"
	"path/filepath"
	"testing"

	keyring "github.com/zalando/go-keyring"
)

type memoryKeyring struct {
	items     map[string]string
	deleteErr error
}

func newMemoryKeyring() *memoryKeyring {
	return &memoryKeyring{items: make(map[string]string)}
}

func (m *memoryKeyring) Get(_, user string) (string, error) {
	v, ok := m.items[user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return v, nil
}

func (m *memoryKeyring) Set(_, user, password string) error {
	m.items[user] = password
	return nil
}

func (m *memoryKeyring) Delete(_, user string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.items, user)
	return nil
}

func TestCommitProfileEditPreservesCredentialAndRotatesSafely(t *testing.T) {
	dir := t.TempDir()
	store := &Store{Path: filepath.Join(dir, "private", "config.yaml")}
	kr := newMemoryKeyring()
	opts := ProviderOptions{BaseDir: filepath.Join(dir, "private"), Keyring: kr}

	initial := Profile{
		Username:   "user-1",
		Credential: CredentialRef{Provider: ProviderKeyring, Reference: "profile-initial-ref"},
		Network:    Network{BindIP: "10.0.0.2"},
		Switch:     SwitchRefuse,
	}
	addRes, err := CommitProfileAdd(store, "campus", initial, true, "secret-1", opts)
	if err != nil {
		t.Fatalf("CommitProfileAdd failed: %v", err)
	}
	if !addRes.Default {
		t.Fatalf("expected profile to be default")
	}

	// Plain field edit must preserve existing credential reference and secret.
	editRes, err := CommitProfileEdit(store, "campus", func(p Profile) (Profile, error) {
		p.Network.BindIP = ""
		p.Switch = SwitchLogoutCurrent
		return p, nil
	}, false, false, "", opts)
	if err != nil {
		t.Fatalf("plain CommitProfileEdit failed: %v", err)
	}
	if editRes.Profile.Credential.Reference != "profile-initial-ref" {
		t.Fatalf("expected credential ref preserved, got %q", editRes.Profile.Credential.Reference)
	}
	if got := kr.items["profile-initial-ref"]; got != "secret-1" {
		t.Fatalf("expected original keyring secret untouched, got %q", got)
	}

	// Rotation provisions fresh reference and removes previous reference.
	rotRes, err := CommitProfileEdit(store, "campus", func(p Profile) (Profile, error) {
		p.Credential = CredentialRef{Provider: ProviderKeyring, Reference: "profile-rotated-ref"}
		return p, nil
	}, false, true, "secret-2", opts)
	if err != nil {
		t.Fatalf("rotated CommitProfileEdit failed: %v", err)
	}
	if rotRes.CleanupWarning != "" {
		t.Fatalf("unexpected cleanup warning: %s", rotRes.CleanupWarning)
	}
	if kr.items["profile-rotated-ref"] != "secret-2" {
		t.Fatalf("expected rotated secret stored")
	}
	if _, exists := kr.items["profile-initial-ref"]; exists {
		t.Fatalf("expected old keyring reference cleaned up")
	}

	// Rotation with failing old-item cleanup still succeeds and returns warning.
	kr.deleteErr = errors.New("backend delete failed")
	rotRes2, err := CommitProfileEdit(store, "campus", func(p Profile) (Profile, error) {
		p.Credential = CredentialRef{Provider: ProviderKeyring, Reference: "profile-rotated-ref-2"}
		return p, nil
	}, false, true, "secret-3", opts)
	if err != nil {
		t.Fatalf("second rotated CommitProfileEdit failed: %v", err)
	}
	if rotRes2.CleanupWarning == "" {
		t.Fatalf("expected cleanup warning when deleting old reference fails")
	}
}
