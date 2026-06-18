package cmd

import (
	"github.com/K31NER/gofer.git/internal/service"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use: "add",
	Short: "Add a new services",
	RunE: func(cmd *cobra.Command, args []string) error {
		return service.AddService()
	},
}

func init(){
	rootCmd.AddCommand(addCmd)
}