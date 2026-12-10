[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.ja.md)

# Todo Flow v0.2.10

Mejoras de uso y aspecto: el tablero se desplaza en horizontal con Mayús + rueda, la barra lateral llega al borde superior, el logo sale de un único SVG y el icono de la barra de tareas se define explícitamente.

## Novedades

- **Desplazamiento horizontal con Mayús + rueda**: mantén Mayús y gira la rueda; hacia abajo el contenido va a la izquierda (ver columnas a la derecha), hacia arriba va a la derecha. Sin Mayús el tablero se desplaza en vertical como antes.

## Correcciones

- **Faltaba el icono en la barra de tareas**: en Windows, Wails fija el icono de la clase de ventana al genérico del sistema, así que el icono correcto del ejecutable nunca se usaba. Ahora la app asigna explícitamente el icono del exe como icono grande y pequeño con `WM_SETICON` y declara un `AppUserModelID`, de modo que la barra de tareas y Alt+Tab muestran el icono real.
- **Icono de plantilla en los recursos de macOS**: `build/appicon.icon/Assets/wails_icon_vector.svg` era la «W» de la plantilla de Wails; ahora contiene el logo de este proyecto.

## Mejoras

- **La barra lateral llega al borde superior**: se eliminan el divisor derecho y el relleno; la barra va de la esquina superior izquierda al fondo, con el logo en la esquina de la ventana.
- **Título duplicado eliminado**: la barra de título ya muestra el nombre de la página, así que el encabezado idéntico del contenido desaparece.
- **La barra de título se funde con el contenido**: sin fondo ni divisor; conserva los botones de ventana y el área de arrastre.
- **Un solo origen para el logo**: el logo de la interfaz referencia `frontend/src/assets/logo.svg`; los iconos de bandeja y barra de tareas salen de `build/windows/icon.ico`, generado del mismo gráfico.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.10-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.10-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.10-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.10-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.9 o anterior: instala encima; los datos no se tocan.
- Si la barra de tareas sigue mostrando el icono antiguo, es la caché de iconos de Windows; reinicia el Explorador o vuelve a iniciar sesión.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Mayús + rueda: forzando desbordamiento horizontal, hacia abajo `scrollLeft 0 → 200`, hacia arriba `200 → 80`, y sin Mayús se mantiene en `0`.
- Diseño: la barra lateral reporta `x=0, y=0, alto=alto de ventana` y no quedan elementos `.view-head h2`, así que solo se ve un título.
- Logo: el `<img>` de la interfaz referencia `logo.svg` (inline como data URI) y coincide con el arte de bandeja y barra de tareas.
- Icono de ventana: `WM_GETICON(ICON_BIG)` devuelve un handle distinto de cero y el icono extraído del exe es la marca azul del proyecto.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 pruebas de vitest y la build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: el resultado visual en la barra de tareas (esta máquina no expone un escritorio interactivo capturable), firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.10)
