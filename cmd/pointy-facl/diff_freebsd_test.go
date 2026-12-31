//go:build cgo

package main

import (
	"bytes"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestFreeBSDACLDiff(t *testing.T) {
	dir := freeBSDWritableFixture(t)
	left := filepath.Join(dir, "team-a")
	right := filepath.Join(dir, "team-b")
	writeFreeBSDTestFile(t, left, nil)
	writeFreeBSDTestFile(t, right, nil)
	freeBSDCommand(t, "setfacl", "-a", "0", "user:424243:r::allow,user:424244:w::deny", left)
	freeBSDCommand(t, "setfacl", "-a", "0", "user:424244:w::deny,user:424243:r::allow", right)

	beforeLeft := exportFreeBSDTestACL(t, left)
	beforeRight := exportFreeBSDTestACL(t, right)
	status, report, diagnostic := runFreeBSDCLI(nil, "diff", left, right)
	if status != 1 || len(diagnostic) != 0 {
		t.Fatalf("diff reordered ACLs: exit %d, stdout %q, stderr %q", status, report, diagnostic)
	}
	for _, want := range []string{"Owner: same", "Group: same", "ACL: differs", "- 1 user:424243:", "+ 2 user:424243:"} {
		if !strings.Contains(string(report), want) {
			t.Errorf("reordered report missing %q:\n%s", want, report)
		}
	}
	if got := exportFreeBSDTestACL(t, left); !bytes.Equal(got, beforeLeft) {
		t.Errorf("diff changed left inspection from %s to %s", beforeLeft, got)
	}
	if got := exportFreeBSDTestACL(t, right); !bytes.Equal(got, beforeRight) {
		t.Errorf("diff changed right inspection from %s to %s", beforeRight, got)
	}

	status, _, diagnostic = runFreeBSDCLI(bytes.NewReader(beforeLeft), "apply", "--from", "-", right)
	if status != 0 {
		t.Fatalf("set equal ACL: exit %d, stderr %q", status, diagnostic)
	}
	status, report, diagnostic = runFreeBSDCLI(nil, "diff", left, right)
	if status != 0 || len(diagnostic) != 0 || !strings.Contains(string(report), "ACL: same") {
		t.Fatalf("diff equal ACLs: exit %d, stdout %q, stderr %q", status, report, diagnostic)
	}

	uid, err := strconv.Atoi(strings.TrimSpace(freeBSDCommand(t, "id", "-u")))
	if err != nil {
		t.Fatal(err)
	}
	newOwner := strconv.Itoa(uid + 1)
	freeBSDCommand(t, "sudo", "-n", "chown", newOwner, right)
	status, report, diagnostic = runFreeBSDCLI(nil, "diff", left, right)
	if status != 1 || len(diagnostic) != 0 || !strings.Contains(string(report), " -> ") ||
		!strings.Contains(string(report), "UID "+newOwner) || !strings.Contains(string(report), "ACL: same") {
		t.Fatalf("diff ownership only: exit %d, stdout %q, stderr %q", status, report, diagnostic)
	}
}
