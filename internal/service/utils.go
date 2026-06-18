package service

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/K31NER/gofer.git/internal/config"
	"github.com/goccy/go-yaml"
)

var placeholderRegex = regexp.MustCompile(`\{\{(\d+)\}\}`)

func ResolveArgs(templateArgs []string, userArgs []string) []string {

	resolved := make([]string, len(templateArgs))

	for i, arg := range templateArgs {

		resolved[i] = placeholderRegex.ReplaceAllStringFunc(
			arg,
			func(match string) string {

				groups := placeholderRegex.FindStringSubmatch(match)

				index, err := strconv.Atoi(groups[1])
				if err != nil {
					return match
				}

				index--

				if index < 0 || index >= len(userArgs) {
					return match
				}

				return userArgs[index]
			},
		)
	}

	return resolved
}

// Función auxiliar para separar argumentos respetando comillas
func SplitArgs(linea string) ([]string, error) {
	
	// Validamos si esta vacia
	if linea == "" {
		return nil, nil 
	}

	r := csv.NewReader(bytes.NewBufferString(linea))
	r.Comma = ' '             
	r.LazyQuotes = true       
	r.TrimLeadingSpace = true 

	records, err := r.Read()
	if err != nil {
		return nil, err 
	}
	return records, nil
}

// Funcion para guardar el nuevo servicio en formaro yaml
func ServiceToYaml(s Service) error {
    
	// 1. Convierte el struct en yaml
	dataYAML, err := yaml.Marshal(&s)

	if err != nil {
		return  err
	}
    
	// 2. Definimos la ruta del archivo
	servicesDir := config.ServiceDir() // Ruta de almacenamiento de servicios
	fileName := fmt.Sprintf("%s.yaml",s.Name) // Nombre del nuevo servicio
	fullDir := filepath.Join(servicesDir, fileName) // Ruta completa
    
	// 3. Validamos que exista la carpeta
    err = os.MkdirAll(servicesDir, 0755) 
    
	if err != nil{
		return fmt.Errorf("error al crear el directorio de configuracion: %w", err)
	}

	// 4. Escribimos el yaml
	err = os.WriteFile(fullDir, dataYAML, 0644)
	if err != nil {
		return fmt.Errorf("error al escribir el archivo yaml: %w", err)
	}

	fmt.Printf("Servicio guardado exitosamente en: %s\n", fullDir)
	return  nil
}