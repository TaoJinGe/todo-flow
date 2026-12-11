[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.ja.md)

# Todo Flow v0.2.23

Compatible con las copias CSV de TickTick (v7.2) en ambos sentidos: la importación las lee fielmente y la exportación genera el formato propio de TickTick.

## Novedades

- **Compatibilidad de copias TickTick, en ambos sentidos**:
  - **Importar**: Ajustes → Datos → Importar, elige el `.csv` exportado por TickTick. Se manejan los tres bloques de metadatos (Date / Version / Status) y la cabecera oficial de 25 columnas.
  - **Exportar**: Ajustes → Datos → Exportar CSV produce ahora el formato TickTick v7.2 (metadatos y cabecera `Folder Name … projectKind`), que TickTick puede importar directamente.

## Correcciones

- **Con la primera columna vacía no se importaba nada**: el analizador exigía que la primera columna tuviera contenido, pero en las copias de TickTick `Folder Name` suele estar vacío. Ahora basta con que algún campo tenga valor y exista título.
- **Las tareas de todo el día se iban un día antes**: TickTick escribe marcas UTC (`2026-12-10T16:00:00+0000` con `Asia/Shanghai`) y la fecha se tomaba en UTC. Ahora se convierte primero a hora local.
- **Las tareas completadas entraban como pendientes**: TickTick usa la columna `Status` (0 normal / 2 completada / -1 abandonada) en vez de una casilla. La finalización sale ahora de `Status`.
- **Se perdían las columnas del tablero**: `Column Name` es la columna kanban dentro de la lista; ahora se recrea como sección y las tareas se colocan en ella, conservando el tablero original.
- **Las tareas de tipo checklist no se dividían**: usan el prefijo `▫` en el cuerpo y `\r` como separador de línea. Ahora se separan en notas más subtareas — las dos tareas de la muestra dieron siete subtareas.
- **Las reglas de repetición fallaban al importar**: la app guarda JSON de `repeat.Rule`, así que pasarle `FREQ=DAILY` daba "regla de repetición no válida". Ahora hay conversión en ambos sentidos.
- **El desplegable de repetición no guardaba**: escribía palabras sueltas como `daily` mientras el backend espera JSON, así que guardar siempre fallaba. El frontend ahora serializa JSON correcto.

## Mejoras

- **El diálogo de importación** incluye los filtros "Copia de TickTick" y "Todos los archivos", ya no se limita a `.json`.
- **La deduplicación distingue el estado**: una tarea completada y otra pendiente con el mismo título y fecha ya no se confunden.
- **También se mapean** la fecha de inicio, las etiquetas y el `INTERVAL` de la RRULE.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.23-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.23-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.23-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.23-windows-amd64-setup.exe /S`.

## Importar tu propia copia de TickTick

1. Exporta la copia CSV desde TickTick.
2. Abre Todo Flow → Ajustes → Datos → Importar → elige ese `.csv`.
3. Revisa el resumen de la vista previa y aplica.

Verificado con una copia real de 761 filas: **753 tareas, 38 secciones, 2 etiquetas, 0 errores**.

## Notas de actualización

- Desde v0.2.22 o anterior: instala encima; los datos no se tocan.
- Solo cambian la importación/exportación CSV y la serialización de repetición; modelo y protocolo siguen igual.
- **Diferencias conocidas**: la columna `Reminder` de TickTick no se importa (la interfaz de recordatorios ya no existe); `Created Time` / `Completed Time` se registran como el momento de la importación.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Importación real en una base temporal (tus datos no se tocaron): `tasks=753 sections=38 tags=2 skipped=15 errors=0`; 105 completadas (ocho más eran filas duplicadas), 565 de todo el día, 748 con sección, 9 con repetición, 9 subtareas.
- Conversión de fecha: `2026-12-10T16:00:00+0000` (Asia/Shanghai, todo el día) entra como `2026-12-11` local.
- Tareas checklist: `翻译软件待办` dio 1 subtarea y `GEO项目流程` dio 6.
- Ida y vuelta: exportar y reimportar mantiene los conteos (748 → 748 tareas, 38 → 38 secciones).
- La aritmética se contrastó con un script independiente: 761 filas − 15 duplicadas + 7 subtareas = 753.
- `go vet`, `go test ./app/...`, `vue-tsc`, 61 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: importar el CSV exportado en el cliente oficial de TickTick (no está instalado aquí); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.23)
