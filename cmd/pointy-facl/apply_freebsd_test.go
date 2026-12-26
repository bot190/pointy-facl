//go:build cgo

package main

import (
	"bytes"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bot190/pointy-facl/internal/acl"
)

func TestFreeBSDACLApplyRoundTrip(t *testing.T) {
	dir := freeBSDWritableFixture(t)
	t.Run("saved file", func(t *testing.T) {
		source := filepath.Join(dir, "source-file")
		target := filepath.Join(dir, "target-file")
		freeBSDCommand(t, "sudo", "-n", "install", "-o", "root", "-g", "wheel", "-m", "644", "/dev/null", source)
		freeBSDCommand(t, "sudo", "-n", "setfacl", "-a", "0", "user:424242:r::allow,group:424242:w::deny", source)
		writeFreeBSDTestFile(t, target, nil)
		freeBSDCommand(t, "setfacl", "-a", "0", "user:424243:r::allow", target)

		document := exportFreeBSDTestACL(t, source)
		input := filepath.Join(t.TempDir(), "acl.json")
		writeFreeBSDTestFile(t, input, document)
		assertFreeBSDReplacement(t, source, target, input, nil)
	})

	t.Run("directory from stdin", func(t *testing.T) {
		source := filepath.Join(dir, "source-dir")
		target := filepath.Join(dir, "target-dir")
		for _, path := range []string{source, target} {
			if err := os.Mkdir(path, 0750); err != nil {
				t.Fatal(err)
			}
		}
		freeBSDCommand(t, "setfacl", "-a", "0", "user:424242:rx:fd:allow,group:424242:w::deny", source)
		freeBSDCommand(t, "setfacl", "-a", "0", "user:424243:r::allow", target)
		child := filepath.Join(target, "child")
		writeFreeBSDTestFile(t, child, nil)
		childACL := freeBSDCommand(t, "getfacl", "-nq", child)

		document := exportFreeBSDTestACL(t, source)
		assertFreeBSDReplacement(t, source, target, "-", bytes.NewReader(document))
		if got := freeBSDCommand(t, "getfacl", "-nq", child); got != childACL {
			t.Fatalf("apply changed an existing child's ACL:\n%s\nwant:\n%s", got, childACL)
		}
	})
}

func TestFreeBSDACLApplyFailures(t *testing.T) {
	dir := freeBSDWritableFixture(t)
	target := filepath.Join(dir, "target")
	writeFreeBSDTestFile(t, target, nil)
	dirACL := exportFreeBSDTestACL(t, dir)
	valid := exportFreeBSDTestACL(t, target)
	protected := filepath.Join(dir, "protected")
	freeBSDCommand(t, "sudo", "-n", "install", "-o", "root", "-m", "644", "/dev/null", protected)

	for _, tc := range []struct {
		name, dest, diagnostic string
		document               []byte
	}{
		{"malformed input", target, "read ACL from stdin", append(bytes.Clone(valid), '{')},
		{"incompatible file ACL", target, "replace NFSv4 ACL", dirACL},
		{"denied replacement", protected, "replace NFSv4 ACL", valid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := freeBSDCommand(t, "getfacl", "-nq", tc.dest)
			assertFreeBSDApplyFailure(t, tc.dest, tc.diagnostic, tc.document)
			if after := freeBSDCommand(t, "getfacl", "-nq", tc.dest); after != before {
				t.Fatalf("failed apply changed destination ACL:\n%s\nwant:\n%s", after, before)
			}
		})
	}

	t.Run("unsupported filesystem", func(t *testing.T) {
		mountpoint := mountFreeBSDTestFilesystem(t, false)
		path := filepath.Join(mountpoint, "plain")
		freeBSDCommand(t, "sudo", "-n", "install", "-o", strconv.Itoa(os.Getuid()), "-m", "644", "/dev/null", path)
		assertFreeBSDApplyFailure(t, path, "replace NFSv4 ACL", valid)
	})
}

func freeBSDWritableFixture(t *testing.T) string {
	t.Helper()
	mountpoint := mountFreeBSDTestFilesystem(t, true)
	dir := filepath.Join(mountpoint, "apply-fixtures")
	freeBSDCommand(t, "sudo", "-n", "install", "-d", "-o", strconv.Itoa(os.Getuid()), "-g", strconv.Itoa(os.Getgid()), "-m", "750", dir)
	// These inheritable entries also make the exported ACL of this directory
	// incompatible with a regular file.
	freeBSDCommand(t, "setfacl", "-a", "0", "user:424242:rx:fd:allow", dir)
	return dir
}

func writeFreeBSDTestFile(t *testing.T, path string, contents []byte) {
	t.Helper()
	if err := os.WriteFile(path, contents, 0644); err != nil {
		t.Fatal(err)
	}
}

func exportFreeBSDTestACL(t *testing.T, source string) []byte {
	t.Helper()
	status, stdout, stderr := runFreeBSDCLI(nil, "--format=json", source)
	if status != 0 || len(stderr) != 0 {
		t.Fatalf("export %q: exit %d, stdout %q, stderr %q", source, status, stdout, stderr)
	}
	return stdout
}

func assertFreeBSDReplacement(t *testing.T, source, target, from string, stdin io.Reader) {
	t.Helper()
	want := freeBSDCommand(t, "getfacl", "-nq", source)
	before := freeBSDCommand(t, "getfacl", "-nq", target)
	if before == want || !strings.Contains(before, "user:424243:") || strings.Contains(want, "user:424243:") {
		t.Fatalf("fixture lacks a destination-only ACL entry:\nsource:\n%s\ntarget:\n%s", want, before)
	}
	ownership := freeBSDCommand(t, "stat", "-f", "%u:%g", target)
	status, stdout, stderr := runFreeBSDCLI(stdin, "apply", "--from", from, target)
	if status != 0 || len(stdout) != 0 || len(stderr) != 0 {
		t.Fatalf("apply %q: exit %d, stdout %q, stderr %q", target, status, stdout, stderr)
	}
	if got := freeBSDCommand(t, "getfacl", "-nq", target); got != want {
		t.Fatalf("destination ACL:\n%s\nwant:\n%s", got, want)
	}
	if got := freeBSDCommand(t, "stat", "-f", "%u:%g", target); got != ownership {
		t.Fatalf("destination ownership %q; want %q", got, ownership)
	}
}

func assertFreeBSDApplyFailure(t *testing.T, target, diagnostic string, document []byte) {
	t.Helper()
	status, stdout, stderr := runFreeBSDCLI(bytes.NewReader(document), "apply", "--from", "-", target)
	if status != 1 || len(stdout) != 0 || !bytes.Contains(stderr, []byte(diagnostic)) {
		t.Fatalf("apply %q: exit %d, stdout %q, stderr %q; want diagnostic containing %q", target, status, stdout, stderr, diagnostic)
	}
	if diagnostic == "replace NFSv4 ACL" && !bytes.Contains(stderr, []byte(target)) {
		t.Fatalf("diagnostic %q does not name destination %q", stderr, target)
	}
}

func runFreeBSDCLI(stdin io.Reader, args ...string) (int, []byte, []byte) {
	var stdout, stderr bytes.Buffer
	status := run(args, stdin, &stdout, &stderr, acl.NewBackend(), user.LookupId, user.LookupGroupId)
	return status, stdout.Bytes(), stderr.Bytes()
}
