package cli

import (
	"context"
	"os"

	"github.com/roysitumorang/laukpauk/build"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/urfave/cli/v3"
)

func versionCommand() *cli.Command {
	return &cli.Command{
		Name:    "version",
		Aliases: []string{"v"},
		Usage:   "print version",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			_, _ = os.Stdout.WriteString(helper.Sprintf("Version: %s\nCommit: %s\nBuild: %s\n", build.Version, build.Commit, build.Time))
			return nil
		},
	}
}
