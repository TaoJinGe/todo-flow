[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.ja.md)

# Todo Flow v0.2.13

Añadir tarea y añadir grupo ahora siguen a TickTick: la entrada ya no brilla ni crece y nunca supera el ancho de las tarjetas, "Añadir grupo" es la misma barra completa que "Añadir tarea", y el hover actúa solo sobre tarjetas y barras: el fondo de la columna permanece invisible.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **La entrada de añadir parecía flotar**: al abrirla se aplicaba un halo azul `0 0 0 3px` que la hacía parecer elevada o más grande. Ahora el foco solo cambia el borde de gris a azul, sin halo y sin cambiar el tamaño.
- **La entrada era más ancha que las tarjetas**: se extendía 6px por lado y el borde azul sobresalía. Barra y entrada ahora miden exactamente lo mismo que la tarjeta (266px de ancho en x=68 las tres).
- **La entrada de añadir grupo era diminuta**: medía 150×28; ahora es idéntica a "Añadir tarea": barra de 266×32, radio 8px, fondo claro con borde fino y el mismo foco de solo borde azul.
- **Faltaba el icono «+» de añadir grupo**: `BoardView` no importaba `AppIcon`, así que `<AppIcon>` se renderizaba como el elemento desconocido `<appicon>` y el icono nunca aparecía. Ya está importado.
- **Fondo de toda la columna al pasar el ratón**: la versión anterior pintaba un `:hover` en la columna entera, malinterpretando a TickTick. Se ha eliminado; el fondo de la columna es transparente (las columnas vacías conservan su tinte claro).

## Mejoras

- **El hover actúa sobre el elemento señalado**: la tarjeta recibe un fondo más claro y un borde más marcado; las barras "Añadir tarea" y "Añadir grupo" se oscurecen completas, como en TickTick.
- **"Añadir grupo" se alinea con las columnas**: la barra queda en la misma línea horizontal que el "Añadir tarea" de cada columna y ocupa su ancho, así que se lee como "una columna más".
- Al pulsar Enter en el título se crea el grupo, que ya trae su propia barra "Añadir tarea" (la lógica de creación no cambia desde v0.2.7).

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.13-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.13-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.13-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.13-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.12 o anterior: instala encima; los datos no se tocan.
- Solo cambian interacciones y estilos; datos, protocolo y ajustes no se modifican.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- CDP con la entrada abierta: tarjeta `x=68 w=266`, barra `x=68 w=266`, entrada `x=68 w=266 h=32`; las tres alinean; la entrada informa `box-shadow: none` y borde de foco `rgb(59, 130, 246)`.
- La barra "Añadir grupo" mide `w=266 h=32` con fondo `rgb(250, 250, 250)`, y su icono `svg` sí se renderiza (antes era un `<appicon>` inexistente).
- Comprobación de estilos: ya no existe la regla `.column:hover` y el fondo de columna calcula `rgba(0, 0, 0, 0)`; `.card:hover` lleva `border-color` y `background`.
- Captura: el borde azul de la entrada coincide con los bordes de las tarjetas, sin desbordar ni brillo.
- `vue-tsc`, 61 pruebas de vitest, build de producción, `go vet` y `go test ./app/...` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.13; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64; no se puede capturar TickTick en esta máquina, el comportamiento sigue la descripción del usuario.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.13)
