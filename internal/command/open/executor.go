package open

import (
	"os"
	"os/exec"
)

type executor interface {
	Output(name string, args ...string) ([]byte, error)
	Run(name string, args ...string) error
	Start(name string, args ...string) error
}

type systemExecutor struct{}

func (systemExecutor) Output(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

func (systemExecutor) Run(name string, args ...string) error {
	command := exec.Command(name, args...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Run()
}

func (systemExecutor) Start(name string, args ...string) error {
	command := exec.Command(name, args...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}
