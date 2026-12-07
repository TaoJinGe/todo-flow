<p align="center">
  <a href="./README.md">简体中文（默认）</a> ·
  <a href="./README.en.md">English</a> ·
  <b>Español</b> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

# Todo Flow

> Aplicación de escritorio para tareas y gestión del tiempo personal con enfoque offline-first. Arquitectura de información inspirada en TickTick; marca, diseño e implementación independientes.

Todo Flow usa SQLite local como fuente de verdad, por lo que funciona por completo sin conexión. Para usar varios dispositivos, puede conectarse a un servidor de sincronización autoalojado en Go + PostgreSQL. La aplicación de escritorio está construida con Wails 3 y Vue 3; la verificación principal se realizó en Windows 10 (19045), y Windows 10/11 son las plataformas objetivo.

## Funciones

### Tareas y organización

- Tareas, subtareas, etiquetas, prioridad, fechas y horas, reglas de repetición, recordatorios, archivos adjuntos y papelera.
- Vistas de lista y tablero: orden manual mediante arrastrar y soltar en las listas; agrupación en varias columnas, movimiento entre columnas mediante arrastrar y soltar y ancho de columna ajustable en los tableros.
- Calendario: vistas de día, semana y mes; marcas de calendario lunar y festivos; arrastrar tareas para reprogramarlas.
- Cuatro cuadrantes: agrupación automática por prioridad y fecha de vencimiento, con anulación manual opcional del cuadrante.
- Vistas integradas de Hoy, Bandeja de entrada, Próximos 7 días y Completadas; listas y carpetas personalizadas.

### Integración con el escritorio

- Atajos globales: `Ctrl+Shift+Space` por defecto para mostrar u ocultar la ventana principal; la combinación puede grabarse de nuevo en Ajustes. El registro de la combinación detecta conflictos y, si falla, revierte a la última configuración válida.
- Bandeja del sistema, comportamiento al cerrar y minimizar la ventana, inicio automático y modo de instancia única.

### Centro de ajustes

- 13 secciones: General, Inicio, Ventana, Atajos, Apariencia, Tareas, Fecha y hora, Notificaciones, Enfoque, Sincronización, Datos, Actualización y Acerca de («Acerca de» es una página informativa de solo lectura; las otras 12 secciones contienen ajustes persistentes).
- Los ajustes se guardan en SQLite y los aplica la capa de plataforma; los elementos que requieren reinicio se indican en la interfaz.

### Enfoque, hábitos y estadísticas

- Temporizador de enfoque: Pomodoro, cronómetro y cuenta atrás.
- Registro de hábitos y tendencias estadísticas.

### Datos

- Copia de seguridad y restauración; exportación JSON, CSV e ICS; importación de JSON genérico e ICS, además de CSV de TickTick; registros de diagnóstico redactados.

### Sincronización

- Servidor de sincronización autoalojado opcional en Go + PostgreSQL; sincronización incremental entre dispositivos; configuración de despliegue con Docker Compose.

### Cliente web

- El mismo frontend Vue se ejecuta en el navegador con almacenamiento local IndexedDB y sincronización mediante tu servidor autoalojado.
- Incluye inicio de sesión/registro, tareas, listas, tablero, búsqueda, enfoque, hábitos, estadísticas y cinco idiomas. Las funciones exclusivas del escritorio (atajos, bandeja, copias, actualizaciones, adjuntos) se ocultan o se indican como no disponibles.
- Compila y aloja los archivos estáticos con `cd frontend && npm run build`; consulta [docs/web-client.md](docs/web-client.md).

### Idiomas de la interfaz

- Chino simplificado, inglés, español, chino tradicional y japonés.
- Los cinco idiomas (chino simplificado, inglés, español, chino tradicional y japonés) incluyen la traducción completa de la interfaz; cualquier clave faltante se muestra en chino simplificado.

## Tecnologías

| Capa | Tecnología |
| --- | --- |
| Shell de escritorio | Wails 3.1.0 (WebView del sistema; no Electron) |
| Lenguaje de escritorio | Go 1.26 |
| Frontend | Vue 3 + TypeScript + Vite (Pinia, Vue Router, Vue I18n) |
| Almacenamiento local | SQLite (modernc.org/sqlite, Go puro, sin CGO) |
| Servidor de sincronización | Go 1.26 + Gin + PostgreSQL |
| Modelo de sincronización | Outbox incremental, cursor de secuencia del servidor, LWW por registro, lápidas |

## Instalación y ejecución

### Instalar desde Releases (Windows)

Todo Flow tiene como plataformas objetivo Windows 10/11; la verificación principal se realizó en Windows 10 (19045). Requiere WebView2 Runtime (normalmente incluido en Windows 11).

