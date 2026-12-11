[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.ja.md)

# Todo Flow v0.2.20

Las subtareas vuelven al tablero: hasta tres sin completar aparecen indentadas bajo su tarjeta padre, en gris claro y sin poder marcarse; solo el detalle permite cambiarlas.

## Novedades

- **Vista previa de subtareas en el tablero**: bajo cada tarjeta padre aparecen sus subtareas indentadas — máximo tres, solo las no completadas. Son gris claro con casillas no interactivas; abre la tarjeta para marcarlas o verlas todas.
- **Barra «Añadir tarea» dentro del detalle**: bajo el cuerpo, el modal muestra la misma franja gris clara que el tablero. Al pulsarla se escribe, Enter añade y la entrada sigue abierta para añadir varias seguidas.

## Correcciones

- **Las subtareas eran invisibles en el tablero**: la consulta nunca las traía (`includeSubtasks: false`), así que solo existían dentro del detalle del padre. Ahora se cargan y se agrupan bajo su padre.
- **Las subtareas completadas quedan ocultas**: al marcarlas en el modal desaparecen de la vista previa, mientras el contador `hechas/total` del padre sigue siendo exacto.

## Mejoras

- El contador (p. ej. `0/2`) aparece en la fila de metadatos de la tarjeta padre.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.20-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.20-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.20-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.20-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.19 o anterior: instala encima; los datos no se tocan.
- El único cambio de consulta es `includeSubtasks`; modelo de datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Añadir en serie: escribir y pulsar Enter dos veces en la barra produjo ambas subtareas (`["看板预览测试2","看板预览测试1"]`) con la entrada aún abierta.
- Tablero: al cerrar el modal la tarjeta padre mostró dos filas grises indentadas con casillas no interactivas y `0/2` en sus metadatos.
- Limpieza: al borrar esas dos subtareas de prueba, `.preview` desapareció de la tarjeta y los datos quedaron limpios.
- `vue-tsc`, 61 pruebas de vitest, build de producción, `go vet` y `go test ./app/...` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.20; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.20)
