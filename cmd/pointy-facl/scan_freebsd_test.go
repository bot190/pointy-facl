//go:build cgo

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFreeBSDACLScan(t *testing.T) {
	root := freeBSDWritableFixture(t)
	for _, branch := range []string{"a", "b"} {
		dir := filepath.Join(root, branch)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		writeFreeBSDTestFile(t, filepath.Join(dir, "file"), nil)
	}
	first := filepath.Join(root, "a/file")
	second := filepath.Join(root, "b/file")
	freeBSDCommand(t, "setfacl", "-a", "0", "user:424243:r::allow", first)
	freeBSDCommand(t, "setfacl", "-a", "0", "user:424244:w::deny", second)
	before := exportFreeBSDTestACL(t, second)

	status, report, diagnostic := runFreeBSDCLI(nil, "scan", "--progress", root)
	if status != 0 || len(diagnostic) != 0 {
		t.Fatalf("scan: exit %d, stdout %q, stderr %q", status, report, diagnostic)
	}
	for _, want := range []string{`Progress "a"`, `Progress "b"`, "user:424243:", "user:424244:", "other ACL", "coverage: complete"} {
		if !strings.Contains(string(report), want) {
			t.Errorf("scan report missing %q:\n%s", want, report)
		}
	}
	if after := exportFreeBSDTestACL(t, second); !bytes.Equal(before, after) {
		t.Fatalf("scan changed the ACL on %s", second)
	}
}
