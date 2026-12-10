[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.ja.md)

# Todo Flow v0.2.2

La casilla «Ejecutar Todo Flow ahora» del instalador ahora viene **marcada por defecto**: al terminar, la aplicación se abre; desmárcala si no lo quieres. El resto es igual que v0.2.1.

## Novedades

- La casilla «Ejecutar Todo Flow ahora» de la última página viene marcada por defecto (antes no).

## Correcciones

- Esta versión no incluye correcciones.

## Mejoras

- Puedes desmarcarla antes de pulsar Finalizar si prefieres no iniciar la aplicación.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-0.2.2-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-0.2.2-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.2-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. En la última página la casilla ya está marcada; pulsa Finalizar para abrir la app.
4. Instalación silenciosa: `todoflow-0.2.2-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.1 o anterior: instala encima; los datos no se tocan.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Automatización del instalador: la casilla devuelve `BM_GETCHECK=1` por defecto; al pulsar Finalizar se inició exactamente 1 proceso.
- Instalación silenciosa con `todoflow.exe` 0.2.2; desinstalación limpia; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.2)
