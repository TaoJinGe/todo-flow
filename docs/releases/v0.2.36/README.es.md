[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.ja.md)

# Todo Flow v0.2.36

La barra de desplazamiento horizontal del tablero es más gruesa y aparece solo cuando hace falta, y ahora se puede arrastrar el espacio vacío entre columnas para desplazar el tablero como si fuera un lienzo.

## Novedades

- **Arrastrar zonas vacías para desplazar**: mantén el botón izquierdo en el hueco entre columnas, el espacio libre bajo las tarjetas de una columna o la zona vacía de la derecha y arrastra en horizontal; el tablero sigue al puntero (arrastrar a la izquierda → el contenido va a la izquierda, `scrollLeft` crece). Es como agarrar un lienzo.
  - Las tarjetas, títulos de columna, botones, campos y filas del cuerpo no se ven afectados y siguen funcionando con un clic normal;
  - el cursor pasa a mano de agarre mientras arrastras y se restaura al soltar.
- **Barra horizontal a demanda y más gruesa**:
  - oculta (transparente) por defecto;
  - aparece al acercar el puntero a **56px del borde inferior** del tablero;
  - permanece visible **mientras arrastras**;
  - se muestra al usar **Shift + rueda** y se desvanece un segundo después de parar;
  - el tirador mide **16px** de alto (antes 10px), con 4px de margen y esquinas redondeadas: más visible y más fácil de agarrar.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.36-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.36-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.36-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.36-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.35 o anterior: instala encima; los datos no se tocan.
- Solo cambian la interacción y el estilo del tablero; modelo y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Desplazamiento: tras `pointerdown` en el hueco, `.scroller` lleva las clases `bar-visible` y `panning`; arrastrar 220px a la izquierda lleva `scrollLeft` de `0` a `173.6` (limitado por `scrollWidth - clientWidth = 174`) y se mantiene al soltar.
- Visibilidad de la barra: sin `bar-visible` con el puntero en el centro; visible a 20px del borde inferior; desaparece tras `pointerleave`; reaparece con un evento `wheel` con `shiftKey`; la altura medida es `16px`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la sensación del desplazamiento con inercia del touchpad de Windows; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.36)
