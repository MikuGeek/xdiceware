package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/MikuGeek/xdiceware/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "xdiceware:", err)
		os.Exit(1)
	}
}
