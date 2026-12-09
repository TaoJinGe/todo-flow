[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.ja.md)

# Todo Flow v0.1.4

Esta versión solo cambia el estilo de la casilla de tareas: de círculo a cuadrado redondeado, azul con marca blanca al completar, igual que el logo. Sin cambios de datos ni de funciones.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- Corregido que el icono de marca dentro de una casilla completada se comprimiera a ancho cero (solo se veía un bloque de color).

## Mejoras

- Las casillas son cuadrados redondeados de 5px: contorno cuando están abiertas y cuadrado azul con marca blanca al completar.
- La casilla pequeña de las tarjetas del calendario usa el mismo estilo (4px).
- Al pasar el ratón por una casilla abierta, el borde se resalta con el color de acento.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.1.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.1.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/SHA256SUMS.txt) |

**No** se publican versiones de escritorio para macOS / Linux ni Windows ARM64.

## Instalación

1. Ejecuta `todoflow-0.1.4-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. Instalación silenciosa: `todoflow-0.1.4-windows-amd64-setup.exe /S`.
4. Portable: descomprime `todoflow-0.1.4-windows-amd64.zip` y ejecuta `todoflow.exe`.
5. Los datos viven en `%LOCALAPPDATA%\TodoFlow`; la cuenta es opcional.

## Notas de actualización

- Desde v0.1.3 o anterior: instala encima; se conservan `InstallLocation` y los datos locales.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.
- En producción termina TLS en un proxy inverso y usa un secreto JWT aleatorio de al menos 32 caracteres.

## Alcance de la verificación

- Interfaz real vía CDP con capturas ampliadas: casilla abierta con contorno redondeado, completada en azul con marca blanca (el icono mide 11×11; antes su ancho era 0).
- `vue-tsc --noEmit` 0 errores y build correcto; `go vet` y `go test ./app/...` correctos.
- Instalación silenciosa con `todoflow.exe` 0.1.4 y desinstalación limpia.
- GitHub Actions: cinco tareas en verde en el commit de la versión.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64 en hardware real.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.4)
