[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.ja.md)

# Todo Flow v0.2.22

La barra «Añadir tarea» del modal de edición baja un poco, así deja de pegarse al cuerpo y de comerse su espacio.

## Novedades

- Esta versión no añade funciones.

## Correcciones

- Esta versión no incluye correcciones.

## Mejoras

- **Más aire entre el cuerpo y la barra «Añadir tarea»**: antes quedaba justo debajo del cuerpo (unos 8px) y parecía parte de él. El margen superior es ahora de 12px, así que la separación medida pasó de 8px a **20px**, dejando respirar al cuerpo y un objetivo más cómodo a la barra.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.22-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.22-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.22-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.22-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.21 o anterior: instala encima; los datos no se tocan.
- Solo cambia el espaciado; datos, protocolo y ajustes siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- La separación entre el cuerpo y la barra es de **20px** (antes 8px), con la barra en `y=281`.
- Captura: un espacio claro separa ahora el cuerpo de la barra «Añadir tarea».
- `vue-tsc`, 61 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- Instalación silenciosa con `todoflow.exe` 0.2.22; desinstalación limpia.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.22)
