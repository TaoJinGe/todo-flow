[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.ja.md)

# Todo Flow v0.1.3

Esta versión simplifica la interfaz y corrige que las tareas completadas no se mostraran. El formato de datos, el protocolo de sincronización y el esquema de la base de datos no cambian.

## Novedades

- **Una sola entrada en la barra lateral**: la navegación principal se reduce a «Tareas», que abre todas las tareas; desaparecen las entradas duplicadas Hoy / Próximos 7 días / Bandeja de entrada / Mañana.
- **Completadas plegadas por grupo**: cada columna del tablero muestra un separador y «Completadas N» tras las tareas activas, plegado por defecto. Al desplegarlo se listan de más reciente a más antigua (máximo 20), y el contador de la columna solo cuenta las activas.
- **Detalle de tarea como ventana emergente**: al pulsar una tarea se abre una ventana centrada (560 px) con fondo oscurecido. Se cierra con la ×, con Esc o pulsando el fondo.

## Correcciones

- Corregido que las tareas completadas nunca aparecieran en las vistas Bandeja de entrada / Hoy / Mañana / Próximos 7 días: esas consultas fijaban `status = 'todo'` e ignoraban el indicador de «incluir completadas». Ahora se respeta el indicador.

## Mejoras

- Cada columna renderiza como máximo las 20 completadas más recientes para mantener la fluidez; el contador sigue mostrando el total.
- La ventana reutiliza el componente de detalle existente: edición, subtareas, recordatorios y adjuntos se comportan igual.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.1.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.1.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/SHA256SUMS.txt) |

**No** se publican versiones de escritorio para macOS / Linux ni para Windows ARM64.

## Instalación

1. Ejecuta `todoflow-0.1.3-windows-amd64-setup.exe`.
2. Elige el idioma de instalación (por defecto, el del sistema).
3. Confirma la carpeta en «Elegir ubicación de instalación» — por defecto `C:\Program Files (x86)\Todo Flow`.
4. Pulsa Instalar. Se requieren permisos de administrador.
5. Instalación silenciosa: `todoflow-0.1.3-windows-amd64-setup.exe /S`.
6. Portable: descomprime `todoflow-0.1.3-windows-amd64.zip` y ejecuta `todoflow.exe`.
7. En el primer inicio se crean la base de datos y los ajustes en `%LOCALAPPDATA%\TodoFlow`.

## Notas de actualización

- Desde v0.1.2 / v0.1.1: instala esta versión encima; el instalador reutiliza `InstallLocation` y tus datos locales no se tocan.
- Desde v0.1.0: se instalaba en `C:\Program Files\Todo Flow\Todo Flow`; desinstálalo antes desde «Aplicaciones y características».
- **No hay clave de firma de actualizaciones** configurada; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.
- El servidor de sincronización se distribuye con el registro desactivado (`ALLOW_REGISTRATION=false`).
- En producción termina TLS en un proxy inverso; usa un secreto JWT aleatorio de al menos 32 caracteres.

## Alcance de la verificación

- Interfaz real verificada vía el canal CDP de WebView2: una sola entrada «Tareas» en la barra lateral; bloque «Completadas N» al pie de la columna y su despliegue; ventana emergente con fondo `rgba(17, 20, 26, 0.28)` y 560 px; cierre con botón y con Esc.
- `vue-tsc --noEmit` 0 errores, `vitest` 61 pruebas en 8 archivos, build de producción correcto; `go vet` y `go test ./app/...` correctos.
- Instalación silenciosa en la carpeta por defecto con `todoflow.exe` 0.1.3 y desinstalación limpia.
- GitHub Actions: las cinco tareas en verde en el commit de la versión.
- **Sin verificar**: firma de código, Docker en ejecución, macOS/Linux/ARM64 en hardware real.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.3)
