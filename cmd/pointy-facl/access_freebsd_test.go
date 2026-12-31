//go:build cgo

package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestFreeBSDACLAccessPreview(t *testing.T) {
	dir := freeBSDWritableFixture(t)
	source := filepath.Join(dir, "source")
	target := filepath.Join(dir, "target")
	username := strings.TrimSpace(freeBSDCommand(t, "id", "-un"))
	gid := strings.TrimSpace(freeBSDCommand(t, "id", "-g"))

	writeFreeBSDTestFile(t, source, []byte("source"))
	writeFreeBSDTestFile(t, target, []byte("target"))
	freeBSDCommand(t, "setfacl", "-a", "0", "group:"+gid+":x::deny,group:"+gid+":p::allow", source)
	freeBSDCommand(t, "setfacl", "-a", "0", "group:"+gid+":x::allow,group:"+gid+":p::deny", target)
	export := exportFreeBSDTestACL(t, source)
	before := exportFreeBSDTestACL(t, target)

	status, preview, diagnostic := runFreeBSDCLI(bytes.NewReader(export), "access", "--user", username, "--from", "-", target)
	if status != 0 || len(diagnostic) != 0 {
		t.Fatalf("preview: exit %d, stderr %q", status, diagnostic)
	}
	for _, want := range []string{"allowed (entry 1, gid " + gid + ")", "Gained: append_data", "Lost: execute"} {
		if !strings.Contains(string(preview), want) {
			t.Errorf("preview missing %q:\n%s", want, preview)
		}
	}
	if after := exportFreeBSDTestACL(t, target); !bytes.Equal(before, after) {
		t.Fatalf("preview changed the live ACL:\nbefore: %s\nafter: %s", before, after)
	}

	status, _, diagnostic = runFreeBSDCLI(bytes.NewReader(export), "apply", "--from", "-", target)
	if status != 0 || len(diagnostic) != 0 {
		t.Fatalf("apply: exit %d, stderr %q", status, diagnostic)
	}
	status, report, diagnostic := runFreeBSDCLI(nil, "access", "--user", username, target)
	if status != 0 || len(diagnostic) != 0 {
		t.Fatalf("access after apply: exit %d, stderr %q", status, diagnostic)
	}

	columns := regexp.MustCompile(" {2,}")
	for _, permission := range permissionTokens {
		want := accessReportRow(t, preview, permission, columns, 3)
		got := accessReportRow(t, report, permission, columns, 2)
		if got[1] != want[2] {
			t.Errorf("%s after apply = %q, projected %q", permission, got[1], want[2])
		}
	}
}

func accessReportRow(t *testing.T, report []byte, permission string, columns *regexp.Regexp, count int) []string {
	t.Helper()
	for _, line := range strings.Split(string(report), "\n") {
		if strings.HasPrefix(line, permission+" ") {
			fields := columns.Split(line, -1)
			if len(fields) != count {
				t.Fatalf("wrong number of columns in %q", line)
			}
			return fields
		}
	}
	t.Fatalf("%s missing from report:\n%s", permission, report)
	return nil
}
