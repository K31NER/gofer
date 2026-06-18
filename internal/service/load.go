package service

import (
	"os"
	"path/filepath"

	"github.com/K31NER/gofer.git/internal/config"
	"github.com/goccy/go-yaml"
)

func LoadAll() ([]Service, error) {

	// Buscamos el directorio de los servicios
	dir := config.ServiceDir()	

	// Leemos el directorio
	files,err := os.ReadDir(dir)
    
	// Validamos si hay error
	if err != nil{
		return  nil,err
	}
    
	// Creamos la lista para almacenar servicios
	var services []Service
	
	// Recorremos cada archivo
	for _,file := range files{
        
		// Validamos que sea de extension .yaml
		if filepath.Ext(file.Name()) != ".yaml"{
			continue
		}

		// Obtenemos el valor que esta adentro del archivo
		data, err := os.ReadFile(
			filepath.Join(dir,file.Name()),
		)

		if err != nil {
			continue
		}
        
		// Instanciamos la variable que almaneca esa informacion
		var svc Service
	    
		// Parseamos la informacion
		if err := yaml.Unmarshal(data,&svc); err != nil{
			continue
		}
        
		// la agregamos a la lista
		services = append(services, svc)
	}

	return  services,nil
}