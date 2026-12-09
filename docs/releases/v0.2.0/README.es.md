[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.ja.md)

# Todo Flow v0.2.0

Interfaz simplificada: la aplicación se reduce a una única página de tablero «Tareas», y se corrigen el icono duplicado de la bandeja y la proporción de la casilla. El formato de datos, el protocolo de sincronización y el esquema no cambian.

## Novedades

- **Tablero único**: al abrir la aplicación se entra en «Tareas»; cada columna es una lista y las tareas siguen mostrándose como tarjetas. La barra superior permite cambiar agrupación, orden y modo lista/tablero.
- **Ejecutar al terminar la instalación**: la última página del instalador incluye «Ejecutar Todo Flow ahora», desmarcado por defecto; si se marca, la aplicación se abre al pulsar Finalizar.

## Correcciones

- Corregidos los dos iconos simultáneos en la bandeja: se creaba al crear la ventana y `general.language` la volvía a crear en la pasada inicial de ajustes; como Wails registra la bandeja de forma diferida en `app.Run`, destruir y crear dejaba un icono imposible de quitar. Ahora solo se reconstruye si el idioma cambia (al iniciar se crea una vez).
- Corregida la casilla de tarea ligeramente achatada: `box-sizing: border-box` restaura 18×18 (antes 21,6×18).

## Mejoras

- Solo queda la barra de iconos de 50px: logo, Tareas y, abajo, Completadas / Papelera / Ajustes. La barra lateral expandible desaparece.
- Las entradas Hoy / Mañana / Próximos 7 días / Calendario / Cuadrantes / Enfoque / Hábitos / Estadísticas se retiraron de la interfaz; las rutas antiguas redirigen a Tareas y el código de esas vistas se conserva.
- Las tareas nuevas se crean con **+** en la barra superior o con el atajo **N**; el estado de sincronización está en Ajustes.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/SHA256SUMS.txt) |

**No** se publican versiones de escritorio para macOS / Linux ni Windows ARM64.

## Instalación

1. Ejecuta `todoflow-0.2.0-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. En la última página puedes marcar «Ejecutar Todo Flow ahora».
4. Instalación silenciosa: `todoflow-0.2.0-windows-amd64-setup.exe /S`.
5. Portable: descomprime `todoflow-0.2.0-windows-amd64.zip` y ejecuta `todoflow.exe`.

## Notas de actualización

- Desde v0.1.x: instala encima; `InstallLocation` y los datos locales se conservan.
- **La interfaz cambia bastante**: desaparecen la barra lateral y las entradas de varias vistas; todas las tareas se muestran como columnas por lista en un único tablero. No se borraron ni migraron datos.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.
- En producción termina TLS en un proxy inverso y usa un secreto JWT aleatorio de al menos 32 caracteres.

## Alcance de la verificación

- Interfaz vía CDP: ruta `/`, cuatro columnas (Inbox / 项目看板4978 / 导入清单 / 导入日历), sin barra lateral, cuatro botones en la barra y casilla de 18×18.
- Bandeja: dos creaciones al iniciar antes del arreglo, una después.
- Instalador: la casilla aparece desmarcada; finalizar sin marcar dejó 0 procesos y marcada inició 1.
- `vue-tsc --noEmit` 0 errores, 61 pruebas de vitest, build de producción, `go vet` y `go test ./app/...` correctos; GitHub Actions con las cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64 en hardware real.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.0)
