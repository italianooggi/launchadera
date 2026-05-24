package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

//go:embed web/*
var webFiles embed.FS

func main() {
	log.Println("Iniciando Launchadera...")

	// 1. Cargar configuración e índice de proyectos
	if err := LoadConfig(); err != nil {
		log.Fatalf("Error crítico al cargar configuración: %v", err)
	}
	DeduplicatePorts()

	// 2. Preparar sistema de archivos estático embebido para la interfaz Web
	webSub, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatalf("Error crítico al inicializar archivos embebidos de UI: %v", err)
	}
	fileServer := http.FileServer(http.FS(webSub))

	// 3. Configurar enrutamiento principal (Rutas API + Frontend)
	apiHandler := setupAPI()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// CORS simple para desarrollo local
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}
		
		fileServer.ServeHTTP(w, r)
	})

	// 4. Capturar señales de salida para un apagado seguro (Graceful Shutdown)
	// Así prevenimos dejar puertos bloqueados por procesos huérfanos
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		
		fmt.Println("\nDeteniendo todos los servicios activos en Launchadera...")
		projects := GetProjects()
		for _, p := range projects {
			rp := GetRunningProcess(p.ID)
			if rp.Status == "running" {
				fmt.Printf("Matando proceso de %s...\n", p.Name)
				_ = rp.Stop()
			}
		}
		os.Exit(0)
	}()

	// 5. Encender el servidor
	port := ":9090"
	fmt.Printf("========================================================\n")
	fmt.Printf("   Launchadera activa en: http://localhost%s\n", port)
	fmt.Printf("   Índice global guardado en:\n   %s\n", globalConfigPath)
	fmt.Printf("========================================================\n")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Error al encender el servidor HTTP: %v", err)
	}
}
