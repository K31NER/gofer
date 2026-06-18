package config

import (
	"os"
	"path/filepath"
)

func GoferDir() string {
	
	// Obtenemos el directorio actual
	home, err := os.UserHomeDir()

	// Validamos si capturamos algun error
	if err != nil{
		panic(err)
	}
    
	// Devolvemos la ruta con el .gofer
	return filepath.Join(home,".gofer")

}

// Retorna la lista de servicios registrados
func ServiceDir() string {
	return filepath.Join(GoferDir(),"services")
}

// Retorna la lista de stacks registrados
func StackDir() string {
	return filepath.Join(GoferDir(),"stacks")
}