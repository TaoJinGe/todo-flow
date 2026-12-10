[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.ja.md)

# Todo Flow v0.2.6

El detalle de tarea es ahora minimalista: la fecha aparece bajo el título y abre un selector unificado. La fecha de la esquina inferior izquierda de las filas y las tarjetas abre el mismo selector.

## Novedades

- **Selector de fecha unificado**: pestañas Fecha / Rango horario; accesos Hoy, Mañana, Próxima semana y Elegir fecha; calendario mensual (hoy resaltado, selección rellena); fila de hora y fila de repetición; botones Aceptar / Borrar.
- **La fecha siempre es clicable**: la de las filas y tarjetas, y la fila de fecha bajo el título del detalle, abren el mismo selector en el sitio.

## Correcciones

- Iconos aplastados: un SVG como elemento flex podía colapsar en ancho (las flechas del selector medían 4,4 px, prácticamente invisibles). Un `flex: none` global las devuelve a 16 px.

## Mejoras

- **Diseño de detalle minimalista**: título → fecha → notas → subtareas → recordatorios → adjuntos → propiedades (mover a lista / prioridad / cuadrante / etiquetas).
- Fecha, hora y repetición se concentran en un único selector en lugar de controles dispersos.
- El selector se teletransporta con posición fija, así que nunca lo recortan las columnas del tablero ni las listas, y se voltea hacia arriba cerca del borde inferior.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.6-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.6-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.6-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.6-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.5 o anterior: instala encima; los datos no se tocan.
- El modelo de fecha, hora y repetición no cambia, así que no hace falta migrar.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- El tablero muestra 47 chips de fecha clicables; al abrir uno aparece un panel de `304×452` con pestañas Fecha/Rango, accesos Hoy/Mañana/Próxima semana/Elegir fecha, cabeceras de domingo a sábado, 35 celdas, fila de hora, fila de repetición y botones Aceptar/Borrar.
- Escritura: elegir Mañana y aceptar cambió el chip a «Mañana» y cerró el panel (la fecha se restauró después y se verificó).
- Detalle: existe la fila de fecha; el orden es título → fecha → notas → subtareas → recordatorios → adjuntos → propiedades.
- Iconos: ancho de flecha de `4,4 px` a `16 px`.
- `go vet`, `go test ./app/...`, `vue-tsc --noEmit`, 61 pruebas de vitest y la build de producción correctos; instalación silenciosa con `todoflow.exe` 0.2.6.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.6)
