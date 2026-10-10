//go:build windows

package desktopipc

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// TestWindowsEndpointDACLIsActuallyPrivate proves the real ACL on disk, not
// just the POSIX-style os.FileMode reported on Windows.
func TestWindowsEndpointDACLIsActuallyPrivate(t *testing.T) {
	workspace := t.TempDir()
	endpoint := Endpoint{ProtocolVersion: ProtocolVersion, WorkspaceID: "ws-acl-test",
		RuntimeInstanceID: "rt-acl-test", SessionToken: "secret-not-for-other-users",
		PID: os.Getpid(), Port: 13001}
	path, err := WriteEndpoint(workspace, endpoint)
	if err != nil {
		t.Fatalf("publish bearer only into private Windows DACL: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(path) })
	if err := verifyEndpointPath(filepath.Dir(path), true); err != nil {
		t.Fatalf("runtime directory DACL not private: %v", err)
	}
	if err := verifyEndpointPath(path, false); err != nil {
		t.Fatalf("endpoint file DACL not private: %v", err)
	}
	if _, err := ReadEndpoint(workspace); err != nil {
		t.Fatalf("correctly protected endpoint must be readable by the owner: %v", err)
	}

	// A hostile alteration that gives Everyone read/full access is detected
	// before the client reads or trusts the bearer token.
	broad, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;WD)")
	if err != nil {
		t.Fatalf("construct broad test DACL: %v", err)
	}
	acl, _, err := broad.DACL()
	if err != nil {
		t.Fatalf("read broad test DACL: %v", err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, acl, nil); err != nil {
		t.Fatalf("apply deliberate hostile Everyone DACL in private test directory: %v", err)
	}
	if _, err := ReadEndpoint(workspace); err == nil {
		t.Fatal("runtime must fail closed when token file DACL is not user/SYSTEM-only")
	}
}
