[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.ja.md)

# Todo Flow v0.2.1

Corrige un exceso de eliminación en v0.2.0: solo debía quitarse la barra lateral expandible, no los iconos de la barra izquierda. Esta versión restaura esos accesos y hace que la app abra en el tablero de Tareas.

## Novedades

- Sin funciones nuevas; solo se restaura la navegación y se corrige la página inicial.

## Correcciones

- **Restaurada la barra de iconos izquierda**: en v0.2.0 quedaba un solo icono. Vuelve a tener logo + tablero Tareas + Hoy / Bandeja de entrada / Calendario / Cuadrantes / Enfoque / Hábitos / Estadísticas, con Completadas / Papelera / Ajustes abajo (11 botones).
- **Arranca en el tablero de Tareas**: `general.defaultPage` pasa a "board" (ruta `/`) y `general.restoreLastLocation` se desactiva por defecto; ambos siguen siendo configurables.
- Se restauran las rutas de esas vistas y el elemento «Hoy» del menú de la bandeja.

## Mejoras

- La barra lateral expandible sigue eliminada y la página inicial sigue siendo el tablero con una columna por lista.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.1-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. En la última página puedes marcar «Ejecutar Todo Flow ahora».
4. Instalación silenciosa: `todoflow-0.2.1-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.0: instala encima; los datos no se tocan y vuelven los iconos.
- Desde v0.1.x: la interfaz es «tablero único + barra de iconos»; la barra lateral ya no existe.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- CDP: ruta `/`, 11 botones en la barra, sin `.sidebar`, tablero con 4 columnas; el segundo icono abre `/today` (46 tarjetas).
- Instalación silenciosa con `todoflow.exe` 0.2.1; desinstalación limpia; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.1)
