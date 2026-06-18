package service

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// AddService interactúa con el usuario para llenar el struct Service.
func AddService() error {
	reader := bufio.NewReader(os.Stdin)
	var s Service

	fmt.Println("=== Configuración de Nueva Automatización ===")

	fmt.Print("Nombre: ")
	nombreInput, _ := reader.ReadString('\n')
	s.Name = strings.TrimSpace(nombreInput)

	fmt.Print("Descripción: ")
	descInput, _ := reader.ReadString('\n')
	s.Description = strings.TrimSpace(descInput)

	fmt.Print("Comando base (Exec): ")
	execInput, _ := reader.ReadString('\n')
	s.Exec = strings.TrimSpace(execInput)

	// Captura de argumentos en una sola línea flexible
	fmt.Println("\n--- Introduce todos los argumentos en una sola línea ---")
	fmt.Println("Usa {{1}}, {{2}} para variables. Ej: tunnel --url \"https://localhost:{{1}}\"")
	fmt.Println("Presiona ENTER si no tiene argumentos que agregar")
	fmt.Print("Argumentos: ")
	
	argsInput, _ := reader.ReadString('\n')
	lineaArgumentos := strings.TrimSpace(argsInput)
	
	// Procesamos la línea para convertirla en el slice []string
	args, err := SplitArgs(lineaArgumentos)
	if err != nil {
		return fmt.Errorf("error al procesar los argumentos: %w", err)
	}
	s.Args = args

	// Intentamos guardar en YAML
	err = ServiceToYaml(s)
	if err != nil {
		return err
	}
	
	fmt.Printf("\n¡Datos estructurados con éxito!\n%+v\n", s)
	return nil
}