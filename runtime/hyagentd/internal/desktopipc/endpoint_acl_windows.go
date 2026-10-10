//go:build windows

package desktopipc

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// endpointUserSID is the actual OS principal, never a caller-provided string.
func endpointUserSID() (string, error) {
	tokenUser, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	sid := tokenUser.User.Sid.String()
	if sid == "" {
		return "", fmt.Errorf("empty Windows user SID")
	}
	return sid, nil
}

// secureEndpointPath replaces inherited/ambient permissions with a protected
// DACL granting full access ONLY to the current Windows user and LocalSystem.
// It must run on the directory before creating the endpoint, and on the empty
// newly-created file before the bearer secret is written.
func secureEndpointPath(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() != directory {
		return fmt.Errorf("endpoint ACL target is a link or has the wrong object kind: %s", path)
	}
	userSID, err := endpointUserSID()
	if err != nil {
		return err
	}
	descriptor, err := windows.SecurityDescriptorFromString(
		"D:P(A;;FA;;;" + userSID + ")(A;;FA;;;SY)")
	if err != nil {
		return fmt.Errorf("constructing a protected endpoint DACL: %w", err)
	}
	acl, _, err := descriptor.DACL()
	if err != nil || acl == nil {
		return fmt.Errorf("constructing a non-null endpoint DACL: %v", err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, acl, nil); err != nil {
		return fmt.Errorf("applying protected endpoint DACL: %w", err)
	}
	return verifyEndpointPath(path, directory)
}

// verifyEndpointPath independently reads back the DACL. A nil DACL, inherited
// grants, Everyone/Users/Authenticated Users or any unknown ACE fail closed.
func verifyEndpointPath(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() != directory {
		return fmt.Errorf("endpoint ACL target is a link or has the wrong object kind: %s", path)
	}
	userSID, err := endpointUserSID()
	if err != nil {
		return err
	}
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION)
	if err != nil || descriptor == nil {
		return fmt.Errorf("reading endpoint DACL: %v", err)
	}
	control, _, err := descriptor.Control()
	if err != nil || control&windows.SE_DACL_PROTECTED == 0 {
		return fmt.Errorf("endpoint DACL must be protected from inheritance: %v", err)
	}
	acl, _, err := descriptor.DACL()
	if err != nil || acl == nil || acl.AceCount != 2 {
		return fmt.Errorf("endpoint DACL must contain exactly two explicit grants: %v", err)
	}
	grants := map[string]bool{}
	for index := uint32(0); index < uint32(acl.AceCount); index++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, index, &ace); err != nil || ace == nil {
			return fmt.Errorf("reading endpoint access rule %d: %v", index, err)
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			return fmt.Errorf("unexpected endpoint ACE type %d", ace.Header.AceType)
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart)).String()
		if (sid != userSID && sid != "S-1-5-18") || grants[sid] {
			return fmt.Errorf("endpoint DACL grants access to unexpected principal %q", sid)
		}
		grants[sid] = true
	}
	if !grants[userSID] || !grants["S-1-5-18"] {
		return fmt.Errorf("endpoint DACL omits the Windows owner or LocalSystem")
	}
	return nil
}
