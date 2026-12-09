package main

import (
	"fmt"
	"os"

	"hb/internal/app"
	"hb/internal/command/conf"

	cmd "github.com/DoYoungDo/commander-go"
)

func main() {
	hb := cmd.New(app.Name).
		Version(app.Version).
		Description("hb 命令行应用")

	conf.New(hb)

	if err := hb.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
