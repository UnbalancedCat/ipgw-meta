package updater

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsWritableProbe(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "ipgw.exe")
	if err := checkWritable(nil, exe); err != nil {
		t.Fatalf("writable directory rejected: %v", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("writable directory after probe: %d entries, error %v", len(entries), err)
	}

	// Only change the ACL of our temporary directory. Allow creating files
	// but deny DELETE_CHILD on the directory and DELETE on inherited files.
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	sid := user.User.Sid.String()
	setACL := func(deny string) {
		t.Helper()
		sd, err := windows.SecurityDescriptorFromString("D:P" + deny + "(A;OICI;FA;;;" + sid + ")")
		if err != nil {
			t.Fatal(err)
		}
		acl, _, err := sd.DACL()
		if err != nil {
			t.Fatal(err)
		}
		if err := windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
			nil, nil, acl, nil); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { setACL("") })
	setACL("(D;;0x40;;;" + sid + ")(D;OIIO;SD;;;" + sid + ")")
	if err := os.WriteFile(exe, []byte("original"), 0o600); err != nil {
		t.Fatalf("fixture must allow creation: %v", err)
	}
	if err := os.Remove(exe); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("fixture must deny deletion, got %v", err)
	}

	var denied *NotWritableError
	if err := checkWritable(nil, exe); !errors.As(err, &denied) ||
		denied.Target != TargetProgramDir || denied.Dir != dir {
		t.Errorf("create-only directory must be rejected, got %v", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 || entries[0].Name() != "ipgw.exe" {
		t.Errorf("expected only the original file after probe, got %d entries, error %v", len(entries), err)
	}
}
