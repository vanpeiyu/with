package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

const version = "1.0.0"

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		printHelp()
		return
	}

	if os.Args[1] == "-v" || os.Args[1] == "--version" {
		fmt.Printf("with version %s\n", version)
		return
	}

	prefix := strings.Join(os.Args[1:], " ")
	runWithPrefix(prefix)
}

func printHelp() {
	fmt.Println(`with - Execute commands with a prefix

Usage:
  with <prefix> [args...]
  with -h, --help     Show this help message
  with -v, --version  Show version information

Description:
  Starts an interactive shell where all commands are automatically
  prefixed with the specified prefix. This is useful for tools like
  git, docker, kubectl, etc.

Examples:
  with git
  with docker
  with kubectl --namespace=production

Once inside the with shell:
  - Type commands without the prefix
  - Type 'exit' to leave the with shell
  - The prompt will show the current prefix`)
}

func runWithPrefix(prefix string) {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}

	fmt.Printf("== with: %s ==\n", prefix)
	setTerminalTitle(fmt.Sprintf("with: %s", prefix))

	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		prompt := getPrompt(prefix)
		fmt.Print(prompt)

		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		
		if line == "" {
			continue
		}

		if line == "exit" {
			break
		}

		fullCommand := prefix + " " + line
		executeCommand(fullCommand)
	}

	fmt.Printf("== exit with: %s ==\n", prefix)
	setTerminalTitle("")
}

func getPrompt(prefix string) string {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "~"
	}

	home := os.Getenv("HOME")
	if home != "" && strings.HasPrefix(cwd, home) {
		cwd = "~" + strings.TrimPrefix(cwd, home)
	}

	return fmt.Sprintf("  %s$ (%s) ", cwd, prefix)
}

func executeCommand(cmdStr string) {
	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdin = os.Stdin
	
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	
	cmd.Start()

	go indentOutput(stdout)
	go indentOutput(stderr)

	cmd.Wait()
}

func indentOutput(reader interface{}) {
	scanner := bufio.NewScanner(reader.(interface{ Read([]byte) (int, error) }))
	for scanner.Scan() {
		fmt.Println("  " + scanner.Text())
	}
}

func setTerminalTitle(title string) {
	if title == "" {
		fmt.Print("\033]0;\007")
	} else {
		fmt.Printf("\033]0;%s\007", title)
	}
	syscall.Kill(syscall.Getpid(), syscall.SIGWINCH)
}
