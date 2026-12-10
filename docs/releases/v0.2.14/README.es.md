[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.ja.md)

# Todo Flow v0.2.14

Menú contextual de tareas (con borrar), "Añadir grupo" movido a la fila de títulos de columna, y cualquier título de columna se puede renombrar en el sitio.

## Novedades

- **Menú contextual de tareas**: clic derecho sobre una tarjeta o fila abre el menú. Inspirado en TickTick, con solo lo que la app realmente soporta:
  - **Prioridad**: fila de banderas — alta / media / baja / ninguna — con el valor actual resaltado
  - **Hoy / Mañana**: cambia la fecha de vencimiento en un clic
  - **Borrar fecha**: solo aparece si la tarea tiene fecha
  - **Mover a lista**: despliega la lista de listas
  - **Completar / Desmarcar**
  - **Duplicar tarea**
  - **Detalle de la tarea**: abre el panel lateral
  - **Borrar**: elemento rojo con confirmación que menciona la papelera
  - Cierra con Escape, con clic fuera, y se desplaza hacia dentro cerca de los bordes
- **Clic en el título de columna para renombrar**: el título muestra cursor de mano y pista de edición; al hacer clic se convierte en entrada — Enter guarda, Escape cancela. Al agrupar por lista se renombra la lista; al agrupar por sección, la sección.

## Correcciones

- **"Añadir grupo" estaba mal colocado**: aparecía en la fila de añadir tarea en vez de la fila de títulos. Ahora coincide con las cabeceras (medido `y=92, h=30` en ambas).
- **Los títulos de columna no respondían**: con agrupación por lista el título es el nombre de la lista, pero el renombrado solo se habilitaba en modo sección. Ahora ambos modos son editables.

## Mejoras

- El menú se renderiza una vez de forma global (teletransportado a `body`), así que nunca lo recorta el desplazamiento de las tarjetas y no hay que pasar estado por los componentes.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.14-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.14-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.14-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.14-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.13 o anterior: instala encima; los datos no se tocan.
- Añade menú contextual y renombrado; datos, protocolo y ajustes no se modifican.
- Todas las etiquetas del menú reutilizan claves existentes, así que los cinco idiomas se leen igual que antes.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Clic derecho en una tarjeta abre el menú con «Hoy / Mañana / Borrar fecha / Mover a lista / Completar / Duplicar tarea / Detalle de la tarea / Borrar».
- Prueba real: poner la prioridad en alta desde el menú añade la bandera roja a la tarjeta; volver a "ninguna" desde el menú la quita (la tarea de prueba quedó restaurada).
- Escape: con el menú abierto, `.task-menu` desaparece del DOM.
- Título de columna: el título `Inbox` lleva la clase `editable`; al pulsar aparece un `input.rename-input` enfocado con el nombre actual, y Escape lo restaura sin cambiar datos.
- Posición: la barra de añadir grupo mide `y=92 h=30`, igual que la cabecera de columna `y=92 h=30`.
- `vue-tsc`, 61 pruebas de vitest, build de producción y `go vet` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.14; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.14)
