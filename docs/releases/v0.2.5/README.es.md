[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.ja.md)

# Todo Flow v0.2.5

Se elimina la fila de iconos de la esquina superior derecha y se corrige que la bandeja no pudiera recuperar la ventana tras cerrarla.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- **La bandeja no recuperaba la ventana (importante)**: al gestionar el cierre, Wails v3 ejecuta primero los hooks de forma síncrona y después despacha los listeners normales en goroutines; el listener que destruye la ventana lo registra el propio Wails al crearla. Por eso `e.Cancel()` dentro de `OnWindowEvent` nunca impedía la destrucción: tras pulsar la X la ventana se destruía de verdad, el icono de la bandeja seguía ahí y `Show()` sobre una ventana destruida no hace nada, así que ni el clic izquierdo ni «Abrir ventana principal» respondían.
  Ahora el cierre se intercepta con `RegisterHook`, se cancela antes del despacho y la ventana solo se oculta.
- **Iconos fantasma**: cambiar el idioma ya no destruye y recrea la bandeja (la destrucción es asíncrona y deja un icono sin manejador de clic); se reutiliza la instancia y solo se reconstruye el menú.

## Mejoras

- **Iconos de la esquina superior derecha eliminados**: la barra superior solo muestra el título «Todo» y la cabecera de lista conserva título, conmutador lista/tablero y selectores de orden/agrupación. Desaparecen nueve botones.
- Siguen accesibles: nueva tarea desde «Añadir tarea» de la columna o `N`; ajustes desde el engranaje de la barra inferior o `Ctrl+Shift+,`; búsqueda con `Ctrl+Shift+F`; ocultar con minimizar o el menú de la bandeja.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.5-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.5-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.5-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.5-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.4 o anterior: instala encima; los datos no se tocan.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Iconos: 0 botones en `.topbar`, 2 en `.title-row`, 9 elementos en la barra lateral.
- Cierre: tras `WM_CLOSE`, `IsWindow=True`, `IsWindowVisible=False` y el proceso sigue vivo: la ventana se oculta, no se destruye.
- Recuperación: al enviar el callback real de la bandeja `wmUserSystray(0x0401)` + `WM_LBUTTONUP` la ventana volvió a estar visible.
- Estado en ejecución: `trayReady=true`, `windowAlive=true`, los 10 elementos del menú presentes.
- `go vet`, `go test ./app/...`, `vue-tsc --noEmit`, 61 pruebas de vitest y la build de producción correctos; instalación silenciosa con `todoflow.exe` 0.2.5.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.5)
