[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.ja.md)

# Todo Flow v0.2.12

Los nueve iconos de la barra lateral se han redibujado en un estilo lineal coherente sobre rejilla de 24, cada uno acorde a su función, y se han agrandado de 19px a 21px.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **Los iconos no correspondían a su función**: varios usaban glifos genéricos (Tareas un tablero, Cuadrantes una rejilla simple, Completadas una marca suelta), lo que perjudicaba el reconocimiento. Ahora cada icono está diseñado para su significado.

## Mejoras

- **Los nueve iconos redibujados** sobre rejilla de 24, trazo 1.6 y extremos redondeados: Tareas es una lista con marcas, Calendario lleva anillas y cabecera, Cuadrantes son cuatro cuadrados, Enfoque es una diana concéntrica, Hábitos es una flecha circular, Estadísticas es una línea base con tres barras ascendentes, Completadas es un círculo con marca, Papelera un cubo con tapa y Ajustes un engranaje con hueco central.
- **Iconos más grandes**: de 19px a 21px, más claros y equilibrados en la barra de 50px.
- **Sin repeticiones**: cada glifo es distinto, resolviendo las confusiones entre Hábitos y Estadísticas y entre Completadas y Tareas.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.12-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.12-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.12-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.12-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.11 o anterior: instala encima; los datos no se tocan.
- Solo cambia el dibujo de los iconos; datos, protocolo y ajustes no se modifican.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Los nueve SVG de la barra se renderizan, declaran ancho `21` y se componen de 2 a 7 trazados cada uno.
- Se revisaron capturas ampliadas una a una: las formas coinciden con su significado, ningún icono se repite y el grosor es uniforme.
- `vue-tsc`, 61 pruebas de vitest, la build de producción y `go vet` correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.12; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.12)