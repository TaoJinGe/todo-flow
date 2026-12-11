[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.ja.md)

# Todo Flow v0.2.27

Las barras de desplazamiento de las columnas ahora se ocultan por defecto y aparecen al pasar el ratón o al desplazarse, con un estilo moderno redondeado.

## Mejoras

- **Ocultas por defecto**: ya no hay una barra gris permanente en la columna. Al pasar el ratón por una columna, o al desplazarse dentro de ella, el tirador aparece; se oculta unos 0,9 s después de dejar de desplazarse.
- **Estilo moderno**: 10px de ancho, `border-radius: 999px`, sin flechas, tirador translúcido `rgba(150,158,170,0.55)` que se oscurece a `0.85` al pasar el ratón, pista totalmente transparente y un borde transparente de 3px que lo hace parecer una tira flotante.
- **Sin saltos de maquetación**: `scrollbar-gutter: stable` reserva el espacio, así que las tarjetas no se mueven cuando aparece o desaparece.
- **Consistencia en toda la app**: `.scroll` definía `scrollbar-width: thin`, lo que hace que Chromium **ignore** `::-webkit-scrollbar`; por eso las barras nativas con flechas nunca se estilizaban. Al quitarlo, todas las áreas usan el tirador redondeado translúcido.

## Correcciones

- **Barras nativas con flechas que ignoraban los estilos**: `scrollbar-width` y `::-webkit-scrollbar` son mutuamente excluyentes; ahora solo se usan los pseudo-elementos.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.27-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.27-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.27-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.27-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.26 o anterior: instala encima; los datos no se tocan.
- Solo estilos; modelo de datos y protocolo de sincronización sin cambios.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Estilos calculados: `::-webkit-scrollbar` de 10px, tirador con `border-radius: 999px`, `scrollbar-gutter: stable` y 10px reservados (`offsetWidth - clientWidth`).
- Capturas de tres estados (coordenadas escaladas por el ratio de píxeles 1,25): con el ratón fuera de la columna **no hay barra**; al pasar el ratón aparece una tira redondeada; al desplazarse también se ve (`col-body.scrolling`).
- El desplazamiento sigue funcionando: una rueda real por CDP movió `scrollTop 0 → 200`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.27)
