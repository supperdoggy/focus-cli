package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/supperdoggy/focus-cli/internal/app"
	"github.com/supperdoggy/focus-cli/internal/firewall/pfctl"
	"github.com/supperdoggy/focus-cli/internal/runtime"
	"github.com/supperdoggy/focus-cli/internal/scheduler/launchd"
	"github.com/supperdoggy/focus-cli/internal/store/file"
)

func main() {
	ctx := context.Background()

	policyStore := file.NewPolicyStore(runtime.ConfigPath())
	dryRun := envBool("FOCUS_DRY_RUN")

	anchor := runtime.AnchorName()
	label := runtime.LaunchdLabel()
	plistPath := runtime.LaunchdPlistPath(label)
	programPath := os.Getenv("FOCUS_BINARY_PATH")
	if programPath == "" {
		exePath, err := os.Executable()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error: determine executable path:", err)
			os.Exit(1)
		}
		programPath = exePath
	}

	fw := pfctl.NewManager(anchor, dryRun)
	sched := launchd.NewService(launchd.Options{
		Label:       label,
		Domain:      "system",
		PlistPath:   plistPath,
		ProgramPath: programPath,
		DryRun:      dryRun,
	})

	a := app.New(app.Dependencies{
		Store:     policyStore,
		Firewall:  fw,
		Scheduler: sched,
		Out:       os.Stdout,
		Err:       os.Stderr,
	})

	if err := a.Run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func envBool(name string) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(name)))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}
