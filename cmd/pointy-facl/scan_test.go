package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/bot190/pointy-facl/internal/acl"
)

func TestScanArguments(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		path   string
		status int
	}{
		{"bare", []string{"scan"}, "", 2},
		{"negative depth", []string{"scan", "--depth", "-1", "root"}, "", 2},
		{"zero cap", []string{"scan", "--max-entries-per-depth", "0", "root"}, "", 2},
		{"invalid integer", []string{"scan", "--depth", "two", "root"}, "", 2},
		{"escaped path", []string{"--", "scan"}, "scan", 0},
		{"explicit path", []string{"./scan"}, "./scan", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var path string
			backend := fakeBackend{inspect: func(_ context.Context, inspected string) (acl.Inspection, error) {
				path = inspected
				return acl.Inspection{}, nil
			}}
			if status := run(tc.args, nil, io.Discard, io.Discard, backend, nil, nil, nil); status != tc.status || path != tc.path {
				t.Fatalf("exit = %d, inspected = %q", status, path)
			}
		})
	}
}

func TestScanBoundedReport(t *testing.T) {
	base := acl.Entry{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow, Permissions: acl.ReadData}
	inherited := base
	inherited.Flags = acl.Inherited
	inspection := func(entries ...acl.Entry) *acl.Inspection {
		return &acl.Inspection{Entries: entries}
	}
	updates := []acl.ScanUpdate{
		{RelativePath: ".", Inspection: inspection(base), Descendants: acl.ScanDifferences{Owner: true, Group: true, InheritanceOnly: true, OtherACL: true}},
		{RelativePath: "b", Depth: 1, Inspection: inspection(base), Comparison: acl.ScanDifferences{Group: true}},
		{RelativePath: "b/unique", Depth: 2, Inspection: inspection(inherited), Comparison: acl.ScanDifferences{InheritanceOnly: true}},
		{RelativePath: "b/duplicate", Depth: 2, Inspection: inspection(base), Comparison: acl.ScanDifferences{Owner: true}},
		{RelativePath: "f", Depth: 1, Inspection: inspection(base, inherited)},
		{RelativePath: "e", Depth: 1, Inspection: inspection(inherited, base)},
		{RelativePath: "d", Depth: 1, Inspection: inspection()},
		{RelativePath: "c", Depth: 1, Inspection: inspection(inherited), Comparison: acl.ScanDifferences{InheritanceOnly: true}},
		{RelativePath: "a", Depth: 1, Inspection: inspection(base), Descendants: acl.ScanDifferences{OtherACL: true}},
		{RelativePath: "a/child", Depth: 2, Inspection: inspection(base), Descendants: acl.ScanDifferences{OtherACL: true}},
		{RelativePath: "a/child/deep", Depth: 3, Inspection: inspection(base, base), Comparison: acl.ScanDifferences{OtherACL: true}},
	}
	backend := fakeBackend{scan: func(_ context.Context, root string, emit func(acl.ScanUpdate)) {
		if root != "/srv/shared" {
			t.Errorf("root = %q", root)
		}
		for _, update := range updates {
			if update.Depth == 0 {
				update.Path = root
			}
			emit(update)
		}
	}}
	for _, tc := range []struct {
		name   string
		flags  []string
		labels []string
	}{
		{"defaults", nil, []string{"a", "child", "b/unique", "c", "d", "e"}},
		{"override", []string{"--depth", "3", "--max-entries-per-depth", "1"}, []string{"a", "child", "deep"}},
		{"root only", []string{"--depth", "0"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append([]string{"scan", "/srv/shared"}, tc.flags...)
			if status := run(args, nil, &stdout, &stderr, backend, nil, nil, nil); status != 0 || stderr.Len() > 0 {
				t.Fatalf("exit %d, stderr %s", status, &stderr)
			}
			var labels []string
			for line := range strings.SplitSeq(stdout.String(), "\n") {
				if _, after, ok := strings.Cut(line, "── \""); ok {
					label, _, _ := strings.Cut(after, "\"")
					labels = append(labels, label)
				}
			}
			if !reflect.DeepEqual(labels, tc.labels) {
				t.Errorf("labels %v, want %v:\n%s", labels, tc.labels, &stdout)
			}
			for _, want := range []string{`"/srv/shared" — root`, "Overall — root; descendants: owner, group, inheritance-only ACL, other ACL; coverage: complete", "Display omitted"} {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("missing %q:\n%s", want, &stdout)
				}
			}
			if tc.name == "defaults" && !strings.Contains(stdout.String(), `"a" — parent comparison: match; descendants: other ACL`) {
				t.Errorf("missing deep propagation:\n%s", &stdout)
			}
		})
	}
}

