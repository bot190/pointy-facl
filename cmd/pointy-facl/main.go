package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"

	"github.com/bot190/pointy-facl/internal/acl"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, acl.NewInspector(), user.LookupId, user.LookupGroupId))
}

func run(args []string, stdout, stderr io.Writer, backend acl.Inspector, lookupUser func(string) (*user.User, error), lookupGroup func(string) (*user.Group, error)) int {
	flags := flag.NewFlagSet("pointy-facl", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: pointy-facl [--] PATH")
		fmt.Fprintln(stderr, "Inspect the ownership and NFSv4 ACL of one FreeBSD file or directory.")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	switch flags.NArg() {
	case 0:
		flags.Usage()
		return 0
	case 1:
	default:
		fmt.Fprintln(stderr, "pointy-facl: expected one path")
		flags.Usage()
		return 2
	}

	path := flags.Arg(0)
	result, err := backend.Inspect(context.Background(), path)
	if err != nil {
		fmt.Fprintf(stderr, "pointy-facl: %q: %v\n", path, err)
		return 1
	}
	_, err = io.WriteString(stdout, formatInspection(result, lookupUser, lookupGroup))
	if err != nil {
		fmt.Fprintf(stderr, "pointy-facl: write report: %v\n", err)
		return 1
	}
	return 0
}
