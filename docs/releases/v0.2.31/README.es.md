[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.ja.md)

# Todo Flow v0.2.31

Se acabó el recuadro alrededor del cuerpo: ahora es una superficie de escritura limpia. Las filas las decide Enter (el ajuste automático no cuenta) y solo el `+` de una fila añade una casilla marcable.

## Correcciones

- **Aparecía un recuadro en el editor del cuerpo**: la regla global `textarea:focus` añade borde de acento y un halo de 3px, y los campos del cuerpo y del título de subtarea no la reiniciaban. Ahora ambos reinician `border`, `box-shadow`, `background` y `outline`, así que una línea enfocada se ve igual que el texto normal.
- **El ajuste automático contaba como línea nueva**: antes un bloque de texto abarcaba todo un párrafo. Ahora **solo Enter abre una fila** — cada línea es su propio bloque con su propio `+`.

## Novedades

- **Enter divide líneas**: al pulsar Enter en el cuerpo se crea una fila vacía debajo y recibe el foco, con el cursor en su sitio.
- **Retroceso fusiona**: el retroceso en una fila vacía la elimina y deja el cursor al final de la fila anterior.
- **El `+` de la fila inserta una subtarea**: al pulsar el `+` del inicio de una fila se inserta debajo una fila de subtarea con casilla; el título queda seleccionado para escribir encima.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.31-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.31-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.31-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.31-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.30 o anterior: instala encima; los datos no se tocan.
- El formato guardado no cambia (texto con marcas `[[tf:id]]`); solo cambia el render por líneas, y la exportación a CSV sigue eliminando las marcas.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Estado de foco: el campo del cuerpo informa `border: none / 0px`, `box-shadow: none` y fondo totalmente transparente — ya no hay recuadro.
- Enter: tras escribir «第一行正文» y pulsar Enter, las filas pasaron de 2 a 3 (incluida la fila final), `.notes-input` pasó a 2 y el foco quedó en la nueva fila vacía.
- `+` de fila: al pulsar el `+` de la primera fila el orden quedó `[TEXT, TASK, TEXT]`, con casilla nativa (14×14) en la fila de subtarea y el foco en su título con el texto provisional seleccionado.
- Siete pruebas unitarias de `bodyDoc` (análisis por líneas, serialización, recorte de líneas finales, inserción, borrado, limpieza al exportar); la suite del frontend pasa.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc` y el build de producción pasan; GitHub Actions con cinco tareas en verde.
- La subtarea y el texto temporales creados durante la verificación se limpiaron; no quedan en tus datos.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.31)
