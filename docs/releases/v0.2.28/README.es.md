[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.ja.md)

# Todo Flow v0.2.28

El modal de edición se ha rehacido: el título ya no se limita a una línea y se ajusta a la altura del modal, el cuerpo siempre conserva su espacio y pasa a ser un documento mixto de texto y subtareas donde un `+` al inicio de cada fila inserta una tarea.

## Novedades

- **Edición mixta del cuerpo**: el cuerpo deja de ser «un bloque de texto y luego una lista de subtareas» y pasa a ser un solo documento con párrafos y filas de subtarea intercalados en orden. Cada fila empieza con un `+` tenue que **inserta una subtarea justo después de esa fila**; hacer clic en el espacio junto al `+` empieza a escribir texto.
- **Insertar y enfocar**: la nueva subtarea se crea, recibe el foco y su título provisional queda seleccionado, así que escribir lo sustituye.
- **Subtareas editables en la fila**: marcar, renombrar y borrar ocurren en la propia fila, en el mismo orden en que se muestran.

## Mejoras

- **Sin límite de líneas en el título**: el campo crece con el contenido y ajusta el texto al instante, en lugar de mostrar una sola línea recortada.
- **El cuerpo siempre visible**: el área del título se limita contra el modal (`flex: 0 1 auto` + `min-height: 0` + desplazamiento interno) y el cuerpo mantiene `min-height: 128px` (unas cinco o seis líneas). Con un título de 540 caracteres: título 426px desplazable y cuerpo 128px.
- **Títulos cortos con el cuerpo justo debajo**: con una o dos líneas el cuerpo queda inmediatamente debajo, sin que un área de altura fija lo empuje al fondo (título 34px, cuerpo a continuación).
- **Barras de desplazamiento a demanda**: las áreas de título y cuerpo reutilizan el estilo de v0.2.27 que aparece al pasar el ratón.

## Compatibilidad de datos

- Las subtareas se ubican en el cuerpo con una línea de marca invisible `[[tf:<id>]]` que se elimina al exportar a CSV; las subtareas siguen exportándose como filas independientes con `parentId`, así que la compatibilidad con TickTick no cambia.
- Al abrir una tarea antigua que ya tiene subtareas, se añaden al final del cuerpo, sin necesidad de migración.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.28-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.28-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.28-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.28-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.27 o anterior: instala encima; los datos no se tocan.
- Las marcas de subtarea solo viven en el campo notes local y se eliminan al exportar; el protocolo de sincronización y la compatibilidad con TickTick no cambian.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Título corto (34px): título 34px, cuerpo 520px, el cuerpo justo debajo.
- Título largo (238px): título 246px y cuerpo 308px, ambos completos.
- Título muy largo (540px): título 426px con `scrollHeight > clientHeight` (desplazable) y el cuerpo reducido a exactamente **128px** (su `min-height`, unas cinco líneas).
- `+` de fila: pasó de 2 a 3 filas, una fila de subtarea, foco en el nuevo título con el texto provisional seleccionado.
- Seis pruebas unitarias nuevas de `bodyDoc` (analizar / serializar / insertar / eliminar / limpiar); la suite del frontend suma 67 pruebas correctas.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc` y la ida y vuelta con la copia real (760 → 760) correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.28)
