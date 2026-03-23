package main

import (
	"context"
	"fmt"
	"os"

	"github.com/supperdoggy/focus-cli/internal/app"
	"github.com/supperdoggy/focus-cli/internal/firewall/pfctl"
	"github.com/supperdoggy/focus-cli/internal/scheduler/launchd"
	"github.com/supperdoggy/focus-cli/internal/store/memory"
)

func main() {
	ctx := context.Background()

	policyStore := memory.NewPolicyStore()
	fw := pfctl.NewManager("com.supperdoggy.focuscli", true)
	sched := launchd.NewService("com.supperdoggy.focuscli.daemon", true)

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
