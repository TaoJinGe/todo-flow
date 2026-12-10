[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.ja.md)

# Todo Flow v0.2.3

Mejoras del tablero: botón «Añadir grupo» tras la última columna y fondo distinto para los grupos vacíos.

## Novedades

- **«Añadir grupo» al final del tablero**: pulsa, escribe un nombre y confirma con Enter para crear una columna. Si agrupas por lista crea una lista; si agrupas por sección crea una sección.
- La nueva columna aparece al final del tablero y ya admite tareas.

## Correcciones

- Esta versión no incluye correcciones.

## Mejoras

- **Los grupos vacíos tienen fondo**: las columnas sin tareas se muestran como un panel gris claro redondeado (`#f7f7f7`), bien distinto del fondo blanco.
- La separación entre columnas pasa a 10px.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.3-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.3-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.2 o anterior: instala encima; los datos no se tocan.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- CDP: el botón «Añadir grupo» aparece tras la última columna; al escribir un nombre y pulsar Enter el número de columnas pasó de 4 a 5; la nueva columna vacía reporta `rgb(247, 247, 247)` frente a `rgb(255, 255, 255)` de la página.
- Instalación silenciosa con `todoflow.exe` 0.2.3; desinstalación limpia; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.3)
