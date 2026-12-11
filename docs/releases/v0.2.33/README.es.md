[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.ja.md)

# Todo Flow v0.2.33

Se rehizo el arrastre de columnas: la columna que agarras **se eleva y sigue al puntero**, las demás **hacen espacio en tiempo real** y al soltar se inserta.

## Mejoras

- **La columna entera se eleva**: al arrastrar desde el título, la columna sale del flujo y flota bajo el puntero — escala 1.02, inclinación 0.6° y sombra más profunda, como una tarjeta levantada; sus tarjetas de tareas la acompañan.
- **Las demás hacen espacio**: la posición original queda con un marcador de puntos y, al cruzar el punto medio de otra columna, esa columna se aparta al instante, de modo que el hueco y el destino se intercambian en vivo y ves el resultado antes de soltar.
- **Detección estable**: el índice de destino solo compara con los puntos medios de las _otras_ columnas, así que la columna arrastrada no provoca saltos.
- **Eventos de puntero en lugar del arrastre nativo**: el arrastre HTML5 nativo no permite esto (su imagen la dibuja el sistema); ahora usa pointerdown/pointermove/pointerup, con el gesto completo en vivo, y pulsar un botón, un campo o el menú de la columna no inicia el arrastre.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.33-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.33-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.33-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.33-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.32 o anterior: instala encima; los datos no se tocan.
- El orden de columnas se guarda igual (`lists.reorder` para listas, `sections.reorder` para secciones); modelo y protocolo no cambian.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Eventos de puntero sintetizados: tras `pointerdown` hay exactamente un `.column.floating` y un `.column-slot`; mover 330px deja el marcador en su sitio, mover a 640px reordena en vivo a `[项目看板4978, Inbox, 导入清单, 导入日历]` (el marcador se desplazó a la izquierda) y `pointerup` guarda el orden y limpia el estado.
- Comprobación visual: la columna flotante está escalada, con sombra e inclinación, el hueco original es un marcador de puntos a toda altura y las otras columnas se han apartado.
- La prueba restauró el orden a `[Inbox, 项目看板4978, 导入清单, 导入日历]`, sin dejar estado flotante.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la sensación de arrastrar con el ratón real en WebView2 (la lógica se cubrió con eventos sintéticos); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.33)
