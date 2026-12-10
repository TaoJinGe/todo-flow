[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.ja.md)

# Todo Flow v0.2.15

El detalle de tarea se simplifica radicalmente —título, fecha, cuerpo y subtareas— y las subtareas se pueden arrastrar dentro y fuera, además de convertir tareas en subtareas de otras.

## Novedades

- **Arrastrar una tarea sobre otra para hacerla subtarea**: suelta una tarjeta sobre otra y se convierte en su subtarea, adoptando su lista.
- **Arrastrar subtareas fuera**: arrastra una fila de subtarea del detalle a cualquier columna del tablero para desvincularla y devolverla como tarea independiente en esa lista.
- **Soltar en el panel**: arrastra cualquier tarea (tarjeta o fila de subtarea) sobre la zona «Subtareas» del detalle para colgarla de la tarea abierta.

## Correcciones

- **Las tarjetas no se podían arrastrar**: una reescritura de maquetación anterior eliminó los enlaces `@dragstart` / `draggable` de `.drag-item` en `BoardColumn`, así que las tarjetas nunca iniciaban el arrastre (la función existía, solo no estaba conectada). Restaurados, más un `dragend` para limpiar el estado.

## Mejoras

- **Panel de detalle mínimo**: antes apilaba título, fecha, notas, subtareas, recordatorios y adjuntos, y luego mover a lista, prioridad, cuadrante y etiquetas. Ahora solo muestra
  - título (editable en el sitio)
  - fecha
  - cuerpo (un área de texto sin bordes que crece con el contenido)
  - subtareas
  - una sección «Más» plegada con recordatorios, adjuntos y lista/prioridad/cuadrante/etiquetas
- **Sin pestañas editar/vista previa**: el cuerpo es un único campo que guarda al escribir (500 ms de espera y guardado al perder el foco).
- La prioridad, mover a lista y las fechas ya están en el menú contextual, así que el panel no las duplica.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.15-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.15-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.15-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.15-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.14 o anterior: instala encima; los datos no se tocan.
- Los recordatorios, adjuntos y lista/prioridad/cuadrante/etiquetas no se eliminan: pasan a la sección «Más».
- El único cambio de datos es el vínculo padre/hijo, que reutiliza el campo existente `parentId`, sin cambio de protocolo.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- La estructura medida es `["title-block","due-row","notes-input","subtasks","more-toggle"]`, con el cuerpo como `textarea.notes-input`; el resto solo aparece al desplegar «Más».
- Tarjeta sobre tarjeta: arrastrar A sobre B quita A del tablero (pasó a ser subtarea de B).
- Subtarea fuera: abrir B y arrastrar la fila de A a la primera columna devuelve A al tablero con `parentId` limpio; los datos de prueba quedaron restaurados.
- `vue-tsc`, 61 pruebas de vitest, build de producción, `go vet` y `go test ./app/...` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.15; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64; la sensación real del arrastre con ratón (la lógica se verificó con eventos DragEvent sintéticos vía CDP).

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.15)
