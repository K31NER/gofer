package service

import "fmt"

func FindByName(name string) (*Service, error) {

	// Cargamos todos los servicios
	services, err := LoadAll()

	if err != nil {
		return nil, err
	}
    
	// Recorremos la lista buscando el nombre
	for _, svc := range services {
		if svc.Name == name {
			return &svc, nil
		}
	}
    
	// Devolvemos si no encontramos comando
	return nil, fmt.Errorf(
		"Services '%s' not found",
		name,
	)
}