package service

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/K31NER/gofer.git/internal/config"
)

func RemoveService(name string) error {
	serviceDir := config.ServiceDir()
	
	fileName := fmt.Sprintf("%s.yaml", name)
	fullpath := filepath.Join(serviceDir, fileName)

	err := os.Remove(fullpath)
	if err != nil {
		// Validamos si no existe en el disco
		if os.IsNotExist(err) {
			return fmt.Errorf("el servicio '%s' no existe (no se encontró %s)", name, fileName)
		}
		// Cualquier otro error (permisos, etc.)
		return fmt.Errorf("error al eliminar el servicio: %w", err)
	}
	
	fmt.Printf("Servicio '%s' eliminado con éxito.\n", name)
	return nil
}