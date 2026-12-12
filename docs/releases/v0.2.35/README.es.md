[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.ja.md)

# Todo Flow v0.2.35

Corrige dos regresiones de v0.2.34: la página no se veía detrás de la ventana de ajustes y ningún elemento del menú de columna hacía nada (incluido borrar una columna vacía).

## Correcciones

- **Fondo blanco alrededor de los ajustes y página invisible**: había insertado `<SettingsOverlay>` entre `v-if="!ready"` y su `v-else`, lo que rompía la cadena `v-if/v-else` de Vue: al abrir los ajustes, el `.app` de detrás dejaba de renderizarse. Ahora la capa vive al final de `.app`, la página se renderiza con normalidad y solo hay una atenuación del 18 % (como TickTick): el contenido se ve y al hacer clic se sale de los ajustes.
- **El menú de columna no hacía nada**: `run()` emitía `close` antes del evento de acción, así que el padre vaciaba `colMenu` primero y la acción leía una clave vacía y salía — rompiendo «editar / vaciar / ocultar / eliminar», y con ellos el borrado de columnas vacías. Ahora primero se emite la acción y después se cierra el menú.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.35-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.35-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.35-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.35-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.34 o anterior: instala encima; los datos no se tocan.
- Solo cambian el punto de montaje de la capa y el orden de eventos del menú; modelo y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Capa de ajustes: con ella abierta `.app` sigue en el DOM (`appBehind: true`), las cuatro columnas del tablero se ven detrás y la atenuación es `rgba(15,18,22,0.18)`; hacer clic detrás la cierra, y `Esc` también.
- Menú de columna: creé una columna vacía (0 tareas) → el menú muestra `["编辑","清空本列","隐藏本列","删除本列"]` → al pulsar eliminar aparece «将删除清单「tf空列测试」及其中的 0 条任务（进回收站，可恢复）» → tras confirmar la columna desaparece (`stillThere: false`).
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.35)
