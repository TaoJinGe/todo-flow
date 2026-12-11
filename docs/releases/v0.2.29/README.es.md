[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.ja.md)

# Todo Flow v0.2.29

Las columnas del tablero se pueden arrastrar para reordenarlas, con indicador de ajuste en el punto de destino y guardado inmediato al soltar.

## Novedades

- **Arrastrar para ordenar columnas**: agarra el título de una columna y arrástralo en horizontal; funciona agrupando por lista y por sección.
- **Indicador de ajuste**: mientras arrastras, la columna bajo el puntero muestra una barra en color de acento con brillo en el lado que corresponde a la mitad del cursor; al soltar, la columna se inserta ahí (mitad izquierda: antes, mitad derecha: después).
- **Retroalimentación**: la columna arrastrada se atenúa y se reduce ligeramente, y la imagen de arrastre es la propia columna, así que el destino se juzga fácil.
- **Orden persistente**: al soltar se guarda (`lists.reorder` para listas, `sections.reorder` para secciones) y sobrevive al reinicio.

## Correcciones

- **Solo el agrupado por lista permitía arrastrar**: la capacidad estaba limitada a `groupBy === 'list'`, así que agrupar por sección no permitía reordenar. Ahora ambos modos funcionan.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.29-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.29-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.29-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.29-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.28 o anterior: instala encima; los datos no se tocan.
- Solo cambia el arrastre y el orden de columnas; modelo y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Arrastre simulado con eventos dragstart/dragover/drop de CDP: orden inicial `[Inbox, 项目看板4978, 导入清单, 导入日历]`; al arrastrar Inbox sobre la mitad derecha de la tercera columna se obtuvo la clase `column drop-after` y, tras soltar, el orden pasó a `[项目看板4978, 导入清单, Inbox, 导入日历]`.
- Indicador: la mitad izquierda de una columna da `column drop-before`, y la columna arrastrada lleva `dragging` (atenuada y escalada).
- El orden original se restauró después de la prueba, sin dejar cambios.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la sensación real del arrastre en WebView2 (la lógica se cubrió con eventos sintéticos); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.29)
