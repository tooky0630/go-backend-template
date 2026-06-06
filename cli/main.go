package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tooky0630/go-backend-template/cli/scaffold"
)

func main() {
	args := os.Args[1:]

	if len(args) < 2 || args[0] != "create" {
		fmt.Fprintln(os.Stderr, "Usage: go run github.com/tooky0630/go-backend-template/cli@latest create <dir>")
		fmt.Fprintln(os.Stderr, "  dir: target directory name, or '.' for current directory")
		os.Exit(1)
	}

	target := args[1]

	var appName string
	var targetDir string

	if target == "." {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		appName = filepath.Base(cwd)
		targetDir = cwd

		if _, err := os.Stat(filepath.Join(targetDir, "go.mod")); err == nil {
			fmt.Fprintln(os.Stderr, "Error: current directory already has a go.mod (project already initialized)")
			os.Exit(1)
		}
	} else {
		appName = target
		var err error
		targetDir, err = filepath.Abs(target)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if _, err := os.Stat(targetDir); err == nil {
			fmt.Fprintf(os.Stderr, "Error: directory %s already exists\n", targetDir)
			os.Exit(1)
		}
	}

	if !validAppName(appName) {
		fmt.Fprintf(os.Stderr, "Error: invalid app name %q (must start with a letter, contain only letters/digits/hyphens/underscores)\n", appName)
		os.Exit(1)
	}

	fmt.Printf("Creating project %s in %s...\n", appName, targetDir)

	if err := scaffold.Run(appName, targetDir); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

var appNameRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)

func validAppName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	if strings.Contains(name, "..") {
		return false
	}
	return appNameRe.MatchString(name)
}