func TestScanIncomplete(t *testing.T) {
	backend := fakeBackend{scan: func(_ context.Context, root string, emit func(acl.ScanUpdate)) {
		emit(acl.ScanUpdate{RelativePath: ".", Path: root, Inspection: &acl.Inspection{}, Incomplete: true, Descendants: acl.ScanDifferences{Unknown: true}})
		emit(acl.ScanUpdate{RelativePath: "bad", Path: root + "/bad", Depth: 1, Incomplete: true,
			Comparison: acl.ScanDifferences{Unknown: true}, Err: errors.New("read failed")})
		emit(acl.ScanUpdate{RelativePath: "good", Depth: 1, Inspection: &acl.Inspection{}})
	}}
	var stdout, stderr bytes.Buffer
	status := run([]string{"scan", "root"}, nil, &stdout, &stderr, backend, nil, nil, nil)
	if status != 1 || !strings.Contains(stderr.String(), "scan coverage incomplete") {
		t.Fatalf("exit %d, stderr %s", status, &stderr)
	}
	for _, want := range []string{`"good" — parent comparison: match`, "descendants: unknown; coverage: incomplete", `Failure at "root/bad" — read failed`} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("missing %q:\n%s", want, &stdout)
		}
	}
}

func TestScanProgress(t *testing.T) {
	var live bytes.Buffer
	writer := bufio.NewWriter(&live)
	observe := true
	backend := fakeBackend{scan: func(_ context.Context, root string, emit func(acl.ScanUpdate)) {
		inspection := &acl.Inspection{}
		branch := acl.ScanUpdate{RelativePath: "a", Path: root + "/a", Depth: 1, Inspection: inspection, Pending: true}
		emit(branch)
		if observe && !strings.Contains(live.String(), `Progress "a" — parent comparison: match; descendants: no differences observed; coverage: pending`) {
			t.Fatalf("initial update not observable during scan: %q", &live)
		}
		branch.Descendants.Owner = true
		emit(branch)
		if observe && !strings.Contains(live.String(), "descendants: owner; coverage: pending") {
			t.Fatalf("descendant update not observable during scan: %q", &live)
		}
		branch.Pending = false
		emit(branch)
		emit(acl.ScanUpdate{RelativePath: ".", Path: root, Inspection: inspection, Descendants: branch.Descendants})
	}}
	if status := run([]string{"scan", "root", "--progress"}, nil, writer, io.Discard, backend, nil, nil, nil); status != 0 {
		t.Fatalf("progress exit = %d", status)
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
	_, final, found := strings.Cut(live.String(), "ACL scan\n")
	var summary bytes.Buffer
	observe = false
	if status := run([]string{"scan", "root"}, nil, &summary, io.Discard, backend, nil, nil, nil); status != 0 {
		t.Fatalf("summary exit = %d", status)
	}
	if !found || "ACL scan\n"+final != summary.String() || !strings.Contains(live.String(), "descendants: owner; coverage: complete") {
		t.Fatalf("progress output:\n%s\nsummary output:\n%s", &live, &summary)
	}
}
