[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.ja.md)

# Todo Flow v0.2.30

Corrige el callejón sin salida en el que borrar la columna de la bandeja siempre mostraba «no se puede eliminar la bandeja de entrada». Ahora también se puede «borrar»: se vacían sus tareas y la columna se oculta del tablero. Cualquier otra columna se puede ocultar directamente y todo vuelve con un clic.

## Correcciones

- **Borrar la columna de la bandeja fallaba siempre**: la bandeja es integrada y no se puede eliminar en la capa de datos, así que «Eliminar esta columna» solo mostraba «no se puede eliminar la bandeja de entrada» sin hacer nada. Ahora se comporta como esperas:
  - al borrar la columna de la bandeja aparece «Se vaciarán las N tareas de la bandeja (a la papelera) y se ocultará la columna. La bandeja es integrada y no se puede eliminar. ¿Continuar?»; al confirmar, las tareas van a la papelera y la columna desaparece del tablero;
  - las listas normales se siguen borrando de verdad, con sus tareas.
- **Mensaje del backend**: ahora dice «no se puede eliminar la bandeja de entrada (elimina la columna en el tablero para vaciarla y ocultarla)», para que se entienda desde donde se dispare.

## Novedades

- **Ocultar esta columna**: el menú contextual de cada columna de lista incorpora «Ocultar esta columna», que no toca datos y solo la aparta del tablero.
- **Restaurar con un clic**: cuando hay columnas ocultas, al final del tablero aparece «N columna(s) ocultas — restaurar», que las recupera todas. El estado vive en `localStorage`: sobrevive al reinicio, no se sube y no se sincroniza.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.30-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.30-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.30-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.30-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.29 o anterior: instala encima; los datos no se tocan.
- El estado de ocultación vive solo en el `localStorage` de este equipo: no se escribe en la base de datos ni se sincroniza.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- El diálogo de borrado de la bandeja dice «将清空收集箱中的 44 条任务（进回收站）并从看板隐藏这一列。收集箱是内置清单，无法真正删除。继续？»; al cancelar la columna sigue ahí (no se ejecutó la acción destructiva sobre datos reales).
- «Ocultar esta columna»: el menú es `["编辑","清空本列","隐藏本列","删除本列"]`; ocultar pasó el tablero de 4 a 3 columnas, quitó Inbox y mostró «已隐藏 1 列，点这里恢复».
- Restaurar: al pulsarlo el orden volvió a `[Inbox, 项目看板4978, 导入清单, 导入日历]`, el botón desapareció y `localStorage.tf.hiddenColumns` volvió a `[]`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la ruta destructiva de borrar la bandeja (para no borrar tus datos; solo se probaron el diálogo y la cancelación); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.30)
