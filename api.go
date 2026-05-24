package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Permitir conexiones desde cualquier origen local
	},
}

type ProjectStatusResponse struct {
	*Project
	Status    string    `json:"status"`
	GitStatus GitStatus `json:"git_status"`
}

type GitStatus struct {
	Branch string `json:"branch"`
	Dirty  bool   `json:"dirty"`
	Last   string `json:"last"`
}

// getGitStatus obtiene el estado actual del repositorio local.
func getGitStatus(path string) GitStatus {
	status := GitStatus{Branch: "Sin Git", Dirty: false, Last: "No commits"}

	// Verificar si el path existe
	if _, err := os.Stat(filepath.Join(path, ".git")); os.IsNotExist(err) {
		return status
	}

	// Nombre de la rama activa
	cmdBranch := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmdBranch.Dir = path
	if out, err := cmdBranch.Output(); err == nil {
		status.Branch = strings.TrimSpace(string(out))
	}

	// Cambios locales sin commitear (dirty)
	cmdDirty := exec.Command("git", "status", "--porcelain")
	cmdDirty.Dir = path
	if out, err := cmdDirty.Output(); err == nil {
		status.Dirty = len(strings.TrimSpace(string(out))) > 0
	}

	// Último commit mensaje
	cmdLast := exec.Command("git", "log", "-1", "--format=%s")
	cmdLast.Dir = path
	if out, err := cmdLast.Output(); err == nil {
		status.Last = strings.TrimSpace(string(out))
	}

	return status
}

// validateCommand previene inyecciones peligrosas de comandos en la máquina.
func validateCommand(cmdStr string) error {
	forbidden := []string{
		"del ", "rmdir", "erase", "format", "mkfs", "rm -",
		"drop database", "shutdown", "reboot",
	}
	lower := strings.ToLower(cmdStr)
	for _, kw := range forbidden {
		if strings.Contains(lower, kw) {
			return fmt.Errorf("comando bloqueado por seguridad: contiene término sospechoso %q", kw)
		}
	}
	return nil
}

// setupAPI define las rutas del servidor.
func setupAPI() http.Handler {
	mux := http.NewServeMux()

	// REST API Endpoints
	mux.HandleFunc("/api/projects", handleProjects)
	mux.HandleFunc("/api/projects/register", handleRegister)
	mux.HandleFunc("/api/projects/unregister", handleUnregister)
	mux.HandleFunc("/api/projects/launch", handleLaunch)
	mux.HandleFunc("/api/projects/stop", handleStop)
	mux.HandleFunc("/api/projects/gga", handleGGAAudit)

	// WebSockets log stream
	mux.HandleFunc("/api/projects/logs", handleLogsWS)

	return mux
}

func handleProjects(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	projects := GetProjects()
	resp := make([]ProjectStatusResponse, len(projects))

	for i, p := range projects {
		rp := GetRunningProcess(p.ID)
		resp[i] = ProjectStatusResponse{
			Project:   p,
			Status:    rp.Status,
			GitStatus: getGitStatus(p.Path),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req Project
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if req.ID == "" {
		// Generar ID simple si no existe
		req.ID = strings.ToLower(req.Name)
		if req.ID == "" {
			req.ID = strings.ToLower(filepath.Base(req.Path))
		}
	}

	// Validar comandos registrados
	for cmdKey, cmdVal := range req.Commands {
		if err := validateCommand(cmdVal); err != nil {
			http.Error(w, fmt.Sprintf("Error en comando %q: %v", cmdKey, err), http.StatusBadRequest)
			return
		}
	}

	if err := RegisterProject(&req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"success": true}`))
}

func handleUnregister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Detener proceso primero si está corriendo
	rp := GetRunningProcess(req.ID)
	if rp.Status == "running" {
		_ = rp.Stop()
	}

	if err := UnregisterProject(req.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"success": true}`))
}

func handleLaunch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID         string `json:"id"`
		CommandKey string `json:"command_key"` // Ej: "dev"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Obtener proyecto
	globalConfig.mu.Lock()
	proj, ok := globalConfig.Projects[req.ID]
	globalConfig.mu.Unlock()

	if !ok {
		http.Error(w, "Proyecto no encontrado en el índice", http.StatusNotFound)
		return
	}

	cmdStr, exists := proj.Commands[req.CommandKey]
	if !exists {
		// Por defecto intentar correr pnpm run dev o npm run dev
		cmdStr = "pnpm run dev"
		if len(proj.Commands) > 0 {
			// Si tiene otros comandos, tomar el primero disponible
			for _, v := range proj.Commands {
				cmdStr = v
				break
			}
		}
	}

	if err := validateCommand(cmdStr); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rp := GetRunningProcess(proj.ID)
	rp.broadcast(fmt.Sprintf("=== Lanzando proceso: %q ===\n", cmdStr))
	if err := rp.Start(proj.Path, cmdStr, proj.Port); err != nil {
		rp.broadcast(fmt.Sprintf("ERROR al arrancar proceso: %v\n", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"success": true}`))
}

func handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	rp := GetRunningProcess(req.ID)
	if err := rp.Stop(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"success": true}`))
}

func handleGGAAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	globalConfig.mu.Lock()
	proj, ok := globalConfig.Projects[req.ID]
	globalConfig.mu.Unlock()

	if !ok {
		http.Error(w, "Proyecto no encontrado", http.StatusNotFound)
		return
	}

	scriptPath := proj.GGAScript
	if scriptPath == "" {
		scriptPath = filepath.Join("tools", "validate_gga.ps1")
	}

	fullScriptPath := filepath.Join(proj.Path, scriptPath)
	if _, err := os.Stat(fullScriptPath); os.IsNotExist(err) {
		http.Error(w, fmt.Sprintf("Script de auditoría GGA no encontrado en: %s", scriptPath), http.StatusNotFound)
		return
	}

	// Ejecutar auditoría GGA
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", fullScriptPath)
	cmd.Dir = proj.Path

	out, err := cmd.CombinedOutput()
	success := err == nil

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"output":  string(out),
	})
}

func handleLogsWS(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("id")
	if projectID == "" {
		http.Error(w, "ID de proyecto requerido", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error de upgrade WebSocket: %v", err)
		return
	}
	defer conn.Close()

	rp := GetRunningProcess(projectID)

	// Enviar logs históricos primero
	lines := rp.Logs.GetLines()
	for _, line := range lines {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
			return
		}
	}

	// Registrar listener para streaming en vivo
	ch := make(chan string, 100)
	rp.RegisterListener(ch)
	defer rp.UnregisterListener(ch)

	// Goroutine para leer del socket (evitar socket leaks)
	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	// Enviar nuevas líneas del proceso
	for line := range ch {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
			break
		}
	}
}
