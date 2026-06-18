package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// Definimos el comando raiz
var rootCmd = &cobra.Command{
	Use:   "gofer", // Comando Raiz
	Short: "Local development task runner",
	Long:  "Gofer is a local development assistant and task runner.",
}

// Ejecutamos el comando
func Execute(){
	err := rootCmd.Execute() // Expone el comando raiz y sus subcomandos
	if err != nil {
		os.Exit(1)
	}
}