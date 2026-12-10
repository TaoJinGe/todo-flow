[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.ja.md)

# Todo Flow v0.2.7

Ventana sin marco con barra de título propia, «Añadir tarea» en la parte superior de cada columna y nombres de grupo editables en el sitio.

## Novedades

- **Ventana sin marco con barra propia**: en Windows y Linux desaparece el marco del sistema y la barra de título la dibuja la interfaz, con botones de minimizar, maximizar/restaurar y cerrar arriba a la derecha. **Doble clic en la barra** alterna maximizar/restaurar. macOS mantiene los semáforos del sistema y las esquinas redondeadas.
- **El botón de cerrar respeta tu configuración**: se comporta igual que la X del sistema y sigue obedeciendo «al cerrar la ventana» (minimizar a la bandeja / salir / preguntar).
- **«Añadir tarea» arriba**: cada columna muestra su entrada de añadir encima de la lista, sin tener que bajar hasta el final.
- **Renombrar grupo en el sitio**: al agrupar por secciones, haz clic en el título de la columna para editar el nombre; Enter guarda y Esc cancela. Los grupos del sistema (como «Sin agrupar») no se pueden renombrar.

## Correcciones

- Esta versión no incluye correcciones.

## Mejoras

- Los estilos de las columnas del tablero pasan a una hoja propia, reduciendo el tamaño de `BoardColumn` y `BoardView`.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.7-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.7-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.7-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.7-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.6 o anterior: instala encima; los datos no se tocan.
- Con la ventana sin marco, el área de arrastre es la barra superior; si alguna zona no arrastra la ventana, indícalo.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Captura real del arranque: sin marco del sistema, barra propia con tres botones, título «Todo» y barra lateral correctos.
- Cada columna muestra «Añadir tarea» arriba; en modo sección, clic en el título inicia el renombrado.
- `go vet`, `go test ./...`, `gofmt`, `actionlint`, `vue-tsc`, 61 pruebas de vitest, build de producción y 5 objetivos de compilación cruzada correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.7; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.7)
