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

func freeBSDWritableFixture(t testing.TB) string {
	t.Helper()
	mountpoint := mountFreeBSDTestFilesystem(t, true)
	dir := filepath.Join(mountpoint, "apply-fixtures")
	freeBSDCommand(t, "sudo", "-n", "install", "-d", "-o", strconv.Itoa(os.Getuid()), "-g", strconv.Itoa(os.Getgid()), "-m", "750", dir)
	// These inheritable entries also make the exported ACL of this directory
	// incompatible with a regular file.
	freeBSDCommand(t, "setfacl", "-a", "0", "user:424242:rx:fd:allow", dir)
	return dir
}

func writeFreeBSDTestFile(t testing.TB, path string, contents []byte) {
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
	status := run(args, stdin, &stdout, &stderr, acl.NewBackend(), user.LookupId, user.LookupGroupId, lookupCredentials)
	return status, stdout.Bytes(), stderr.Bytes()
}

func TestFreeBSDACLApplyRecursive(t *testing.T) {
	dir := freeBSDWritableFixture(t)
	source := filepath.Join(dir, "source")
	root := filepath.Join(dir, "tree")
	nested := filepath.Join(root, "nested")
	for _, path := range []string{source, root, nested} {
		if err := os.Mkdir(path, 0750); err != nil {
			t.Fatal(err)
		}
	}
	topFile := filepath.Join(root, "top")
	nestedFile := filepath.Join(nested, "child")
	outside := filepath.Join(dir, "outside")
	for _, path := range []string{topFile, nestedFile, outside} {
		writeFreeBSDTestFile(t, path, nil)
	}
	if err := os.Symlink(outside, filepath.Join(nested, "outside-link")); err != nil {
		t.Fatal(err)
	}
	rootLink := filepath.Join(dir, "root-link")
	if err := os.Symlink(root, rootLink); err != nil {
		t.Fatal(err)
	}

	// Denying the owner search access on the directories would prevent an
	// ordinary user from reaching the files if the directories were written first.
	freeBSDCommand(t, "setfacl", "-b", source)
	freeBSDCommand(t, "setfacl", "-a", "0", "owner@:x::deny,user:424242:r:fi:allow,user:424242:r:fdnI:allow,group:424242:w:f:deny", source)
	document := exportFreeBSDTestACL(t, source)
	wantDirectory := normalizeFreeBSDGetfacl(freeBSDCommand(t, "getfacl", "-nq", source))
	dirEntries := strings.Split(wantDirectory, "\n")
	fileEntries := []string{
		"owner@:--x-----------:-------:deny",
		"user:424242:r-------------:------I:allow",
		"group:424242:-w------------:-------:deny",
	}
	wantFile := strings.Join(append(fileEntries, dirEntries[4:]...), "\n")

	protected := filepath.Join(nested, "protected")
	freeBSDCommand(t, "sudo", "-n", "install", "-o", "root", "-g", "wheel", "-m", "644", "/dev/null", protected)
	freeBSDCommand(t, "sudo", "-n", "chgrp", "wheel", nestedFile)
	unchanged := map[string]string{}
	for _, path := range []string{outside, protected} {
		unchanged[path] = freeBSDCommand(t, "getfacl", "-nq", path)
	}

	beforeRoot := freeBSDCommand(t, "getfacl", "-nq", root)
	beforeTop := freeBSDCommand(t, "getfacl", "-nq", topFile)
	for _, invalid := range []string{topFile, rootLink, rootLink + "/"} {
		status, stdout, stderr := runFreeBSDCLI(bytes.NewReader(document), "apply", "--recursive", "--from", "-", invalid)
		if status != 1 || len(stdout) != 0 || !bytes.Contains(stderr, []byte(invalid)) || !bytes.Contains(stderr, []byte("root directory")) {
			t.Fatalf("recursive apply to %q: exit %d, stdout %q, stderr %q", invalid, status, stdout, stderr)
		}
	}
	if after := freeBSDCommand(t, "getfacl", "-nq", root); after != beforeRoot {
		t.Fatalf("invalid root changed the directory ACL:\n%s\nwant:\n%s", after, beforeRoot)
	}
	if after := freeBSDCommand(t, "getfacl", "-nq", topFile); after != beforeTop {
		t.Fatalf("invalid root changed the file ACL:\n%s\nwant:\n%s", after, beforeTop)
	}

	ownership := map[string]string{}
	for _, path := range []string{root, nested, topFile, nestedFile, protected} {
		ownership[path] = freeBSDCommand(t, "stat", "-f", "%u:%g", path)
	}
	status, stdout, stderr := runFreeBSDCLI(bytes.NewReader(document), "apply", "--recursive", "--from", "-", root)
	if status != 1 || len(stdout) != 0 || !bytes.Contains(stderr, []byte(protected)) ||
		!bytes.Contains(stderr, []byte("4 successful writes, 1 failures")) {
		t.Fatalf("recursive apply: exit %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	for path, want := range map[string]string{root: wantDirectory, nested: wantDirectory, topFile: wantFile, nestedFile: wantFile} {
		got := normalizeFreeBSDGetfacl(freeBSDCommand(t, "sudo", "-n", "getfacl", "-nq", path))
		if got != want {
			t.Errorf("ACL of %q:\n%s\nwant:\n%s", path, got, want)
		}
	}
	for path, want := range ownership {
		if got := freeBSDCommand(t, "sudo", "-n", "stat", "-f", "%u:%g", path); got != want {
			t.Errorf("ownership of %q = %q, want %q", path, got, want)
		}
	}
	for path, want := range unchanged {
		if got := freeBSDCommand(t, "sudo", "-n", "getfacl", "-nq", path); got != want {
			t.Errorf("ACL of %q changed:\n%s\nwant:\n%s", path, got, want)
		}
	}
}
