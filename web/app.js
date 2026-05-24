// Estado de la Aplicación
let activeSocket = null;
let activeProjectId = null;
let refreshInterval = null;

// Elementos del DOM
const projectsGrid = document.getElementById('projects-grid');
const totalProjectsEl = document.getElementById('total-projects');
const activeProjectsEl = document.getElementById('active-projects');
const logsPanel = document.getElementById('logs-panel');
const currentLogProject = document.getElementById('current-log-project');
const terminalOutput = document.getElementById('terminal-output');
const btnClearLogs = document.getElementById('btn-clear-logs');
const btnCopyLogs = document.getElementById('btn-copy-logs');

// Modal de Registro
const registerModal = document.getElementById('register-modal');
const btnOpenRegister = document.getElementById('btn-open-register');
const btnCloseRegister = document.getElementById('btn-close-register');
const btnCancelRegister = document.getElementById('btn-cancel-register');
const registerForm = document.getElementById('register-form');

// Modal de GGA
const ggaModal = document.getElementById('gga-modal');
const btnCloseGga = document.getElementById('btn-close-gga');
const btnCloseGgaOk = document.getElementById('btn-close-gga-ok');
const ggaProjectName = document.getElementById('gga-project-name');
const ggaStatusBadge = document.getElementById('gga-status-badge');
const ggaLogContent = document.getElementById('gga-log-content');

// Iniciar aplicación
document.addEventListener('DOMContentLoaded', () => {
  fetchProjects();
  setupEventListeners();
  // Refrescar estado general cada 5 segundos
  refreshInterval = setInterval(fetchProjects, 5000);
});

// Configurar Listeners
function setupEventListeners() {
  // Modal de registro
  btnOpenRegister.addEventListener('click', () => registerModal.classList.add('active'));
  btnCloseRegister.addEventListener('click', () => registerModal.classList.remove('active'));
  btnCancelRegister.addEventListener('click', () => registerModal.classList.remove('active'));
  registerForm.addEventListener('submit', handleRegisterSubmit);

  // Modal de GGA
  btnCloseGga.addEventListener('click', () => ggaModal.classList.remove('active'));
  btnCloseGgaOk.addEventListener('click', () => ggaModal.classList.remove('active'));

  // Terminal de logs
  btnClearLogs.addEventListener('click', () => {
    terminalOutput.innerHTML = '<div class="terminal-placeholder">Consola vaciada por el usuario.</div>';
  });

  btnCopyLogs.addEventListener('click', () => {
    const text = terminalOutput.innerText;
    navigator.clipboard.writeText(text).then(() => {
      const originalText = btnCopyLogs.innerText;
      btnCopyLogs.innerText = '¡Copiado!';
      setTimeout(() => btnCopyLogs.innerText = originalText, 1500);
    });
  });
}

// Obtener Proyectos del Backend
async function fetchProjects() {
  try {
    const res = await fetch('/api/projects');
    if (!res.ok) throw new Error('Error al conectar con la API de proyectos');
    const projects = await res.json();
    renderProjects(projects);
  } catch (error) {
    console.error(error);
    projectsGrid.innerHTML = `
      <div class="loading-state">
        <p style="color: var(--color-danger)">Error de conexión con el daemon de Launchadera.</p>
        <button class="btn btn-secondary btn-sm" onclick="fetchProjects()">Reintentar</button>
      </div>
    `;
  }
}

