[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.ja.md)

# Todo Flow v0.2.11

Pulido: la barra de añadir tarea es más clara y ancha, el icono de Hábitos ya no se repite con Estadísticas y la ayuda de la barra lateral aparece al instante.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **El icono «Hábitos» repetía «Estadísticas»**: ambos eran gráficos de barras que solo cambiaban de altura. Hábitos pasa a ser un círculo con una marca y Estadísticas conserva las barras, así que los ocho iconos se distinguen.
- **Ayuda emergente con retardo**: antes usaba el atributo nativo `title`, que tarda cerca de un segundo. Ahora la dibuja la app y aparece en el instante en que el puntero entra, centrada en el icono, con burbuja oscura y texto blanco.

## Mejoras

- **Barra de añadir más clara**: el fondo pasa de `#f5f5f5` a `#fafafa` (el tema oscuro también se aclara) y el borde es más tenue, así no pesa más que las tarjetas.
- **Barra de añadir más ancha**: sobresale 6px a cada lado de las tarjetas y coincide con el ancho de la columna; el radio sube de 7px a 8px para igualar las tarjetas.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.11-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.11-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.11-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.11-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.10 o anterior: instala encima; los datos no se tocan.
- Solo cambian detalles de interfaz; datos, protocolo y ajustes no se modifican.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Barra de añadir: `x` pasa de 68 a 62 y el ancho de 266 a 278 (las tarjetas siguen en 68/266), fondo medido `rgb(250, 250, 250)`.
- Iconos: Hábitos usa el círculo con marca y Estadísticas conserva las barras; las ocho etiquetas son Tareas/Calendario/Cuadrantes/Enfoque/Hábitos/Estadísticas/Completadas/Papelera/Ajustes.
- Ayuda emergente: `.rail-tip` aparece con «习惯» en menos de 20ms desde `mouseenter`, con `transition-duration: 0s`, y los botones ya no llevan `title` nativo.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 pruebas de vitest y la build de producción correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.11; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.11)
