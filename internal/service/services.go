package service

// Estructura basica de una automatizacion
type Service struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Exec        string   `yaml:"exec"`
	Args        []string `yaml:"args,omitempty"`
}