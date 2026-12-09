package conf

import (
	"fmt"
	"os"
	"sort"

	"hb/internal/setting"

	cmd "github.com/DoYoungDo/commander-go"
)

type Conf struct {
	command *cmd.Command
}

func New(parent *cmd.Command) *Conf {
	conf := &Conf{
		command: parent.Command("conf", "配置"),
	}
	conf.command.ActionE(func(*cmd.Context) error {
		return conf.command.Parse([]string{"list"})
	})

	conf.command.Command("set", "设置配置").
		Arguments("<key>", "配置键", nil).
		Arguments("<value>", "配置值", nil).
		ActionE(conf.set)
	conf.command.Command("del", "删除配置").
		Arguments("<key...>", "配置键", nil).
		ActionE(conf.delete)
	conf.command.Command("list", "列出配置").
		ActionE(conf.list)
	conf.command.Command("reset", "恢复出厂设置").
		ActionE(conf.reset)
	return conf
}

func (c *Conf) set(ctx *cmd.Context) error {
	key := ctx.Args()[0].ForceToString()
	value := ctx.Args()[1].ForceToString()
	if err := setting.Update(func(values setting.Setting) error {
		values[key] = value
		return nil
	}); err != nil {
		return err
	}

	fmt.Fprintf(os.Stdout, "%s=%s\n", key, value)
	return nil
}

func (c *Conf) delete(ctx *cmd.Context) error {
	keys := make([]string, 0, len(ctx.Args()))
	for _, arg := range ctx.Args() {
		keys = append(keys, arg.ForceToString())
	}

	var removed []string
	if err := setting.Update(func(values setting.Setting) error {
		for _, key := range keys {
			if _, ok := values[key]; ok {
				delete(values, key)
				removed = append(removed, key)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	for _, key := range removed {
		fmt.Fprintf(os.Stdout, "已删除 %s\n", key)
	}
	return nil
}

func (c *Conf) list(*cmd.Context) error {
	values, err := setting.Load()
	if err != nil {
		return err
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		fmt.Fprintf(os.Stdout, "%s=%s\n", key, values[key])
	}
	return nil
}

func (c *Conf) reset(*cmd.Context) error {
	if err := setting.Reset(); err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout, "配置已重置")
	return nil
}