Descarga el instalador o la versión portable desde [GitHub Releases](https://github.com/TaoJinGe/todo-flow/releases). La versión oficial viene definida por los archivos adjuntos que aparezcan realmente en la página de Releases. Los scripts de empaquetado del repositorio pueden generar un instalador NSIS y un ZIP portable; los nombres exactos, la versión y su disponibilidad dependen de esa página. Si todavía no existe una versión oficial, compila desde el código fuente. Si la página ofrece `SHA256SUMS.txt`, puedes verificar la descarga con él.

macOS y Linux no se han verificado en la máquina de desarrollo; este README no ofrece paquetes de instalación para ellos.

### Compilar desde el código fuente

Requisitos: Go 1.26, Node.js 24 con npm y Wails CLI v3.1.0. En Windows también se necesita WebView2.

Ejecuta desde la raíz del repositorio en PowerShell:

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0

cd frontend
npm ci
cd ..

wails3 generate bindings -ts -i

cd frontend
npm run build
cd ..

New-Item -ItemType Directory -Force bin | Out-Null
go build -tags production -ldflags "-X main.version=0.1.0" -o bin/todoflow.exe .
```

Los bindings se generan primero, después se compila el frontend y por último el binario Go; este orden coincide con CI. `task build:desktop` encapsula los mismos pasos. El resultado es `bin/todoflow.exe`.

### Pruebas

```powershell
go test ./...
cd frontend
npm run typecheck
npm run test
```

También puedes ejecutar `task test`, que lanza las pruebas de Go y después la comprobación de tipos y las pruebas unitarias del frontend.

## Despliegue propio del servidor

La sincronización es opcional. Consulta las variables de entorno, los endpoints, las migraciones, la seguridad y el estado de verificación en [docs/server-deployment.md](./docs/server-deployment.md).

Arranque mínimo con Docker Compose:

```bash
cd docker
cp .env.example .env
docker compose up -d
```

Antes de arrancar, edita `.env` y define `POSTGRES_PASSWORD` y `JWT_SECRET` (al menos 32 caracteres). Usa caracteres seguros para URL en la contraseña de la base de datos, por ejemplo `openssl rand -hex 24`.

Nota: Docker no estaba instalado en la máquina de desarrollo. `docker build` y `docker compose up` no se han verificado localmente; el archivo Compose y el Dockerfile de `docker/` son documentación de configuración de despliegue. Valida migraciones, registro/inicio de sesión, push/pull y copia/restauración en un entorno de prueba antes del primer despliegue en producción. El comportamiento específico de PostgreSQL ha superado pruebas de integración con PostgreSQL 16.14; la sincronización real entre dos dispositivos con la aplicación de escritorio y una base de datos real no se ha verificado.

## Datos y privacidad

- El modo local no requiere iniciar sesión. En Windows, los datos se guardan en `%LOCALAPPDATA%\TodoFlow`; los archivos adjuntos y las copias de seguridad están en el mismo directorio de datos.
- Los tokens de sincronización y otras credenciales usan el almacenamiento seguro del sistema. Windows usa DPAPI del usuario actual; otras plataformas recurren a un archivo con permisos 0600, una limitación de plataforma documentada.
- No hay telemetría ni informes de analítica de terceros. Por defecto no se sube ningún dato de usuario a los autores del proyecto. Al activar la sincronización, los datos se envían únicamente al servidor autoalojado que configure el usuario.
- Los registros del servidor solo incluyen método, ruta, código de estado, duración e IP del cliente; no registran cuerpos de solicitud, contraseñas, tokens ni contenido de tareas.
- Los registros de diagnóstico se generan y redactan localmente; solo salen del dispositivo cuando el usuario los exporta.
- Las bases de datos, los archivos adjuntos y las copias de seguridad contienen datos personales. Protégelos y no los confirmes en el control de versiones.

## Estructura del proyecto

```text
todo-flow/
├─ app/           # Escritorio Go: plataforma, servicios, repositorios SQLite, sincronización, recordatorios, copias
├─ frontend/      # Frontend Vue 3 + TypeScript y textos localizados
├─ server/        # Servidor de sincronización Go + Gin (módulo Go independiente)
├─ docker/        # Dockerfile, Compose y notas de despliegue del servidor
├─ docs/          # Arquitectura, protocolo de sincronización, despliegue, publicación y normas
├─ build/         # Recursos de compilación de Wails y scripts de empaquetado por plataforma
├─ main.go        # Punto de entrada del escritorio
├─ Taskfile.yml   # Tareas de compilación, pruebas y empaquetado
└─ go.mod
```

## Normas de desarrollo y documentación

- [AGENTS.md](./AGENTS.md): punto de entrada para agentes a nivel de proyecto; define la lectura de reglas e índices y la escritura de índices.
- [docs/AI_SYSTEM_RULES.md](./docs/AI_SYSTEM_RULES.md): archivo único de reglas para índices, TODO y flujo de desarrollo.
- [docs/architecture.md](./docs/architecture.md): pila tecnológica real, capacidades verificadas, diferencias de plataforma y limitaciones.

Otros documentos: [protocolo de sincronización](./docs/sync-protocol.md), [despliegue del servidor](./docs/server-deployment.md), [contrato del frontend](./docs/frontend-contract.md) y [proceso de publicación](./docs/release-guide.md). Si la documentación y el código no coinciden, prevalecen el código real y el documento de arquitectura.

## Compilación y CI

El [flujo CI](./.github/workflows/ci.yml) de GitHub Actions se ejecuta en pushes a `main` y en pull requests dirigidos a `main`: pruebas y comprobaciones estáticas de Go, pruebas del servidor, comprobación de tipos/pruebas/compilación del frontend y compilación del escritorio en Windows. Este README no muestra ninguna insignia de estado que no se haya ejecutado realmente.

## Licencia

Este proyecto usa la licencia MIT; consulta [LICENSE](./LICENSE).

La lista de dependencias de terceros y sus licencias está en la [tabla de dependencias de docs/architecture.md](./docs/architecture.md#8-依赖与许可证); se revisa con `go list -m all` y `npm ls` antes de publicar. TickTick / 滴答清单 es una marca de su respectivo titular; este proyecto solo se inspira en su arquitectura de información pública y no tiene relación con él.
