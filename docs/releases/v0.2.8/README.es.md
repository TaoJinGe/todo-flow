[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.ja.md)

# Todo Flow v0.2.8

Ajuste visual del tablero: desaparece la franja roja a la izquierda de las tarjetas y lo vencido se indica solo con la fecha en rojo; «Añadir tarea» pasa a ser una barra con fondo.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **Fuera la franja roja**: las tarjetas vencidas llevaban un borde izquierdo rojo de 3px y las filas una sombra interior roja, lo que parecía un estado de error. Ahora ni tarjetas ni filas la tienen; lo vencido se muestra solo con la fecha en rojo.
- La fecha vencida mantiene el rojo y la normal vuelve al gris, con más contraste.

## Mejoras

- **«Añadir tarea» como barra completa**: la entrada de cada columna ocupa todo el ancho con fondo claro, borde fino y esquinas redondeadas; al pasar el ratón el fondo y el texto se oscurecen. Se lee bien tanto en columnas blancas como en las grises vacías.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.8-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.8-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.8-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.8-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.7 o anterior: instala encima; los datos no se tocan.
- Solo cambia el estilo; datos, protocolo de sincronización y ajustes no se modifican.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- CDP: el borde izquierdo de la tarjeta mide `0,8px` (contorno normal, sin franja roja de 3px) y no hay sombra roja; la fecha vencida mide `rgb(229, 72, 77)`.
- Barra «Añadir tarea»: fondo `rgb(245, 245, 245)`, borde interior de 1px, radio 7px, se oscurece al pasar el ratón.
- Captura real: las cuatro columnas muestran la barra gris arriba y las tarjetas tienen el borde izquierdo limpio.
- `vue-tsc`, 61 pruebas de vitest y la build de producción correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.8; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.8)
