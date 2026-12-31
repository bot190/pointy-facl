package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/user"
	"strings"

	"github.com/bot190/pointy-facl/internal/acl"
	"github.com/spf13/cobra"
)

var errDifferent = errors.New("ownership or ACL differs")

func newDiffCommand(inspect func(context.Context, string) (acl.Inspection, error), lookupUser func(string) (*user.User, error), lookupGroup func(string) (*user.Group, error), stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:     "diff LEFT RIGHT",
		Short:   "Compare ownership and ordered NFSv4 ACLs on two paths.",
		Long:    "Compare ownership and ordered NFSv4 ACLs on two paths. Exit 0 if equal, 1 if different, or 2 on failure.",
		Example: "  pointy-facl diff /srv/shared/team-a /srv/shared/team-b",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, paths []string) error {
			left, err := inspect(cmd.Context(), paths[0])
			if err != nil {
				return operationError{fmt.Errorf("inspect left path %q: %w", paths[0], err)}
			}
			right, err := inspect(cmd.Context(), paths[1])
			if err != nil {
				return operationError{fmt.Errorf("inspect right path %q: %w", paths[1], err)}
			}
			differences := acl.Compare(left, right)
			userName, groupName := nameResolvers(lookupUser, lookupGroup)
			report := formatDiff(paths, left, right, differences, userName, groupName)
			if _, err := io.WriteString(stdout, report); err != nil {
				return operationError{fmt.Errorf("write comparison of %q and %q: %w", paths[0], paths[1], err)}
			}
			if differences != (acl.Differences{}) {
				return errDifferent
			}
			return nil
		},
	}
}

func formatDiff(paths []string, left, right acl.Inspection, differences acl.Differences, userName, groupName func(uint32) string) string {
	var report strings.Builder
	fmt.Fprintf(&report, "Left (-): %q\nRight (+): %q\n", paths[0], paths[1])
	for _, field := range []struct {
		label, kind string
		left, right uint32
		changed     bool
		name        func(uint32) string
	}{
		{"Owner", "UID", left.UID, right.UID, differences.Owner, userName},
		{"Group", "GID", left.GID, right.GID, differences.Group, groupName},
	} {
		before := identity(field.kind, field.left, field.name(field.left))
		if field.changed {
			after := identity(field.kind, field.right, field.name(field.right))
			fmt.Fprintf(&report, "%s: %s -> %s\n", field.label, before, after)
		} else {
			fmt.Fprintf(&report, "%s: same, %s\n", field.label, before)
		}
	}
	if !differences.ACL {
		fmt.Fprintln(&report, "ACL: same")
		return report.String()
	}

	fmt.Fprintln(&report, "ACL: differs")
	for _, edit := range acl.CompareEntries(left.Entries, right.Entries) {
		if edit.LeftPosition != 0 {
			fmt.Fprintf(&report, "- %d ", edit.LeftPosition)
			writeACLEntry(&report, edit.Entry, left, userName, groupName)
		} else {
			fmt.Fprintf(&report, "+ %d ", edit.RightPosition)
			writeACLEntry(&report, edit.Entry, right, userName, groupName)
		}
	}
	return report.String()
}
