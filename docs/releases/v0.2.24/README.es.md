[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.ja.md)

# Todo Flow v0.2.24

Corrige que todo acabara en una sola columna al importar (las columnas de TickTick ahora son columnas reales del tablero) y elimina la flecha de plegado de las cabeceras.

## Correcciones

- **Una sola columna tras importar**: la versión anterior convertía `Column Name` de TickTick en *sección*, pero el tablero de inicio se divide por **lista**, así que las secciones quedaban ocultas y todo se apilaba en la columna Inbox. Ahora cada columna se crea como **lista** — aquí «una lista = una columna» — y el diseño multicolumna vuelve de inmediato.
- **Flecha de plegado en la cabecera**: el chevron `∨` ha desaparecido; las columnas no se pliegan y el título ya no tiene un elemento delante.

## Mejoras

- La deduplicación es por columna, así que tareas con el mismo título y fecha en columnas distintas ya no se fusionan (en la muestra las filas omitidas bajaron de 15 a 8).
- Se limpiaron los enlaces `toggle-collapse` asociados.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.24-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.24-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.24-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.24-windows-amd64-setup.exe /S`.

## Si ya importaste con v0.2.23

Ese lote está en una única columna Inbox y los nombres de columna nunca se guardaron, así que hay que importarlo de nuevo:

1. Ajustes → Datos → Lista de copias: si existe una copia automática anterior a la importación, **restáurala** (lo más limpio).
2. Sin copia: abre la columna Inbox en vista de lista, entra en selección múltiple, borra las tareas importadas (van a la papelera) y vuelve a importar.
3. Con v0.2.24 instalada, ejecuta Ajustes → Datos → Importar → elige el CSV de TickTick.

## Notas de actualización

- Desde v0.2.23 o anterior: instala encima; los datos no se tocan.
- Solo cambian la agrupación al importar CSV y la cabecera de columna; modelo de datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Importación real en una base temporal: `tasks=760 lists=38 tags=2 skipped=8 errors=0` y cero secciones (las columnas son listas); 105 completadas, 572 de todo el día, 9 con repetición, 9 subtareas.
- Ida y vuelta: exportar y reimportar mantiene los conteos (760 → 760 tareas, 38 → 38 listas).
- Cabeceras: cuatro columnas (una vacía), `.col-head .collapse` es **0**, solo queda el botón de añadir.
- `go vet`, `go test ./app/...`, `vue-tsc`, 61 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: importar el CSV exportado en el cliente oficial de TickTick; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.24)
