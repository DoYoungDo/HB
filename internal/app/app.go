package app

import "fmt"

const (
	Name    = "hb"
	Version = "0.1.0"
)

func Greeting(name string) string {
	if name == "" {
		name = "Go"
	}
	return fmt.Sprintf("Hello, %s!", name)
}
