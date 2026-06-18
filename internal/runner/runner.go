package runner

import (
	"os"
	"os/exec"
)

func Run(execPath string, args []string) error {
	cmd := exec.Command(
		execPath,
		args...,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr =  os.Stderr
	
	return  cmd.Run()
}