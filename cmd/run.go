package cmd

import (
	"fmt"

	"github.com/K31NER/gofer.git/internal/runner"
	"github.com/K31NER/gofer.git/internal/service"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run [service] [args...]",
	Short: "Run a service",
	Args:  cobra.MinimumNArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {

		serviceName := args[0]

		svc, err := service.FindByName(serviceName)
		if err != nil {
			return err
		}

		userArgs := args[1:]

		resolvedArgs := service.ResolveArgs(
			svc.Args,
			userArgs,
		)

		fmt.Printf(
			"Running '%s'...\n",
			svc.Name,
		)

		return runner.Run(
			svc.Exec,
			resolvedArgs,
		)
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}