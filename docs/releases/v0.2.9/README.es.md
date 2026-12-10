[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.ja.md)

# Todo Flow v0.2.9

Las tarjetas ya no muestran «Vencida»: las fechas pasadas muestran la fecha real (p. ej. «7 dic») y lo vencido se indica solo con el texto en rojo.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **Fuera el texto «Vencida»**: antes la fecha de una tarea vencida se sustituía entera por la palabra, ocultando qué día era. Ahora se muestra la fecha real y el rojo indica el vencimiento.
- «Ayer» también muestra la fecha real, para que el mismo día no aparezca de dos formas distintas.

## Mejoras

- Lo vencido es siempre «fecha + rojo» en las tarjetas del tablero, las filas de lista, los cuadrantes y los resultados de búsqueda.
- «Hoy» y «Mañana» mantienen su texto amable; el resto de fechas se muestran como «M月D日» o con el año cuando corresponde.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.9-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.9-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.9-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.9-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.8 o anterior: instala encima; los datos no se tocan.
- Solo cambian el texto y el color de la fecha; datos, protocolo y ajustes no se modifican.
- Al agrupar por fecha de vencimiento, las cabeceras siguen siendo «Vencidas / Hoy / Mañana / Próximos 7 días»; son grupos, no la etiqueta de cada tarea.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- CDP: los seis chips de fecha muestran valores como `12月7日`, el texto vencido mide `rgb(229, 72, 77)` y la palabra «已逾期» ya no aparece en la página.
- Captura real: fechas en rojo en la esquina de la tarjeta, sin el texto «Vencida».
- `vue-tsc`, 61 pruebas de vitest y la build de producción correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.9; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.9)
