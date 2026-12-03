package main

import (
	"os"

	"github.com/chandrasekar-r/bitbucket-cli/pkg/alias"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/auth"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/cmd/root"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/config"
)

func main() {
	// bb doubles as git's askpass helper: git runs the binary with the
	// prompt as its only argument when it needs a credential.
	if auth.IsAskPassHelper() {
		os.Exit(auth.RunAskPass(os.Args[1:]))
	}

	args := os.Args[1:]
	if cfg, err := config.Load(); err == nil {
		args = alias.Expand(args, cfg)
	}
	root.ExecuteWithArgs(args)
}
