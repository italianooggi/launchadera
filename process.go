package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
)

// ProcessLogBuffer representa un buffer circular de logs en memoria.
type ProcessLogBuffer struct {
	lines []string
	max   int
	mu    sync.Mutex
}

func NewProcessLogBuffer(max int) *ProcessLogBuffer {
	return &ProcessLogBuffer{
		lines: make([]string, 0, max),
		max:   max,
	}
}

func (b *ProcessLogBuffer) Append(line string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.lines) >= b.max {
		b.lines = b.lines[1:]
	}
	b.lines = append(b.lines, line)
}

func (b *ProcessLogBuffer) GetLines() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	copied := make([]string, len(b.lines))
	copy(copied, b.lines)
	return copied
}

// RunningProcess representa un proceso de sistema en ejecución para un proyecto.
type RunningProcess struct {
	ProjectID  string
	Cmd        *exec.Cmd
	Logs       *ProcessLogBuffer
	Status     string // "running", "stopped", "error"
	mu         sync.Mutex
	listeners  map[chan string]bool
	listenerMu sync.Mutex
}

// Global Process Manager
type ProcessManager struct {
	processes map[string]*RunningProcess
	mu        sync.Mutex
}

var pm = &ProcessManager{
	processes: make(map[string]*RunningProcess),
}

func GetRunningProcess(projectID string) *RunningProcess {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	rp, exists := pm.processes[projectID]
	if !exists {
		rp = &RunningProcess{
			ProjectID: projectID,
			Status:    "stopped",
			Logs:      NewProcessLogBuffer(1000),
			listeners: make(map[chan string]bool),
		}
		pm.processes[projectID] = rp
	}
	return rp
}

// StartProcess inicia un comando para el proyecto dado.
func (rp *RunningProcess) Start(projPath, cmdStr string, port int) error {
	rp.mu.Lock()
	defer rp.mu.Unlock()

	if rp.Status == "running" {
		return fmt.Errorf("el proceso ya se encuentra en ejecución")
	}

	// Limpieza de comandos: PowerShell 5.1 no soporta &&, lo reemplazamos por ;
	cmdStrClean := strings.ReplaceAll(cmdStr, " && ", "; ")
	cmdStrClean = strings.ReplaceAll(cmdStrClean, "&&", ";")

	// Ejecutar en Windows usando PowerShell
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", cmdStrClean)
	cmd.Dir = projPath
	cmd.Env = append(os.Environ(), fmt.Sprintf("PORT=%d", port))

	// Capturar stdout y stderr juntos
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("error al obtener pipe de salida estándar: %w", err)
	}
	cmd.Stderr = cmd.Stdout // Redirigir stderr a stdout

	// Iniciar proceso
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("error al iniciar comando: %w", err)
	}

	rp.Cmd = cmd
	rp.Status = "running"

	// Goroutine para leer logs
	go rp.readLogs(stdoutPipe)

	return nil
}

func (rp *RunningProcess) readLogs(pipe io.ReadCloser) {
	reader := bufio.NewReader(pipe)
	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			rp.Logs.Append(line)
			rp.broadcast(line)
		}
		if err != nil {
			break
		}
	}
	_ = pipe.Close()

	// Esperar que termine el comando para limpiar estados
	_ = rp.Cmd.Wait()

	rp.mu.Lock()
	rp.Status = "stopped"
	rp.Cmd = nil
	rp.mu.Unlock()

	rp.broadcast("=== Proceso finalizado ===\n")
}

// Stop detiene el proceso en ejecución matando todo el árbol de procesos en Windows.
func (rp *RunningProcess) Stop() error {
	rp.mu.Lock()
	cmd := rp.Cmd
	status := rp.Status
	rp.mu.Unlock()

	if status != "running" || cmd == nil || cmd.Process == nil {
		return fmt.Errorf("el proceso no está en ejecución")
	}

	// Usamos taskkill /F /T /PID para forzar y matar todo el árbol en Windows
	killCmd := exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid))
	
	// Configuración especial para ocultar la ventana en Windows si fuera necesario
	killCmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}

	if err := killCmd.Run(); err != nil {
		// Caída alternativa si taskkill falla por alguna razón
		_ = cmd.Process.Kill()
		return fmt.Errorf("falló taskkill (se intentó Kill() directo): %w", err)
	}

	return nil
}

// Broadcast envía una línea de log a todos los clientes WebSocket conectados.
func (rp *RunningProcess) broadcast(line string) {
	rp.listenerMu.Lock()
	defer rp.listenerMu.Unlock()
	for ch := range rp.listeners {
		select {
		case ch <- line:
		default:
			// Si el cliente no lee lo suficientemente rápido, omitir para no bloquear
		}
	}
}

// RegisterListener agrega un canal de salida para transmitir logs en vivo.
func (rp *RunningProcess) RegisterListener(ch chan string) {
	rp.listenerMu.Lock()
	rp.listeners[ch] = true
	rp.listenerMu.Unlock()
}

// UnregisterListener elimina un canal de salida de los suscriptores de logs.
func (rp *RunningProcess) UnregisterListener(ch chan string) {
	rp.listenerMu.Lock()
	delete(rp.listeners, ch)
	rp.listenerMu.Unlock()
}
