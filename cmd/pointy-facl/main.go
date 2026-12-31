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
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, acl.NewInspector(), user.LookupId, user.LookupGroupId))
}

func run(args []string, stdout, stderr io.Writer, backend acl.Inspector, lookupUser func(string) (*user.User, error), lookupGroup func(string) (*user.Group, error)) int {
	status := 2
	command := &cobra.Command{
		Use:           "pointy-facl [--] PATH",
		Short:         "Inspect the ownership and NFSv4 ACL of one FreeBSD file or directory.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args: func(_ *cobra.Command, paths []string) error {
			if len(paths) > 1 {
				return errors.New("expected one path")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, paths []string) error {
			if len(paths) == 0 {
				return cmd.Help()
			}
			status = 1
			path := paths[0]
			result, err := backend.Inspect(cmd.Context(), path)
			if err != nil {
				return fmt.Errorf("%q: %w", path, err)
			}
			if _, err := io.WriteString(stdout, formatInspection(result, lookupUser, lookupGroup)); err != nil {
				return fmt.Errorf("write report: %w", err)
			}
			return nil
		},
	}
	command.Flags().SetInterspersed(false)
	command.SetOut(stderr)
	command.SetErr(stderr)
	// A nil argument slice tells Cobra to use the current process arguments.
	command.SetArgs(append([]string{}, args...))

	if err := command.Execute(); err != nil {
		fmt.Fprintf(stderr, "pointy-facl: %v\n", err)
		if status == 2 {
			_ = command.Usage()
		}
		return status
	}
	return 0
}
