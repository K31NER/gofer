package cmd

import (
	"fmt"

	"github.com/K31NER/gofer.git/internal/service"
	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use: "rm [Services name]",
	Short: "Remove services by name",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serviceName := args[0]
		
		// 1. Primero borramos el servicio solicitado
		err := service.RemoveService(serviceName)
		if err != nil {
			return err // Si el servicio no existe o falla, se detiene aquí
		}

		// 2. Si se borró con éxito, dejamos un espacio y mostramos la lista actualizada
		fmt.Println("\n=== Servicios Restantes ===")
		
		// Llamamos al RunE de tu listCmd pasándole un slice vacío
		if err := listCmd.RunE(cmd, []string{}); err != nil {
			return fmt.Errorf("no se pudo actualizar la lista: %w", err)
		}
		
		fmt.Println("===========================")
		return nil
	},
}

func init(){
	rootCmd.AddCommand(rmCmd)
}