[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.ja.md)

# Todo Flow v0.2.4

Se eliminan las entradas «Hoy» y «Bandeja de entrada» (y sus páginas) de la barra izquierda. Los datos no cambian y las tareas siguen mostrándose como una columna por lista en el tablero.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- Esta versión no incluye correcciones.

## Mejoras

- **Barra más corta**: desaparecen los iconos Hoy y Bandeja de entrada; queda Tablero / Calendario / Cuadrantes / Enfoque / Hábitos / Estadísticas, con Completadas / Papelera / Ajustes abajo (9 botones).
- **Páginas eliminadas**: se borran las rutas `/today` e `/inbox`; los enlaces antiguos vuelven al tablero y el redirect tras iniciar sesión apunta al tablero.
- **Limpieza asociada**: el menú de la bandeja ya no tiene «Hoy»; los atajos «Abrir bandeja de entrada» y «Abrir hoy» desaparecen de Ajustes; las opciones de «Página inicial» ya no incluyen Hoy/Bandeja de entrada.
- La columna Inbox del tablero se sigue mostrando; no se ha borrado ni migrado ningún dato.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.4-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.4-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.3 o anterior: instala encima; los datos no se tocan.
- Si «Página inicial» estaba en Hoy o Bandeja de entrada, ahora abre el tablero; puedes elegir otra opción en Ajustes.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- CDP: 9 botones en la barra (Tablero/Calendario/Cuadrantes/Enfoque/Hábitos/Estadísticas + Completadas/Papelera/Ajustes), sin `.sidebar`; `#/today` y `#/inbox` redirigen a `#/`.
- Ajustes: las opciones de página inicial son Todas las tareas / Tablero / Calendario / Enfoque / Última página; la página de atajos ya no lista las dos acciones eliminadas.
- `go vet`, `go test ./app/...`, `vue-tsc --noEmit`, 61 pruebas de vitest y la build de producción correctos; instalación silenciosa con `todoflow.exe` 0.2.4; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.4)
