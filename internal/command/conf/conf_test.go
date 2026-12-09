package conf

import (
	"testing"

	cmd "github.com/DoYoungDo/commander-go"
)

func TestNewRegistersCommands(t *testing.T) {
	hb := cmd.New("hb")
	New(hb)

	args := [][]string{
		{"conf"},
		{"conf", "set"},
		{"conf", "list"},
	}
	for _, arg := range args {
		if err := hb.ParseStrict(arg); err != nil {
			t.Errorf("hb %v: %v", arg, err)
		}
	}
}
