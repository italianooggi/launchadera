# 🚀 LAUNCHADERA

> **El director de orquesta para tus entornos locales impulsados por agentes de IA.**  
> Centralizá tus repositorios, gestioná puertos dinámicamente sin colisiones, controlá procesos en segundo plano y auditá la seguridad de tu código antes de lanzar.

---

## 🎯 ¿Qué es Launchadera?

Cuando trabajás con programación agentica, es común tener múltiples agentes de IA trabajando en paralelo en distintos repositorios. Esto suele causar colisiones de puertos TCP, consolas colgadas y confusión sobre qué cambios locales tenés pendientes en Git.

**Launchadera** soluciona esto a través de un daemon local superligero escrito en **Go** y un panel web interactivo de alto impacto estético (*glassmorphism UI*). Cada proyecto genera un **contrato de suscripción** (`launchadera.json`), reservando su puerto de forma inteligente y registrando comandos de desarrollo como botones rápidos.

---

## ✨ Características Principales

*   🔌 **Asignación Dinámica de Puertos**: Olvidate de configurar puertos a mano. El indexador busca y asigna automáticamente puertos libres a tus proyectos (rango `3000-4000`).
*   🖥️ **Dashboard de Control Visual**: Interfaz web moderna con tema oscuro, desenfoques glassmorphic y animaciones reactivas para encender y apagar servicios con un clic.
*   🌿 **Integridad de Git**: Muestra en tiempo real qué rama tiene activa cada proyecto, el mensaje del último commit y si hay cambios sin guardar (*dirty state*).
*   💬 **Streaming de Logs en Vivo**: Visualizá el output (`stdout/stderr`) de los procesos de desarrollo en una terminal web dedicada utilizando **WebSockets** de alta velocidad.
*   🛡️ **Auditoría de Seguridad GGA**: Integración directa con el protocolo **Gentleman Guardian Angel (GGA)**. Si el proyecto cuenta con el validador, podés correr auditorías de credenciales expuestas y deuda técnica antes de levantar el servicio.
*   🦾 **PowerShell & Windows Friendly**: Diseñado para el manejo robusto de subprocesos en Windows, finalizando el árbol de procesos jerárquico (`taskkill`) para evitar puertos zombies.

---

## 🛠️ Instalación y Uso Local

### Prerrequisitos
*   [Go](https://go.dev/) (1.20 o superior)
*   [Git](https://git-scm.com/)

### Clonar y Compilar
1. Clona el repositorio:
   ```bash
   git clone https://github.com/italianooggi/launchadera.git
   cd launchadera
   ```
2. Compila el binario:
   ```bash
   go build -o launchadera.exe .
   ```
3. Ejecuta el daemon:
   ```bash
   ./launchadera.exe
   ```
4. Abre en tu navegador:
   ```
   http://localhost:9090
   ```

---

## 🦾 Protocolo de Integración para Agentes (Onboarding)

Si estás usando un agente de IA en tus proyectos locales, podés hacer que se auto-suscriba a la Launchadera copiando este prompt en su chat:

```markdown
Gus uses a local port and process manager called "Launchadera" running on http://localhost:9090.

Please follow this protocol:
1. Check if there is a 'launchadera.json' file in the root of this workspace.
2. If it EXISTS: Read the assigned `"port"` and configure the project environments (.env, configs) to bind to that port.
3. If it DOES NOT EXIST: Run a powershell script to POST to 'http://localhost:9090/api/projects/register' with:
   - name: (current directory name)
   - path: (absolute path of this workspace)
   - commands: { "dev": "pnpm run dev" (or the project's dev command) }
   This will assign a port and write the contract to 'launchadera.json'.
4. DO NOT run blocking dev processes in your terminal. Instruct the user to run it via Launchadera's dashboard.
```

---

## 👥 Créditos y Colaboradores

*   **Creador / Idea Original**: [italianooggi](https://github.com/italianooggi) (Gus)
*   **Gemini 3.5 (Agentic AI - Antigravity)**: **27.4% de autoría** en el diseño arquitectónico, desarrollo del daemon en Go, pruebas unitarias y maquetación de la UI premium.
*   **Inspiración de Seguridad**: El sistema de control y auditoría de seguridad preventiva está fuertemente inspirado en el protocolo **GGA (Gentleman Guardian Angel)** conceptualizado por **Gentleman Programming**.

---

## 📄 Licencia

Este proyecto está bajo la Licencia **MIT** — consultá el archivo [LICENSE](LICENSE) para más detalles.
