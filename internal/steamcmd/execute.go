package steamcmd

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

func IsInstalled() bool {
	_, err := exec.LookPath("steamcmd")
	return err == nil
}

func executeSteamCmd(arg ...string) error {
	cmd := exec.Command("steamcmd", arg...)
	argsString := strings.Join(arg, " ")

	// get stdout pipe from command
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdout pipe when running steamcmd %s: %w", argsString, err)
	}

	// get stderr pipe from command
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to get stderr pipe when running steamcmd %s: %w", argsString, err)
	}

	// run command
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to run steamcmd %s: %w", argsString, err)
	}

	// scanners for stdout and stderr
	stdoutScanner := bufio.NewScanner(stdout)
	stderrScanner := bufio.NewScanner(stderr)

	// read stdout in goroutine
	stdoutDone := make(chan bool)
	go func() {
		defer close(stdoutDone)
		for stdoutScanner.Scan() {
			line := strings.TrimSpace(stdoutScanner.Text())
			if line != "" {
				fmt.Printf("--> %s\n", line)
			}
		}
	}()

	// read stderr in goroutine
	stderrDone := make(chan bool)
	go func() {
		defer close(stderrDone)
		for stderrScanner.Scan() {
			line := strings.TrimSpace(stderrScanner.Text())
			if line != "" {
				fmt.Printf("--> %s\n", line)
			}
		}
	}()

	// make sure both readers are done
	<-stdoutDone
	<-stderrDone

	// wait for the command to finish
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("steamcmd %s failed: %w", argsString, err)
	}

	return nil
}
