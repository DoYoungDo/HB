package conf

import (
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
	conf.command.Command("set", "设置配置")
	conf.command.Command("list", "列出配置")
	return conf
}
