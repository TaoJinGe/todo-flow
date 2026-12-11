[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.ja.md)

# Todo Flow v0.2.17

Revierte el separador dentro de la columna de la versión anterior y restaura lo correcto: las columnas ya no se tiñen, «Añadir tarea» es una franja gris clara y debajo el fondo es blanco puro, separados solo por el contraste de color.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **Toda la columna estaba teñida de gris**: la versión anterior pintaba las columnas vacías de `#f7f7f7` para conseguir separación, lo que metía la barra de añadir, el aviso de vacío y las tareas en un mismo bloque gris y empeoraba el límite. El tinte desaparece y el fondo vuelve a blanco puro.
- **La línea separadora sobraba**: la versión anterior dibujaba una línea de 1px bajo la barra, que no era lo pedido. Se ha eliminado.

## Mejoras

- «Añadir tarea» es ahora una **franja gris clara sin borde** (`--bg-sidebar`) sobre blanco puro, de modo que el escalón gris-blanco separa la barra de las tareas, como en TickTick; al pasar el ratón toda la franja se oscurece un paso.
- Las columnas vacías ya no llevan bloque gris: solo el texto «sin tareas», coherente con las columnas normales.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.17-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.17-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.17-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.17-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.16 o anterior: instala encima; los datos no se tocan.
- Solo cambian colores y contornos dentro de la columna; datos, protocolo y ajustes no se modifican.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Estilos calculados: fondo de columna `rgba(0, 0, 0, 0)` (transparente), borde de `.add-block` `0px` (sin separador), relleno de añadir `rgb(247, 247, 247)` con `box-shadow: none`, fondo de página `rgb(255, 255, 255)`.
- Columna vacía simulada (clase `empty`): también transparente, sin bloque gris.
- Captura: un espacio blanco, no una línea, separa la franja gris de las tarjetas.
- `vue-tsc`, 61 pruebas de vitest, build de producción y `go vet` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.17; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.17)
