package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/bot190/pointy-facl/internal/acl"
	"github.com/spf13/cobra"
)

func newApplyCommand(backend acl.Backend) *cobra.Command {
	var from string
	var recursive bool
	command := &cobra.Command{
		Use:   "apply [--recursive] --from FILE DESTINATION",
		Short: "Replace a file or directory's NFSv4 ACL from JSON.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if from == "" {
				return errors.New("expected an ACL input file or - for stdin")
			}
			entries, err := readACLInput(from, cmd.InOrStdin())
			if err != nil {
				return operationError{err}
			}
			destination := args[0]
			if recursive {
				result := backend.ReplaceTree(cmd.Context(), destination, entries)
				if len(result.Failures) != 0 {
					return operationError{fmt.Errorf("recursive apply: %d successful writes, %d failures\n%w",
						result.Written, len(result.Failures), errors.Join(result.Failures...))}
				}
				return nil
			}
			if err := backend.Replace(cmd.Context(), destination, entries); err != nil {
				return operationError{fmt.Errorf("%q: %w", destination, err)}
			}
			return nil
		},
	}
	command.Flags().StringVar(&from, "from", "", "JSON ACL input file, or - for stdin")
	command.Flags().BoolVar(&recursive, "recursive", false, "Replace ACLs on a directory and its existing descendants")
	return command
}

func readACLInput(from string, stdin io.Reader) ([]acl.Entry, error) {
	if from == "-" {
		entries, err := decodeACL(stdin)
		if err != nil {
			return nil, fmt.Errorf("read ACL from stdin: %w", err)
		}
		return entries, nil
	}
	file, err := os.Open(from)
	if err != nil {
		return nil, fmt.Errorf("read ACL from %q: %w", from, err)
	}
	defer file.Close()
	entries, err := decodeACL(file)
	if err != nil {
		return nil, fmt.Errorf("read ACL from %q: %w", from, err)
	}
	return entries, nil
}
