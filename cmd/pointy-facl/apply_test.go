package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bot190/pointy-facl/internal/acl"
)

const testACLDocument = `{"version":1,"acl_type":"nfsv4","entries":[{"principal":{"kind":"uid","id":0},"type":"deny","permissions":["write_data"],"flags":[]},{"principal":{"kind":"OWNER@"},"type":"allow","permissions":["read_data"],"flags":[]}]}`

func TestApply(t *testing.T) {
	file := filepath.Join(t.TempDir(), "acl.json")
	if err := os.WriteFile(file, []byte(testACLDocument), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, from, input string }{
		{"file", file, ""},
		{"stdin", "-", testACLDocument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var calls int
			backend := fakeBackend{replace: func(_ context.Context, path string, entries []acl.Entry) error {
				calls++
				want := []acl.Entry{
					{Principal: acl.Principal{Kind: acl.UID}, Type: acl.Deny, Permissions: acl.WriteData},
					{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow, Permissions: acl.ReadData},
				}
				if path != "destination" || !slices.Equal(entries, want) {
					t.Fatalf("replace %q with %+v; want destination and %+v", path, entries, want)
				}
				return nil
			}}
			status := run([]string{"apply", "--from", tc.from, "destination"}, strings.NewReader(tc.input), &stdout, &stderr, backend, nil, nil, nil)
			if status != 0 || stdout.Len() != 0 || stderr.Len() != 0 || calls != 1 {
				t.Fatalf("exit %d, stdout %q, stderr %q, calls %d", status, stdout.String(), stderr.String(), calls)
			}
		})
	}
}

func TestApplyFailures(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.json")
	for _, tc := range []struct {
		name       string
		args       []string
		input      string
		status     int
		diagnostic string
		replace    bool
	}{
		{"bare apply", []string{"apply"}, "", 2, "accepts 1 arg", false},
		{"missing from", []string{"apply", "target"}, "", 2, "expected an ACL input", false},
		{"invalid input", []string{"apply", "--from", "-", "target"}, testACLDocument + " {}", 1, "read ACL from stdin", false},
		{"missing file", []string{"apply", "--from", missing, "target"}, "", 1, missing, false},
		{"replacement failed", []string{"apply", "--from", "-", "target"}, testACLDocument, 1, `"target": replacement denied`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var called bool
			backend := fakeBackend{replace: func(context.Context, string, []acl.Entry) error {
				called = true
				return errors.New("replacement denied")
			}}
			status := run(tc.args, strings.NewReader(tc.input), &stdout, &stderr, backend, nil, nil, nil)
			if status != tc.status || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.diagnostic) || called != tc.replace {
				t.Fatalf("exit %d, stdout %q, stderr %q, replace called %t", status, stdout.String(), stderr.String(), called)
			}
		})
	}
}

func TestInspectPathNamedApply(t *testing.T) {
	for _, args := range [][]string{{"--", "apply"}, {"./apply"}} {
		var stdout, stderr bytes.Buffer
		backend := fakeBackend{inspect: func(_ context.Context, path string) (acl.Inspection, error) {
			if path != args[len(args)-1] {
				t.Fatalf("inspect path = %q, args = %q", path, args)
			}
			return acl.Inspection{}, errors.New("inspection failed")
		}}
		status := run(args, nil, &stdout, &stderr, backend, nil, nil, nil)
		if status != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "inspection failed") {
			t.Fatalf("args %q: exit %d, stdout %q, stderr %q", args, status, stdout.String(), stderr.String())
		}
	}
}

func TestApplyRecursive(t *testing.T) {
	inputFile := filepath.Join(t.TempDir(), "acl.json")
	if err := os.WriteFile(inputFile, []byte(testACLDocument), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, from, input string
		result            acl.TreeResult
		status            int
		diagnostics       []string
	}{
		{name: "file", from: inputFile},
		{name: "stdin", from: "-", input: testACLDocument},
		{name: "malformed stdin", from: "-", input: "{", status: 1, diagnostics: []string{"read ACL from stdin"}},
		{
			name: "partial result", from: "-", input: testACLDocument, status: 1,
			result: acl.TreeResult{Written: 3, Failures: []error{
				&os.PathError{Op: "replace", Path: "target/protected", Err: os.ErrPermission},
				&os.PathError{Op: "stat", Path: "target/gone", Err: os.ErrNotExist},
			}},
			diagnostics: []string{"3 successful writes, 2 failures", "target/protected", "target/gone"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			calls := 0
			backend := fakeBackend{replaceTree: func(_ context.Context, path string, entries []acl.Entry) acl.TreeResult {
				calls++
				want := []acl.Entry{
					{Principal: acl.Principal{Kind: acl.UID}, Type: acl.Deny, Permissions: acl.WriteData},
					{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow, Permissions: acl.ReadData},
				}
				if path != "target" || !slices.Equal(entries, want) {
					t.Fatalf("recursive apply to %q with %+v", path, entries)
				}
				return tc.result
			}}
			status := run([]string{"apply", "--recursive", "--from", tc.from, "target"}, strings.NewReader(tc.input), &stdout, &stderr, backend, nil, nil, nil)
			wantCalls := 1
			if tc.name == "malformed stdin" {
				wantCalls = 0
			}
			if status != tc.status || calls != wantCalls || stdout.Len() != 0 || (status == 0 && stderr.Len() != 0) {
				t.Fatalf("exit %d, stdout %q, stderr %q, calls %d", status, stdout.String(), stderr.String(), calls)
			}
			for _, diagnostic := range tc.diagnostics {
				if !strings.Contains(stderr.String(), diagnostic) {
					t.Errorf("stderr %q does not contain %q", stderr.String(), diagnostic)
				}
			}
		})
	}
}