// Renderizar Tarjetas de Proyecto
function renderProjects(projects) {
  totalProjectsEl.innerText = projects.length;
  const runningCount = projects.filter(p => p.status === 'running').length;
  activeProjectsEl.innerText = runningCount;

  if (projects.length === 0) {
    projectsGrid.innerHTML = `
      <div class="loading-state">
        <p>No tenés repositorios registrados todavía.</p>
        <p style="font-size: 0.8rem; color: var(--text-muted)">Hacé clic arriba para crear tu primer contrato.</p>
      </div>
    `;
    return;
  }

  // Generar HTML para cada tarjeta
  const cardsHTML = projects.map(p => {
    const isRunning = p.status === 'running';
    const statusClass = isRunning ? 'status-running' : p.status === 'error' ? 'status-error' : 'status-stopped';
    const gitDirtyClass = p.git_status.dirty ? 'dirty' : 'clean';
    const gitDirtyText = p.git_status.dirty ? 'Cambios locales' : 'Limpio';
    
    // Crear botones para cada comando registrado
    const commandBadges = Object.keys(p.commands || {}).map(cmdKey => `
      <span class="command-badge" onclick="launchProject('${p.id}', '${cmdKey}', event)">
        ⚡ ${cmdKey}
      </span>
    `).join('');

    return `
      <div class="project-card ${statusClass} ${activeProjectId === p.id ? 'active-focus' : ''}" 
           onclick="focusProject('${p.id}', '${p.name}')">
        <div class="card-header">
          <div class="card-title-group">
            <h3>${p.name}</h3>
            <div class="card-path" title="${p.path}">${p.path}</div>
          </div>
          <div class="card-status-container">
            <span class="status-orb"></span>
            <a href="http://localhost:${p.port}" target="_blank" class="port-link" onclick="event.stopPropagation()">
              :${p.port} ↗
            </a>
          </div>
        </div>

        <div class="git-info">
          <div class="git-header">
            <span class="git-branch">🌿 ${p.git_status.branch}</span>
            <span class="git-badge ${gitDirtyClass}">${gitDirtyText}</span>
          </div>
          <div class="git-commit" title="${p.git_status.last}">
            💬 ${p.git_status.last}
          </div>
        </div>

        <div class="command-list">
          ${commandBadges}
        </div>

        <div class="card-actions">
          ${isRunning ? `
            <button class="btn btn-danger btn-sm" onclick="stopProject('${p.id}', event)">Detener</button>
          ` : `
            <button class="btn btn-primary btn-sm" onclick="launchProject('${p.id}', 'dev', event)">🚀 Lanzar</button>
          `}
          <button class="btn btn-warning btn-sm btn-gga" title="Ejecutar Auditoría GGA de Seguridad" onclick="runGgaAudit('${p.id}', '${p.name}', event)">
            🛡️
          </button>
          <button class="btn btn-secondary btn-sm" style="flex: 0 0 40px; padding: 0;" title="Desregistrar Proyecto" onclick="unregisterProject('${p.id}', event)">
            🗑️
          </button>
        </div>
      </div>
    `;
  }).join('');

  projectsGrid.innerHTML = cardsHTML;
}

// Enfocar un Proyecto y Conectar WebSocket de Logs
function focusProject(id, name) {
  if (activeProjectId === id && activeSocket) return; // Ya enfocado

  activeProjectId = id;
  currentLogProject.innerText = name;

  // Resaltar la tarjeta seleccionada en el frontend
  document.querySelectorAll('.project-card').forEach(card => {
    card.classList.remove('active-focus');
  });
  
  // Conectar WebSocket
  connectLogsWS(id);
}

// Conectar WebSocket
function connectLogsWS(id) {
  if (activeSocket) {
    activeSocket.close();
  }

  terminalOutput.innerHTML = '<div class="terminal-placeholder">Conectando con la consola...</div>';
  
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const wsUrl = `${protocol}//${window.location.host}/api/projects/logs?id=${id}`;
  
  activeSocket = new WebSocket(wsUrl);

  activeSocket.onopen = () => {
    terminalOutput.innerHTML = '';
  };

  activeSocket.onmessage = (event) => {
    appendLogLine(event.data);
  };

  activeSocket.onclose = () => {
    appendLogLine('\n[Conexión WebSocket cerrada con el proceso]\n');
    activeSocket = null;
  };

  activeSocket.onerror = (err) => {
    console.error('Error de WebSocket:', err);
    appendLogLine('\n[ERROR: Error en el canal de logs]\n');
  };
}

// Agregar línea de log a la consola
function appendLogLine(line) {
  const isAtBottom = terminalOutput.scrollHeight - terminalOutput.clientHeight <= terminalOutput.scrollTop + 50;
  
  // Limpiar placeholders iniciales si existen
  const placeholder = terminalOutput.querySelector('.terminal-placeholder');
  if (placeholder) {
    terminalOutput.innerHTML = '';
  }

  const span = document.createElement('span');
  span.innerHTML = formatAnsiEscapeCodes(line);
  terminalOutput.appendChild(span);

  // Auto-scroll si el usuario estaba abajo
  if (isAtBottom) {
    terminalOutput.scrollTop = terminalOutput.scrollHeight;
  }
}

// Formatear escape codes ANSI simples
function formatAnsiEscapeCodes(text) {
  // Escapar HTML básico
  let escaped = text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');

  // Reemplazar códigos de color comunes de consola (ANSI escape codes)
  const ansiMapping = {
    '\u001b[31m': '<span style="color: var(--color-danger)">', // Rojo
    '\u001b[32m': '<span style="color: var(--color-success)">', // Verde
    '\u001b[33m': '<span style="color: var(--color-warning)">', // Amarillo
    '\u001b[34m': '<span style="color: #60a5fa">', // Azul
    '\u001b[35m': '<span style="color: #c084fc">', // Magenta
    '\u001b[36m': '<span style="color: var(--color-accent)">', // Cian
    '\u001b[39m': '</span>', // Reset
    '\u001b[0m': '</span>',  // Reset general
  };

  for (const [key, value] of Object.entries(ansiMapping)) {
    escaped = escaped.replaceAll(key, value);
  }

  return escaped;
}

