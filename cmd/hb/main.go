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

	hb.Command("hello", "打印问候语").
		Arguments("[name]", "称呼", nil).
		Action(func(ctx *cmd.Context) {
			name := ""
			if args := ctx.Args(); len(args) > 0 && !args[0].IsEmpty() {
				name = args[0].ForceToString()
			}
			fmt.Println(app.Greeting(name))
		})

	conf.New(hb)

	if err := hb.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
