package cmd

import (
	"fmt"

	"github.com/K31NER/gofer.git/internal/service"
	"github.com/spf13/cobra"
)

// Comando para listar
var listCmd = &cobra.Command{
	Use: "list",
	Short: "List all services",
	Aliases: []string{"ls","lst"},
	RunE: func(cmd *cobra.Command, args []string) error {
		services,err := service.LoadAll()

		if err != nil{
			return err
		}

        fmt.Println("\n=== Servicios Disponibles ===")
		for _,svc := range services{
			fmt.Printf(
				"%-15s %s\n",
				svc.Name,
				svc.Description,
			)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}