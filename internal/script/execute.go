package script

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func RunShell(script string, workDir string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// use powershell if available, fall back to cmd
		if _, err := exec.LookPath("powershell"); err == nil {
			cmd = exec.Command("powershell", "-Command", script)
		} else {
			cmd = exec.Command("cmd", "/c", script)
		}
	default:
		// try to use the user's preferred shell
		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/sh"
		}
		cmd = exec.Command(shell, "-c", script)
	}

	// stdout pipe
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdout pipe when running script: %w", err)
	}

	// stderr pipe
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to get stderr pipe when running script: %w", err)
	}

	// set working directory if specified
	if workDir != "" {
		cmd.Dir = workDir
	}

	// start the command
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to run script: %w", err)
	}

	// create scanners for stdout and stderr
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

	// wait for both readers to finish
	<-stdoutDone
	<-stderrDone

	// wait for the command to complete
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("shell script failed: %w", err)
	}

	return nil

}
