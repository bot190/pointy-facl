package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "pointy-facl is a terminal editor for FreeBSD NFSv4 ACLs.")
		fmt.Fprintln(flag.CommandLine.Output(), "This scaffold currently provides only this help screen.")
	}
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "pointy-facl: unexpected argument %q\n", flag.Arg(0))
		flag.Usage()
		os.Exit(2)
	}
	flag.Usage()
}
