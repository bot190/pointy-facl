package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/user"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bot190/pointy-facl/internal/acl"
	"github.com/spf13/cobra"
)

func newScanCommand(scan func(context.Context, string, func(acl.ScanUpdate)), lookupUser func(string) (*user.User, error), lookupGroup func(string) (*user.Group, error), stdout io.Writer) *cobra.Command {
	var depth, maxEntries int
	var progress bool
	command := &cobra.Command{
		Use:     "scan ROOT",
		Short:   "Scan a FreeBSD directory tree for ownership and ordered NFSv4 ACL differences.",
		Long:    "Compare each regular file and directory with its immediate parent. Display limits apply to the final report. Exit 0 on complete coverage or 1 on an incomplete scan.",
		Example: "  pointy-facl scan /srv/shared\n  pointy-facl scan --progress --depth 3 --max-entries-per-depth 6 /srv/shared",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, paths []string) error {
			if depth < 0 {
				return errors.New("--depth must be nonnegative")
			}
			if maxEntries < 1 {
				return errors.New("--max-entries-per-depth must be positive")
			}
			view := scanView{nodes: make(map[string]acl.ScanUpdate)}
			ctx, cancel := context.WithCancel(cmd.Context())
			defer cancel()
			var outputErr error
			scan(ctx, paths[0], func(update acl.ScanUpdate) {
				previous, seen := view.nodes[update.RelativePath]
				view.nodes[update.RelativePath] = update
				if update.Err != nil {
					view.failures = append(view.failures, update)
				}
				if progress && outputErr == nil && update.Depth == 1 &&
					(!seen || scanStatus(previous) != scanStatus(update)) {
					_, outputErr = fmt.Fprintf(stdout, "Progress %q — %s\n", update.RelativePath, scanStatus(update))
					if flusher, ok := stdout.(interface{ Flush() error }); ok && outputErr == nil {
						outputErr = flusher.Flush()
					}
					if outputErr != nil {
						cancel()
					}
				}
			})
			if outputErr == nil {
				userName, groupName := nameResolvers(lookupUser, lookupGroup)
				_, outputErr = io.WriteString(stdout, view.format(depth, maxEntries, userName, groupName))
			}
			if outputErr != nil {
				return operationError{fmt.Errorf("write scan report: %w", outputErr)}
			}
			if view.nodes["."].Incomplete {
				return operationError{errors.New("scan coverage incomplete")}
			}
			return nil
		},
	}
	command.Flags().IntVar(&depth, "depth", 2, "maximum displayed depth below the root")
	command.Flags().IntVar(&maxEntries, "max-entries-per-depth", 4, "maximum distinct ordered ACLs displayed per depth")
	command.Flags().BoolVar(&progress, "progress", false, "show top-level branch updates during the scan")
	return command
}

type scanView struct {
	nodes    map[string]acl.ScanUpdate
	failures []acl.ScanUpdate
}

func scanStatus(node acl.ScanUpdate) string {
	comparison := "root"
	if node.Depth != 0 {
		comparison = "parent comparison: " + scanDifferences(node.Comparison, "match")
	}
	coverage := "complete"
	switch {
	case node.Incomplete && node.Pending:
		coverage = "incomplete (work pending)"
	case node.Incomplete:
		coverage = "incomplete"
	case node.Pending:
		coverage = "pending"
	}
	return fmt.Sprintf("%s; descendants: %s; coverage: %s", comparison, scanDifferences(node.Descendants, "no differences observed"), coverage)
}

func scanDifferences(d acl.ScanDifferences, empty string) string {
	var labels []string
	if d.Owner {
		labels = append(labels, "owner")
	}
	if d.Group {
		labels = append(labels, "group")
	}
	if d.InheritanceOnly {
		labels = append(labels, "inheritance-only ACL")
	}
	if d.OtherACL {
		labels = append(labels, "other ACL")
	}
	if d.Unknown {
		labels = append(labels, "unknown")
	}
	if len(labels) == 0 {
		return empty
	}
	return strings.Join(labels, ", ")
}

func (v scanView) format(depth, maxEntries int, userName, groupName func(uint32) string) string {
	root := v.nodes["."]
	var candidates []string
	for path, node := range v.nodes {
		if node.Depth > 0 && node.Inspection != nil {
			candidates = append(candidates, path)
		}
	}
	slices.Sort(candidates)

	byDepth := make(map[int][][]acl.Entry)
	selected := map[string]bool{".": true}
	for _, path := range candidates {
		node := v.nodes[path]
		entries := node.Inspection.Entries
		if node.Depth > depth || len(byDepth[node.Depth]) >= maxEntries {
			continue
		}
		if slices.ContainsFunc(byDepth[node.Depth], func(other []acl.Entry) bool {
			return slices.Equal(entries, other)
		}) {
			continue
		}
		byDepth[node.Depth] = append(byDepth[node.Depth], entries)
		selected[path] = true
	}

	children := make(map[string][]string)
	for _, path := range candidates {
		if selected[path] {
			parent := filepath.Dir(path)
			for !selected[parent] {
				parent = filepath.Dir(parent)
			}
			children[parent] = append(children[parent], path)
		}
	}

	var report strings.Builder
	fmt.Fprintln(&report, "ACL scan")
	var render func(string, string, string, string)
	render = func(path, label, prefix, connector string) {
		node := v.nodes[path]
		fmt.Fprintf(&report, "%s%s%q — %s\n", prefix, connector, label, scanStatus(node))
		switch connector {
		case "├── ":
			prefix += "│   "
		case "└── ":
			prefix += "    "
		}
		if node.Inspection != nil {
			var entries strings.Builder
			for _, entry := range node.Inspection.Entries {
				writeACLEntry(&entries, entry, *node.Inspection, userName, groupName)
			}
			for line := range strings.SplitSeq(strings.TrimSuffix(entries.String(), "\n"), "\n") {
				if line != "" {
					fmt.Fprintf(&report, "%s    %s\n", prefix, line)
				}
			}
		}
		for i, child := range children[path] {
			edge, _ := filepath.Rel(path, child)
			connector := "├── "
			if i == len(children[path])-1 {
				connector = "└── "
			}
			render(child, edge, prefix, connector)
		}
	}
	render(".", root.Path, "", "")
	fmt.Fprintf(&report, "Overall — %s\n", scanStatus(root))
	if omitted := len(candidates) - (len(selected) - 1); omitted > 0 {
		fmt.Fprintf(&report, "Display omitted %d readable path(s) due to depth, entry limit, or duplicate ACLs.\n", omitted)
	}
	for _, failure := range v.failures {
		fmt.Fprintf(&report, "Failure at %q — %v\n", failure.Path, failure.Err)
	}
	return report.String()
}
