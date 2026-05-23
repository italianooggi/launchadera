# Agentic Onboarding: Integración con Launchadera

¡Hola! Estás trabajando en un entorno local desarrollado por Gus. En esta máquina, los puertos y procesos de desarrollo se gestionan a través de **Launchadera**, un daemon centralizado que corre en `http://localhost:9090`.

Sigue obligatoriamente este protocolo para integrarte con el sistema de puertos y evitar bloquear la terminal del usuario:

---

## 1. Verificación del Contrato de Puerto

Revisa si existe el archivo `launchadera.json` en la raíz de este proyecto:

*   **Si EXISTE**: Lee el archivo. Configura la aplicación o los archivos de entorno (ej. `.env`, `config.yaml`, etc.) para usar el puerto definido en la clave `"port"`.
*   **Si NO EXISTE**: Debes registrar el proyecto inmediatamente en Launchadera para obtener un puerto asignado dinámicamente.

---

## 2. Cómo Autoregistrarse en Launchadera (Script para Agentes)

Si el archivo `launchadera.json` no existe, ejecuta el siguiente comando en PowerShell para registrar el proyecto y obtener tu puerto asignado:

```powershell
# Obtener datos del proyecto
$projectName = (Get-Item .).Name
$projectPath = (Get-Item .).FullName.Replace('\', '/')
$devCommand = "pnpm run dev" # Ajustá según el package.json o entorno (ej: "go run .")

# Crear el payload
$body = @{
    name = $projectName
    path = $projectPath
    commands = @{
        dev = $devCommand
    }
} | ConvertTo-Json

# Registrar en el Daemon
$response = Invoke-RestMethod -Uri "http://localhost:9090/api/projects/register" -Method Post -Body $body -ContentType "application/json"
Write-Output "Proyecto registrado con éxito en Launchadera."
```

Esto creará automáticamente el archivo `launchadera.json` en la raíz del proyecto. Lee ese archivo generado para ver qué puerto te fue asignado.

---

## 3. Registro de Comandos Especiales

Si creas comandos adicionales que sean útiles para el usuario (por ejemplo: `migrate`, `seed`, `test`, `build`), agrégalos en la clave `"commands"` del contrato `launchadera.json` o actualiza el registro con un POST a `http://localhost:9090/api/projects/register`.
Esto creará automáticamente botones interactivos en el Dashboard de Launchadera para que el usuario pueda ejecutarlos con un clic.

---

## 4. Regla de Oro: Procesos en Segundo Plano

**NO ejecutes servidores persistentes en tu terminal** (ej: no dejes corriendo `pnpm run dev` en un comando de terminal que bloquee la sesión del agente). 

Una vez configurado el proyecto y registrado en Launchadera, indícale al usuario:
> *"Ya configuré el puerto `:XXXX` en el archivo `launchadera.json`. Podés levantar el servidor de desarrollo haciendo clic en **Lanzar** en tu panel de Launchadera (http://localhost:9090)."*
