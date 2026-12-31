//go:build cgo

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/bot190/pointy-facl/internal/acl"
)

func TestFreeBSDACLInspection(t *testing.T) {
	inspect := func(path string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		status := run([]string{path}, nil, &stdout, &stderr, acl.NewBackend(), user.LookupId, user.LookupGroupId, lookupCredentials)
		return status, stdout.String(), stderr.String()
	}
	expectFailure := func(t *testing.T, path, reason string) {
		t.Helper()
		status, report, diagnostic := inspect(path)
		if status != 1 || report != "" || !strings.Contains(diagnostic, path) || !strings.Contains(diagnostic, reason) {
			t.Fatalf("inspect %q: exit %d, stdout %q, stderr %q; want exit 1 and diagnostic containing %q", path, status, report, diagnostic, reason)
		}
	}

	t.Run("unsupported filesystem", func(t *testing.T) {
		mountpoint := mountFreeBSDTestFilesystem(t, false)
		path := filepath.Join(mountpoint, "plain")
		freeBSDCommand(t, "sudo", "-n", "install", "-m", "644", "/dev/null", path)
		expectFailure(t, path, "read NFSv4 ACL")
	})

	t.Run("NFSv4 filesystem", func(t *testing.T) {
		mountpoint := mountFreeBSDTestFilesystem(t, true)
		dir := filepath.Join(mountpoint, "fixtures")
		uid := strconv.Itoa(os.Getuid())
		gid := strconv.Itoa(os.Getgid())
		freeBSDCommand(t, "sudo", "-n", "install", "-d", "-o", uid, "-g", gid, "-m", "750", dir)
		freeBSDCommand(t, "setfacl", "-a", "0", "user:"+uid+":rx:fd:allow,group:424242:w::deny", dir)
		file := filepath.Join(dir, "file")
		if err := os.WriteFile(file, nil, 0644); err != nil {
			t.Fatal(err)
		}

		ownerLine := fmt.Sprintf("Owner: %s (UID %s)", strings.TrimSpace(freeBSDCommand(t, "id", "-un")), uid)
		groupLine := fmt.Sprintf("Group: %s (GID %s)", strings.TrimSpace(freeBSDCommand(t, "id", "-gn")), gid)
		for _, path := range []string{dir, file} {
			t.Run(filepath.Base(path), func(t *testing.T) {
				beforeOwnership := freeBSDCommand(t, "stat", "-f", "%u:%g", path)
				beforeACL := freeBSDCommand(t, "getfacl", "-nq", path)
				status, report, diagnostic := inspect(path)
				if status != 0 || diagnostic != "" {
					t.Fatalf("inspect %q: exit %d, stderr %q", path, status, diagnostic)
				}
				header := ownerLine + "\n" + groupLine + "\nACL:\n"
				entries, ok := strings.CutPrefix(report, header)
				if !ok {
					t.Fatalf("report for %q has wrong ownership header: %q; want prefix %q", path, report, header)
				}
				if got, want := normalizeFreeBSDReport(entries), normalizeFreeBSDGetfacl(beforeACL); got != want {
					t.Fatalf("ordered ACL for %q:\n%s\nwant from getfacl:\n%s", path, got, want)
				}
				if after := freeBSDCommand(t, "getfacl", "-nq", path); after != beforeACL {
					t.Fatalf("inspection changed the ACL for %q:\n%s\nwant:\n%s", path, after, beforeACL)
				}
				if after := freeBSDCommand(t, "stat", "-f", "%u:%g", path); after != beforeOwnership {
					t.Fatalf("inspection changed ownership for %q: %q; want %q", path, after, beforeOwnership)
				}
			})
		}

		entries := normalizeFreeBSDGetfacl(freeBSDCommand(t, "getfacl", "-nq", dir))
		for _, pattern := range []string{"^user:" + uid + ":[^:]+:fd-----:allow$", "^group:424242:[^:]+:-------:deny$"} {
			if !regexp.MustCompile("(?m)" + pattern).MatchString(entries) {
				t.Fatalf("fixture ACL does not contain %q:\n%s", pattern, entries)
			}
		}
		expectFailure(t, filepath.Join(dir, "missing"), "no such file or directory")
		unreadable := filepath.Join(dir, "unreadable")
		freeBSDCommand(t, "sudo", "-n", "install", "-m", "000", "/dev/null", unreadable)
		expectFailure(t, unreadable, "permission denied")
	})
}

func mountFreeBSDTestFilesystem(t testing.TB, nfsv4 bool) string {
	t.Helper()
	if os.Getenv("POINTY_FACL_FREEBSD_INTEGRATION") != "1" {
		t.Skip("set POINTY_FACL_FREEBSD_INTEGRATION=1 to create a temporary UFS filesystem")
	}
	if os.Getuid() == 0 || os.Geteuid() == 0 {
		t.Fatal("run the FreeBSD integration tests as an ordinary user with noninteractive sudo")
	}
	t.Setenv("LC_ALL", "C")
	mountpoint := t.TempDir()
	device := strings.TrimSpace(freeBSDCommand(t, "sudo", "-n", "mdconfig", "-a", "-t", "swap", "-s", "64m"))
	unit, ok := strings.CutPrefix(device, "md")
	if _, err := strconv.ParseUint(unit, 10, 32); !ok || err != nil {
		t.Fatalf("mdconfig returned an unexpected device name: %q", device)
	}
	t.Cleanup(func() { cleanupFreeBSDCommand(t, "sudo", "-n", "mdconfig", "-d", "-u", unit) })

	devicePath := filepath.Join("/dev", device)
	freeBSDCommand(t, "sudo", "-n", "newfs", devicePath)
	if nfsv4 {
		freeBSDCommand(t, "sudo", "-n", "tunefs", "-N", "enable", devicePath)
	}
	freeBSDCommand(t, "sudo", "-n", "mount", "-t", "ufs", devicePath, mountpoint)
	t.Cleanup(func() { cleanupFreeBSDCommand(t, "sudo", "-n", "umount", mountpoint) })
	return mountpoint
}

func freeBSDCommand(t testing.TB, name string, args ...string) string {
	t.Helper()
	output, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %q: %v\n%s", name, args, err, output)
	}
	return string(output)
}

func cleanupFreeBSDCommand(t testing.TB, name string, args ...string) {
	t.Helper()
	if output, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Errorf("cleanup %s %q: %v\n%s", name, args, err, output)
	}
}

func normalizeFreeBSDReport(report string) string {
	lines := strings.Split(strings.TrimSuffix(report, "\n"), "\n")
	for i, line := range lines {
		entry, _, _ := strings.Cut(line, "\t")
		principal, rest, _ := strings.Cut(entry, ":")
		switch principal {
		case "OWNER@", "GROUP@", "EVERYONE@":
			entry = strings.ToLower(principal) + ":" + rest
		}
		lines[i] = entry
	}
	return strings.Join(lines, "\n")
}

func normalizeFreeBSDGetfacl(output string) string {
	var entries []string
	for _, line := range strings.Split(output, "\n") {
		if entry := strings.TrimSpace(line); entry != "" {
			entries = append(entries, entry)
		}
	}
	return strings.Join(entries, "\n")
}
