[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.ja.md)

# Todo Flow v0.2.19

El detalle de tarea queda en título, fecha y cuerpo, y el cuerpo contiene líneas de tarea marcables; además se eliminaron cinco componentes sin uso.

## Novedades

- **Líneas de tarea dentro del cuerpo**: el detalle funciona como un documento — título arriba, cuerpo libre en medio y líneas marcables indentadas debajo, donde al marcar la casilla se completa el elemento. Una fila final «+ Añadir subtarea» permite seguir escribiendo; Enter añade la siguiente línea.

## Correcciones

- **La sección «Más» desaparece**: la versión anterior agrupaba recordatorios, adjuntos y lista/prioridad/cuadrante/etiquetas en «Más», pero eran accesos redundantes (prioridad, mover a lista y fechas ya están en el menú contextual). El bloque completo se elimina y el modal queda con cuatro partes.
- **Componentes sin uso eliminados**: `ReminderList`, `AttachmentList`, `DetailSchedule`, `TagPicker` y `TimePickerPopover` no tenían referencias y se borraron, junto con sus importaciones y estado en `TaskDetail`.

## Mejoras

- El título del modal es el propio título de la tarea del tablero, editable en el sitio.
- Las líneas de tarea se indentan para alinearse con el cuerpo y se leen como parte del mismo documento.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.19-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.19-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.19-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.19-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.18 o anterior: instala encima; los datos no se tocan.
- **Cambio de capacidades**: recordatorios, adjuntos, etiquetas y cuadrantes pierden su interfaz de configuración con los componentes eliminados, así que ya no se pueden crear ni editar en la app. El modelo de datos, el protocolo de sincronización y los datos existentes no se modifican y se conservan íntegros; dime si quieres recuperar alguno y puedo añadirlo al menú contextual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- El panel mide cuatro hijos: `["title-block","due-row","notes-input","checklist"]`, y `.more-toggle` ya no existe.
- Añadir en línea funciona: pulsar «Añadir subtarea», escribir un título, pulsar Enter y aparece una línea marcable bajo el cuerpo; después se eliminó para dejar limpios los datos de prueba.
- Diseño: la lista mide `x=507 w=522` y su entrada `x=539 w=486`, dentro del modal.
- Escaneo del repositorio: sin archivos huérfanos en `views/`; los cinco componentes borrados tienen cero referencias en `src`.
- `vue-tsc`, 61 pruebas de vitest, build de producción y `go vet` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.19; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.19)
