package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"time"
)

func geminiPath(executable string) string {
	if path, err := filepath.EvalSymlinks(executable); err == nil {
		private := filepath.Join(filepath.Dir(path), "..", "libexec", "gemini-api")
		if info, err := os.Stat(private); err == nil && info.Mode().IsRegular() {
			return private
		}
	}
	return "gemini-api"
}

func googleCommand(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	exe, _ := os.Executable()
	tool := geminiPath(exe)
	var err error
	switch {
	case len(args) == 2 && args[0] == "api":
		err = googleAPI(ctx, tool, args[1], os.Stdout)
	case len(args) > 0 && args[0] == "video":
		ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
		defer cancel()
		err = prepareMovie(ctx, "google", tool, args[1:], os.Stdout)
	default:
		fmt.Fprintln(os.Stderr, "usage: reel google api set|status|unset | reel google video --text PROMPT [--model MODEL] [--project ID] [--dry-run]")
		return 2
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func googleAPI(ctx context.Context, tool, action string, out io.Writer) error {
	switch action {
	case "status":
		// Google's masked value still reveals some characters. Only report the source.
		data, err := exec.CommandContext(ctx, tool, "whoami", "-o", "json").Output()
		var info struct {
			Credentials map[string]struct{ Source string }
		}
		if err != nil || json.Unmarshal(data, &info) != nil {
			return errors.New("cannot check credentials. Install Google's gemini-api CLI")
		}
		for _, name := range []string{"api-key", "access-token"} {
			src := info.Credentials[name].Source
			switch src {
			case "env", "keyring", "config", "unset", "default":
				fmt.Fprintf(out, "%s: %s\n", name, src)
			default:
				return errors.New("unknown Google credential source")
			}
		}
		return nil
	case "set", "unset":
		op := "login"
		if action == "unset" {
			op = "logout"
		}
		cmd := exec.CommandContext(ctx, tool, "auth", op)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, os.Stderr
		if err := cmd.Run(); err != nil {
			return errors.New("Google auth failed. Check the gemini-api CLI installation")
		}
		return nil
	default:
		return errors.New("use reel google api set, status or unset")
	}
}
