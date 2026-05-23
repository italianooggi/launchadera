package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"path/filepath"
	"sync"
)

// Project define el contrato de suscripción de un repositorio con la Launchadera.
type Project struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Path       string            `json:"path"`
	Port       int               `json:"port"`
	Commands   map[string]string `json:"commands"`
	GGAEnabled bool              `json:"gga_enabled"`
	GGAScript  string            `json:"gga_script"` // Ej: tools/validate_gga.ps1
}

// Config representa el índice centralizado de proyectos registrados en Launchadera.
type Config struct {
	Projects map[string]*Project `json:"projects"`
	mu       sync.Mutex
}

var (
	globalConfigPath = filepath.Join(os.Getenv("USERPROFILE"), ".gemini", "antigravity", "launchadera_index.json")
	globalConfig     = &Config{Projects: make(map[string]*Project)}
)

// LoadConfig lee el índice global desde el disco.
func LoadConfig() error {
	globalConfig.mu.Lock()
	defer globalConfig.mu.Unlock()

	// Crear el directorio si no existe
	dir := filepath.Dir(globalConfigPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("error al crear directorio de configuración: %w", err)
	}

	if _, err := os.Stat(globalConfigPath); os.IsNotExist(err) {
		// Inicializar archivo vacío
		empty := Config{Projects: make(map[string]*Project)}
		data, _ := json.MarshalIndent(empty, "", "  ")
		_ = ioutil.WriteFile(globalConfigPath, data, 0644)
		return nil
	}

	data, err := ioutil.ReadFile(globalConfigPath)
	if err != nil {
		return fmt.Errorf("error al leer index: %w", err)
	}

	var loaded Config
	if err := json.Unmarshal(data, &loaded); err != nil {
		return fmt.Errorf("error al desensamblar JSON de configuración: %w", err)
	}

	if loaded.Projects == nil {
		loaded.Projects = make(map[string]*Project)
	}
	globalConfig.Projects = loaded.Projects
	return nil
}

// SaveConfig persiste el índice global en disco.
func SaveConfig() error {
	globalConfig.mu.Lock()
	defer globalConfig.mu.Unlock()

	data, err := json.MarshalIndent(globalConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("error al serializar JSON de configuración: %w", err)
	}

	if err := ioutil.WriteFile(globalConfigPath, data, 0644); err != nil {
		return fmt.Errorf("error al guardar index: %w", err)
	}
	return nil
}

// RegisterProject registra o actualiza un proyecto en el índice global.
func RegisterProject(proj *Project) error {
	if proj.ID == "" {
		return fmt.Errorf("el ID del proyecto no puede estar vacío")
	}
	if proj.Path == "" {
		return fmt.Errorf("la ruta del proyecto no puede estar vacía")
	}

	// Verificar si el proyecto tiene un contrato local y mezclar la información
	localContractPath := filepath.Join(proj.Path, "launchadera.json")
	if _, err := os.Stat(localContractPath); err == nil {
		localProj, err := ReadLocalContract(proj.Path)
		if err == nil {
			if proj.Name == "" {
				proj.Name = localProj.Name
			}
			if len(proj.Commands) == 0 {
				proj.Commands = localProj.Commands
			}
			proj.GGAEnabled = localProj.GGAEnabled
			proj.GGAScript = localProj.GGAScript
			if proj.Port == 0 && localProj.Port != 0 {
				proj.Port = localProj.Port
			}
		}
	}

	if proj.Name == "" {
		proj.Name = filepath.Base(proj.Path)
	}

	// Si no tiene puerto asignado, encontrar uno libre.
	if proj.Port == 0 {
		freePort, err := FindFreePort(3000, 4000)
		if err != nil {
			return fmt.Errorf("no se pudo asignar un puerto automático: %w", err)
		}
		proj.Port = freePort
	}

	// Escribir/Actualizar el contrato local en el directorio del proyecto
	_ = WriteLocalContract(proj)

	globalConfig.mu.Lock()
	globalConfig.Projects[proj.ID] = proj
	globalConfig.mu.Unlock()

	return SaveConfig()
}

// UnregisterProject remueve un proyecto de la persistencia global.
func UnregisterProject(id string) error {
	globalConfig.mu.Lock()
	delete(globalConfig.Projects, id)
	globalConfig.mu.Unlock()
	return SaveConfig()
}

// GetProjects devuelve una copia de los proyectos registrados.
func GetProjects() []*Project {
	globalConfig.mu.Lock()
	defer globalConfig.mu.Unlock()

	list := make([]*Project, 0, len(globalConfig.Projects))
	for _, p := range globalConfig.Projects {
		list = append(list, p)
	}
	return list
}

// FindFreePort busca el primer puerto libre a partir de startPort en adelante.
func FindFreePort(startPort, endPort int) (int, error) {
	for port := startPort; port <= endPort; port++ {
		addr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			continue
		}
		l, err := net.ListenTCP("tcp", addr)
		if err != nil {
			// El puerto está en uso
			continue
		}
		_ = l.Close()
		return port, nil
	}
	return 0, fmt.Errorf("no se encontraron puertos libres en el rango %d-%d", startPort, endPort)
}

// ReadLocalContract lee el archivo launchadera.json del repositorio del proyecto.
func ReadLocalContract(projPath string) (*Project, error) {
	path := filepath.Join(projPath, "launchadera.json")
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var proj Project
	if err := json.Unmarshal(data, &proj); err != nil {
		return nil, err
	}
	return &proj, nil
}

// WriteLocalContract escribe el archivo launchadera.json en el repositorio del proyecto.
func WriteLocalContract(proj *Project) error {
	path := filepath.Join(proj.Path, "launchadera.json")
	data, err := json.MarshalIndent(proj, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(path, data, 0644)
}
