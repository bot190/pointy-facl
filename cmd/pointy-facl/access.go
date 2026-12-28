package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/bot190/pointy-facl/internal/acl"
	"github.com/spf13/cobra"
)

func newAccessCommand(inspect func(context.Context, string) (acl.Inspection, error), resolveAccount func(string) (accountCredentials, error), stdout io.Writer) *cobra.Command {
	var username, from string
	command := &cobra.Command{
		Use:   "access --user USER [--from FILE] PATH",
		Short: "Explain a user's permissions under the target's NFSv4 ACL.",
		Long:  "Evaluate one target's NFSv4 ACL using the account's primary and supplementary groups from the FreeBSD host. The report covers the target ACL alone. With --from, compare it with a proposed replacement without writing the ACL.",
		Example: "  pointy-facl access --user alice /srv/shared\n" +
			"  pointy-facl access --user alice --from acl.json /srv/shared",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if username == "" {
				return errors.New("expected a username with --user")
			}
			var proposed []acl.Entry
			preview := cmd.Flags().Changed("from")
			if preview {
				if from == "" {
					return errors.New("expected an ACL input file or - for stdin")
				}
				var err error
				proposed, err = readACLInput(from, cmd.InOrStdin())
				if err != nil {
					return operationError{err}
				}
			}
			path := args[0]
			credentials, err := resolveAccount(username)
			if err != nil {
				return operationError{err}
			}
			object, err := inspect(cmd.Context(), path)
			if err != nil {
				return operationError{fmt.Errorf("%q: %w", path, err)}
			}
			current, err := acl.EvaluateAccess(object, credentials.uid, credentials.groups)
			if err != nil {
				return operationError{fmt.Errorf("%q: evaluate current ACL: %w", path, err)}
			}
			var projected map[acl.Permissions]acl.PermissionDecision
			if preview {
				object.Entries = proposed
				projected, err = acl.EvaluateAccess(object, credentials.uid, credentials.groups)
				if err != nil {
					return operationError{fmt.Errorf("evaluate proposed ACL for %q: %w", path, err)}
				}
			}
			if _, err := io.WriteString(stdout, formatAccess(path, username, credentials, current, projected)); err != nil {
				return operationError{fmt.Errorf("write access report: %w", err)}
			}
			return nil
		},
	}
	command.Flags().StringVar(&username, "user", "", "FreeBSD account username")
	command.Flags().StringVar(&from, "from", "", "Preview a JSON ACL input file, or - for stdin")
	return command
}

func formatAccess(path, username string, credentials accountCredentials, current, projected map[acl.Permissions]acl.PermissionDecision) string {
	var report strings.Builder
	groups := make([]uint32, 0, len(credentials.groups))
	for gid := range credentials.groups {
		groups = append(groups, gid)
	}
	slices.Sort(groups)
	fmt.Fprintf(&report, "NFSv4 ACL access for %q\nUser: %s\nGroup IDs: %v\n\n", path, identity("UID", credentials.uid, username), groups)

	table := tabwriter.NewWriter(&report, 0, 0, 2, ' ', 0)
	fmt.Fprint(table, "Permission\tCurrent")
	if projected != nil {
		fmt.Fprint(table, "\tProjected")
	}
	fmt.Fprintln(table)

	var gained, lost []string
	for bit, name := range permissionTokens {
		permission := acl.Permissions(1) << bit
		before := current[permission]
		fmt.Fprintf(table, "%s\t%s", name, formatPermissionDecision(before))
		if projected != nil {
			after := projected[permission]
			fmt.Fprintf(table, "\t%s", formatPermissionDecision(after))
			switch {
			case before.Type != acl.Allow && after.Type == acl.Allow:
				gained = append(gained, name)
			case before.Type == acl.Allow && after.Type != acl.Allow:
				lost = append(lost, name)
			}
		}
		fmt.Fprintln(table)
	}
	_ = table.Flush()
	if projected != nil {
		fmt.Fprintln(&report)
		for _, change := range []struct {
			label string
			names []string
		}{
			{"Gained", gained},
			{"Lost", lost},
		} {
			names := strings.Join(change.names, ", ")
			if names == "" {
				names = "none"
			}
			fmt.Fprintf(&report, "%s: %s\n", change.label, names)
		}
	}
	return report.String()
}

func formatPermissionDecision(decision acl.PermissionDecision) string {
	if decision.EntryNumber == 0 {
		return "no grant"
	}
	status := "allowed"
	if decision.Type == acl.Deny {
		status = "explicitly denied"
	}
	principal := string(decision.Principal.Kind)
	if decision.Principal.Kind == acl.UID || decision.Principal.Kind == acl.GID {
		principal = fmt.Sprintf("%s %d", principal, decision.Principal.ID)
	}
	return fmt.Sprintf("%s (entry %d, %s)", status, decision.EntryNumber, principal)
}
