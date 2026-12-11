[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.ja.md)

# Todo Flow v0.2.21

El modal de edición sigue tus cuatro observaciones: desaparece la casilla sobrante, la barra de añadir sube por encima de las subtareas, el cuerpo se desplaza y la fecha es una píldora visible.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **Casilla redundante junto al título**: la fila del título tenía una casilla redonda, que contradice la semántica de edición (marcar pertenece al tablero y a la lista). Se elimina; el título queda como texto editable.
- **Posición de la barra «Añadir tarea»**: estaba al final de la lista y ahora va **encima de las subtareas**, justo bajo el cuerpo, así que los nuevos elementos aparecen debajo.
- **Las notas largas no tenían barra de desplazamiento**: el cuerpo crecía hasta 420px con `overflow: hidden`, así que lo que excedía quedaba cortado. Ahora se limita a 320px y se desplaza internamente (barra a la derecha), sin deformar el modal.
- **La fecha pasaba desapercibida**: era texto gris de 11px, casi invisible sin fecha. Ahora es una píldora con borde (el mismo componente del tablero), muestra «Establecer fecha» cuando está vacía y abre el mismo selector, así que puedes fijar el vencimiento desde el modal.

## Mejoras

- El cuerpo incorpora `word-break`, de modo que cadenas chinas o inglesas muy largas se ajustan en vez de desbordar.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.21-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.21-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.21-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.21-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.20 o anterior: instala encima; los datos no se tocan.
- Solo cambian el diseño y los estilos del modal; datos, protocolo y ajustes siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- El modal mide `["title-block","due-row","notes-input","checklist"]` y la fila del título tiene cero elementos `.checkbox`.
- Orden: el primer hijo de la lista es la barra de añadir (un input al abrirla), con las filas después.
- Cuerpo: `overflow-y: auto` y `max-height: 320px`.
- Fecha: `.due-row .due` muestra «12月7日» con borde `solid 0.8px` (una píldora real).
- `vue-tsc`, 61 pruebas de vitest, build de producción y `go vet` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.21; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.21)
