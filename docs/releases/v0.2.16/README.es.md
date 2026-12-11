[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.ja.md)

# Todo Flow v0.2.16

Ahora una línea visible separa la barra «Añadir tarea» del área de tareas, y las columnas vacías ya no se funden en una sola superficie.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **Sin separación entre añadir tarea y la lista**: la versión anterior pintó la barra de `#fafafa` mientras las columnas vacías usan `#f7f7f7`, así que barra y zona inferior eran casi idénticas y el límite desaparecía. El bloque de añadir tarea lleva ahora un borde inferior que lo separa claramente de la lista, y en columnas vacías la línea es más oscura para seguir viéndose sobre el fondo gris.
- **La barra se encogía**: al envolverla en un contenedor, el botón pasó a medir su contenido (unos 100px) en vez de coincidir con las tarjetas de 266px. El contenedor es ahora un flex en columna, devolviendo 266px en x=68 para barra, entrada y tarjetas.

## Mejoras

- El contorno de la barra pasó de 65% transparente al `--border` completo, de modo que se lee como una franja clicable tanto en columnas tintadas como blancas.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.16-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.16-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.16-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.16-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.15 o anterior: instala encima; los datos no se tocan.
- Solo cambian el diseño de la lista y los colores; datos, protocolo y ajustes no se modifican.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Línea: `.add-block` calcula `border-bottom: 1px solid rgb(236,236,236)`; en una columna vacía simulada (`#f7f7f7`) da `rgb(217,217,217)`, claramente visible.
- Ancho: barra `x=68 w=266`, tarjeta `x=68 w=266`, contenedor `x=68 w=266`, alineados.
- Captura: hay una línea explícita entre la barra y la primera tarjeta, también en la columna vacía tintada.
- `vue-tsc`, 61 pruebas de vitest, build de producción y `go vet` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.16; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.16)
