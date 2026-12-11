[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.ja.md)

# Todo Flow v0.2.26

Corrige «confirmar Eliminar esta columna no hace nada»: la bandeja de entrada no se puede borrar, pero ahora puedes **vaciar la columna** y los fallos ya no son silenciosos.

## Novedades

- **Vaciar esta columna**: clic derecho en el título de la columna → «Vaciar esta columna» → el diálogo indica cuántas tareas se vaciarán → van a la papelera y la lista se mantiene. Úsalo para vaciar la bandeja de entrada.

## Correcciones

- **Confirmar «Eliminar esta columna» no hacía nada**: el backend rechaza borrar la bandeja de entrada («no se puede eliminar la bandeja de entrada») y el error nunca llegaba a la interfaz. Ahora:
  - un borrado fallido muestra un aviso «no se puede eliminar la bandeja de entrada»;
  - la bandeja ofrece «Vaciar esta columna», que es lo que necesitas para las tareas mal importadas.
- **Textos de confirmación**: vaciar y eliminar tienen confirmaciones distintas, una indica que las tareas van a la papelera y la lista se queda, la otra que se borran juntas.

## Mejoras

- Nuevo `ListService.ClearTasks`: elimina lógicamente todas las tareas de una lista en una transacción, registra los cambios de sincronización y devuelve el número.

## Limpiar las 639 tareas mal importadas

Con esta versión: clic derecho en la columna `Inbox` → «Vaciar esta columna» → confirmar. Las tareas van a la papelera (recuperables), la columna se queda y puedes volver a importar el CSV de TickTick.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.26-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.26-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.26-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.26-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.25 o anterior: instala encima; los datos no se tocan.
- Solo se añaden un punto de vaciado y el aviso de error; modelo y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Lista temporal: el menú muestra `["编辑","清空本列","删除本列"]`; el diálogo dice «将清空清单「tf清空测试」中的 1 条任务（进回收站，可恢复），清单本身保留。继续？»; tras confirmar, las tarjetas pasaron de 1 a 0 y la lista siguió.
- Borrado de la bandeja: aparece el aviso «收集箱不能删除» y la columna se mantiene.
- La lista temporal se eliminó después; los datos reales no se tocaron.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 61 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.26)