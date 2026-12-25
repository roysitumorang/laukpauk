// Package cli holds the commands of the binary, one file per command.
package cli

import (
	"context"

	"github.com/roysitumorang/laukpauk/build"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/urfave/cli/v3"
)

// Run runs the command that args names
func Run(ctx context.Context, args []string) error {
	logger := helper.NewLogger()
	cmd := &cli.Command{
		Name: build.AppName,
		Commands: []*cli.Command{
			versionCommand(),
			runCommand(logger),
			migrationCommand(),
			deliveryPlanCommand(),
			accountCommand(),
			productCommand(),
			searchCommand(),
			paymentChannelCommand(),
			statisticsCommand(),
			telegramCommand(),
			transactionCommand(),
		},
	}
	return cmd.Run(ctx, args)
}