// Disparar animación de cohete volador
function triggerRocketAnimation(event) {
  if (!event || !event.clientX || !event.clientY) return;
  
  const rocket = document.createElement('div');
  rocket.innerText = '🚀';
  rocket.className = 'flying-rocket';
  
  // Posicionar en las coordenadas del cursor
  rocket.style.left = `${event.clientX - 20}px`;
  rocket.style.top = `${event.clientY - 20}px`;
  
  document.body.appendChild(rocket);
  
  // Limpiar elemento tras completar animación
  setTimeout(() => {
    rocket.remove();
  }, 1200);
}

// Acciones API
async function launchProject(id, cmdKey = 'dev', event) {
  if (event) {
    event.stopPropagation();
    triggerRocketAnimation(event);
  }
  focusProject(id, id); // Enfocar consola inmediatamente al lanzar
  
  try {
    const res = await fetch('/api/projects/launch', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id, command_key: cmdKey })
    });
    if (!res.ok) {
      const errText = await res.text();
      throw new Error(errText);
    }
    fetchProjects();
  } catch (error) {
    alert(`Error al lanzar proyecto: ${error.message}`);
  }
}

async function stopProject(id, event) {
  if (event) event.stopPropagation();
  try {
    const res = await fetch('/api/projects/stop', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id })
    });
    if (!res.ok) throw new Error(await res.text());
    fetchProjects();
  } catch (error) {
    alert(`Error al detener proyecto: ${error.message}`);
  }
}

async function unregisterProject(id, event) {
  if (event) event.stopPropagation();
  if (!confirm(`¿Estás seguro de que querés desregistrar el proyecto "${id}"? Esto no eliminará tus archivos locales.`)) {
    return;
  }
  
  try {
    const res = await fetch('/api/projects/unregister', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id })
    });
    if (!res.ok) throw new Error(await res.text());
    
    if (activeProjectId === id) {
      activeProjectId = null;
      currentLogProject.innerText = 'Seleccioná un proyecto';
      terminalOutput.innerHTML = '<div class="terminal-placeholder">Seleccioná un proyecto para ver sus logs.</div>';
      if (activeSocket) {
        activeSocket.close();
      }
    }
    fetchProjects();
  } catch (error) {
    alert(`Error al desregistrar: ${error.message}`);
  }
}

// Auditoría GGA
async function runGgaAudit(id, name, event) {
  if (event) event.stopPropagation();
  
  ggaProjectName.innerText = name;
  ggaStatusBadge.innerText = 'AUDITANDO...';
  ggaStatusBadge.className = 'gga-badge';
  ggaLogContent.innerText = 'Ejecutando script validate_gga.ps1 en el repositorio local. Esperá por favor...';
  ggaModal.classList.add('active');

  try {
    const res = await fetch('/api/projects/gga', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id })
    });
    
    const data = await res.json();
    
    if (data.success) {
      ggaStatusBadge.innerText = 'PASS (SEGURO)';
      ggaStatusBadge.classList.add('pass');
    } else {
      ggaStatusBadge.innerText = 'FAIL (VULNERABLE)';
      ggaStatusBadge.classList.add('fail');
    }
    ggaLogContent.innerText = data.output || 'Sin salida registrada en el script de auditoría.';
  } catch (error) {
    ggaStatusBadge.innerText = 'ERROR';
    ggaStatusBadge.classList.add('fail');
    ggaLogContent.innerText = `Error crítico de comunicación con el agente supervisor de GGA:\n${error.message}`;
  }
}

// Envío del formulario de registro
async function handleRegisterSubmit(event) {
  event.preventDefault();
  
  const path = document.getElementById('proj-path').value;
  const name = document.getElementById('proj-name').value;
  const port = parseInt(document.getElementById('proj-port').value) || 0;
  const command = document.getElementById('proj-command').value;

  const payload = {
    path,
    name,
    port,
    commands: command ? { dev: command } : {}
  };

  try {
    const res = await fetch('/api/projects/register', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });

    if (!res.ok) throw new Error(await res.text());

    registerModal.classList.remove('active');
    registerForm.reset();
    fetchProjects();
  } catch (error) {
    alert(`Error al registrar repositorio: ${error.message}`);
  }
}
