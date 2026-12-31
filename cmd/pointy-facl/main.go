package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"

	"github.com/bot190/pointy-facl/internal/acl"
	"github.com/spf13/cobra"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, acl.NewBackend(), user.LookupId, user.LookupGroupId, lookupCredentials))
}

type operationError struct{ error }

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, backend acl.Backend, lookupUser func(string) (*user.User, error), lookupGroup func(string) (*user.Group, error), resolveAccount func(string) (accountCredentials, error)) int {
	var format string
	command := &cobra.Command{
		Use:           "pointy-facl [--] PATH",
		Short:         "Inspect the ownership and NFSv4 ACL of one FreeBSD file or directory.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args: func(_ *cobra.Command, paths []string) error {
			if len(paths) > 1 {
				return errors.New("expected one path")
			}
			if format != "text" && format != "json" {
				return fmt.Errorf("unsupported output format %q", format)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, paths []string) error {
			if len(paths) == 0 {
				return cmd.Help()
			}
			path := paths[0]
			result, err := backend.Inspect(cmd.Context(), path)
			if err != nil {
				return operationError{fmt.Errorf("%q: %w", path, err)}
			}
			if format == "json" {
				if err := encodeACL(stdout, result); err != nil {
					return operationError{fmt.Errorf("write JSON report: %w", err)}
				}
				return nil
			}
			if _, err := io.WriteString(stdout, formatInspection(result, lookupUser, lookupGroup)); err != nil {
				return operationError{fmt.Errorf("write report: %w", err)}
			}
			return nil
		},
	}
	command.SetIn(stdin)
	command.Flags().StringVar(&format, "format", "text", "output format (text or json)")
	command.Flags().SetInterspersed(false)
	command.CompletionOptions.DisableDefaultCmd = true
	diffCommand := newDiffCommand(backend.Inspect, lookupUser, lookupGroup, stdout)
	command.AddCommand(newApplyCommand(backend), newAccessCommand(backend.Inspect, resolveAccount, stdout), diffCommand, newScanCommand(backend.ScanTree, lookupUser, lookupGroup, stdout))
	command.SetOut(stderr)
	command.SetErr(stderr)
	// A nil argument slice tells Cobra to use the current process arguments.
	command.SetArgs(append([]string{}, args...))

	if executed, err := command.ExecuteC(); err != nil {
		if err == errDifferent {
			return 1
		}
		fmt.Fprintf(stderr, "pointy-facl: %v\n", err)
		var failure operationError
		if errors.As(err, &failure) {
			if executed == diffCommand {
				return 2
			}
			return 1
		}
		_ = executed.Usage()
		return 2
	}
	return 0
}
