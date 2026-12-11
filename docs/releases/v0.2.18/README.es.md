[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.ja.md)

# Todo Flow v0.2.18

El campo de renombrado del título de columna ahora es idéntico al campo para nombrar un grupo nuevo.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **El campo de renombrado era diminuto y negro**: el input del título no tenía `type="text"`, así que no se aplicaba ninguno de los estilos base (fondo, borde de 1px, radio, relleno, `outline: none`) y caía en los del navegador — borde `inset` grueso y `outline: auto` — que se veía como una cajita negra. Ahora lleva `type="text"` y sigue al campo de añadir grupo: 30px de alto, relleno `0 9px`, radio 8px, fuente 12px.
- **El campo de añadir grupo tenía el mismo fallo latente**: también recibió `type="text"`, así que ambos son realmente iguales.

## Mejoras

- El campo de renombrado se estira en la cabecera (`flex: 1`), así que su ancho sigue a la columna en lugar de 130px fijos.
- Al enfocarse se comporta como el de añadir grupo: solo el borde toma el color de acento, sin halo.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.18-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.18-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.18-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.18-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.17 o anterior: instala encima; los datos no se tocan.
- Solo cambia el estilo de los campos; datos, protocolo y ajustes no se modifican.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Ambos campos miden igual: 30px de alto, relleno `0 9px`, radio 8px, fuente 12px, fondo blanco, borde `0.8px solid`, color de foco `rgb(59,130,246)`, `box-shadow: none`, `outline: none`, `type="text"`.
- La diferencia de ancho es intencional: renombrar 190px (ocupa el resto de la cabecera) frente a añadir grupo 266px (ancho de columna).
- Captura: mismo borde, radio y fuente que el campo de añadir grupo; el contorno negro grueso desapareció.
- `vue-tsc`, 61 pruebas de vitest, build de producción y `go vet` correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.18)
