[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.0/docs/releases/v0.1.0/README.ja.md)

# Todo Flow v0.1.0

Primera versión estable: aplicación de escritorio para Windows centrada en tareas y gestión del tiempo, offline-first, con servidor de sincronización autoalojado opcional.

## Novedades

- **Tareas**: título, notas Markdown, prioridad, etiquetas, subtareas, adjuntos, recordatorios y repetición.
- **Secciones personalizadas**: crea secciones dentro de una lista; la vista de lista agrupa por sección y las columnas del tablero son secciones; permite renombrar, eliminar y arrastrar entre secciones.
- **Vistas**: Bandeja de entrada, Hoy, Próximos 7 días, Calendario, Cuadrantes, Tablero, Enfoque, Hábitos, Estadísticas, Búsqueda y Papelera.
- **Detalle de tarea**: panel flotante con calendario mensual propio (hoy / mañana / próximos 7 días) y selector de franja horaria (inicio, fin, todo el día, atajos).
- **Integración de escritorio**: bandeja del sistema (con punto rojo si falla la sincronización), atajos globales, instancia única, inicio automático, notificaciones con No molestar y comportamiento de cierre configurable.
- **Datos**: SQLite local, copias automáticas y manuales, importación/exportación JSON / CSV (TickTick) / ICS y comprobación de integridad.
- **Sincronización opcional**: servidor Go + Gin + PostgreSQL con LWW por registro, lápidas, mutaciones idempotentes y pull paginado; incluye Docker y TLS con Caddy.
- **Cinco idiomas de interfaz**: chino simplificado, inglés, español, chino tradicional y japonés.

## Correcciones

- Los conflictos de sincronización ahora aplican realmente la versión del servidor.
- Varias escrituras en el mismo segundo ya no se marcan como conflicto (marcas de tiempo de nanosegundos de ancho fijo).
- Al eliminar una lista, las tareas de la papelera se migran; el borrado permanente limpia subtareas, etiquetas, recordatorios y adjuntos.
- La papelera ya no se sobrescribe con la lista normal; las notas ya no se pierden en los 500 ms siguientes al cambiar de tarea.
- El cliente web ya muestra las secciones y permite asignar tareas a ellas.

## Mejoras

- Interfaz reconstruida según la arquitectura de información de un gestor de tareas de escritorio: barra de iconos de 50 px + panel lateral de 245 px, filas compactas, columnas de 282 px.
- Logotipo de marca unificado (cuadrado azul redondeado con marca blanca) en bandeja, barra de tareas, panel lateral, inicio de sesión y pestaña del navegador.
- El arrastre en el tablero usa Pointer Events, por lo que un arrastre real con el ratón se guarda correctamente.
- Las listas se renderizan en lotes de 200 filas con renderizado fuera de pantalla.
- El borrado y la restauración masivos se ejecutan en una sola transacción.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.1.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64-setup.exe) |
| Windows x64 | Portátil (zip) | [todoflow-0.1.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-0.1.0-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/todoflow-server-linux-amd64) |
| Verificación | Manifiesto SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.0/SHA256SUMS.txt) |

Esta versión **no** incluye escritorio para macOS / Linux ni instalador para Windows ARM64; esas plataformas no se verificaron en hardware real y por eso no se publican.

## Instalación

1. **Instalador**: ejecuta `todoflow-0.1.0-windows-amd64-setup.exe` y sigue las indicaciones; admite instalación y desinstalación silenciosas.
2. **Portátil**: descomprime `todoflow-0.1.0-windows-amd64.zip` y ejecuta `todoflow.exe`; no requiere instalación.
3. El primer inicio crea la base de datos y la configuración en `%LOCALAPPDATA%\TodoFlow`. La cuenta es opcional; funciona completamente sin conexión.
4. Crea una copia de seguridad en Ajustes → Datos antes de actualizar.

## Notas de actualización

- Es la primera versión estable; no hay ruta de actualización desde versiones anteriores, basta con instalarla.
- Las versiones futuras buscan actualizaciones en GitHub Releases. Esta compilación **no tiene clave de firma configurada**, así que el cliente muestra las actualizaciones como no firmadas y solo verifica la integridad SHA-256.
- Las actualizaciones nunca sobrescriben tu base de datos local; desinstalar conserva el directorio de datos del usuario.

## Notas de seguridad

- Todos los archivos se compilaron en un entorno local nativo; `SHA256SUMS.txt` cubre cada archivo, verifícalo.
- El servidor de sincronización desactiva el registro por defecto (`ALLOW_REGISTRATION=false`); actívalo temporalmente para crear la primera cuenta y vuelve a desactivarlo.
- En producción, termina siempre TLS en un proxy inverso; nunca expongas HTTP en claro a Internet.
- Usa un secreto JWT aleatorio de al menos 32 caracteres; nunca confirmes `docker/.env`.

## Alcance verificado

- Todos los paquetes Go pasan `go vet` / `go test`; todos los paquetes del servidor pasan; `gofmt` limpio; `actionlint` limpio.
- El frontend pasa `npm run typecheck`, `vitest` pasa 61 pruebas en 8 archivos y la compilación de producción funciona.
- La compilación cruzada funciona para darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 y windows/arm64 (solo comprobación de compilación).
- Las pruebas de integración con PostgreSQL 16 real cubren migraciones, idempotencia, cuota, bloqueo de acceso y rotación de tokens.
- El instalador y la versión portátil pasan 28 comprobaciones de humo de UI en Windows 10 (19045).
- **Sin verificar**: contenedores Docker, ejecución real en macOS/Linux/ARM64 y firma de actualizaciones (sin clave configurada).

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.0)
