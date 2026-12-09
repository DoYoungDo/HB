package main

import (
	"fmt"
	"os"

	"hb/internal/app"
	"hb/internal/command/conf"
	"hb/internal/command/open"
	"hb/internal/environment"

	cmd "github.com/DoYoungDo/commander-go"
)

func main() {
	if environmentCheckRequired(os.Args[1:]) {
		if err := environment.Check(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	}

	hb := cmd.New(app.Name).
		Version(app.Version).
		Description("hb 命令行应用")

	open.New(hb)
	conf.New(hb)

	if err := hb.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func environmentCheckRequired(args []string) bool {
	if len(args) == 0 {
		return true
	}

	switch args[0] {
	case "conf", "-h", "--help", "-V", "--version":
		return false
	default:
		return true
	}
}
