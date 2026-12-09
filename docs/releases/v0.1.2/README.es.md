[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.ja.md)

# Todo Flow v0.1.2

Esta versión corrige dos defectos del instalador de v0.1.1. Las funciones de escritorio, el formato de datos, el protocolo de sincronización y el esquema de la base de datos no cambian.

## Novedades

- Esta versión no añade funciones; solo corrige defectos del instalador.

## Correcciones

- **Corregido: al elegir otra unidad en el desplegable de la página de ubicación, la ruta de la izquierda no cambiaba.**
  Causa: cuando llegaba la notificación de cambio del desplegable, el texto del cuadro combinado aún no se había actualizado, así que el instalador leía la unidad anterior y calculaba la misma ruta. Ahora la unidad se deduce del índice del elemento seleccionado, con la misma regla usada para llenar la lista.
  Antes/después: en v0.1.1 el desplegable mostraba `D:` mientras la ruta seguía en `C:\Program Files (x86)\Todo Flow`; con la corrección ambas pasan a `D:\Program Files (x86)\Todo Flow`.
- **Corregido: el texto del desplegable se podía seleccionar y se resaltaba en azul.**
  Causa: el cuadro combinado usaba un estilo editable. Ahora es una lista de solo selección: el texto no se puede editar ni seleccionar; al pulsar se abre la lista y un clic cambia la unidad.

## Mejoras

- El cambio de unidad ya no depende del texto de la interfaz, eliminando comportamientos dependientes del orden de mensajes de Windows.
- La versión del instalador se sigue inyectando desde la variable de compilación (esta versión: `0.1.2`).

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.1.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.1.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/SHA256SUMS.txt) |

**No** se publican versiones de escritorio para macOS / Linux ni para Windows ARM64: esas plataformas no se han verificado en hardware real.

## Instalación

1. Ejecuta `todoflow-0.1.2-windows-amd64-setup.exe`.
2. Elige el idioma de instalación (por defecto, el del sistema).
3. En «Elegir ubicación de instalación» confirma la carpeta — por defecto `C:\Program Files (x86)\Todo Flow`. Para otra unidad, abre el desplegable de la derecha y elige una; la ruta pasa a `<unidad>:\Program Files (x86)\Todo Flow`. Examinar sigue permitiendo elegir cualquier carpeta.
4. Pulsa Instalar. Se requieren permisos de administrador.
5. Instalación silenciosa: `todoflow-0.1.2-windows-amd64-setup.exe /S` (carpeta por defecto, idioma del sistema).
6. Portable: descomprime `todoflow-0.1.2-windows-amd64.zip` y ejecuta `todoflow.exe`.
7. En el primer inicio la aplicación crea su base de datos y ajustes en `%LOCALAPPDATA%\TodoFlow`. La cuenta es opcional; funciona totalmente en local.

## Notas de actualización

- Desde v0.1.1: instala v0.1.2 encima; el instalador reutiliza el `InstallLocation` registrado. Desinstalar v0.1.1 no borra los datos de `%LOCALAPPDATA%\TodoFlow`.
- Desde v0.1.0: v0.1.0 se instalaba en `C:\Program Files\Todo Flow\Todo Flow`. Desinstálalo desde «Aplicaciones y características» y luego instala esta versión (por defecto `C:\Program Files (x86)\Todo Flow`) para evitar dos copias.
- **No hay clave de firma de actualizaciones** configurada; el cliente muestra la actualización como no firmada y solo verifica la integridad SHA-256.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos, así que puedes verificarlos tras la descarga.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido. Verifica el hash antes de ejecutarlo.
- El servidor de sincronización se distribuye con el registro desactivado (`ALLOW_REGISTRATION=false`); actívalo brevemente para la primera cuenta y vuelve a desactivarlo.
- En producción termina TLS en un proxy inverso; usa un secreto JWT aleatorio de al menos 32 caracteres y no subas `docker/.env`.

## Alcance de la verificación

- Compilado con `makensis 3.13`; la versión del instalador es `0.1.2`.
- Cambio de unidad verificado con **ratón real** (`SetCursorPos` + `mouse_event`, sin mensajes sintéticos): C: ↔ E: correctos y solo cambia la letra; el texto del desplegable no se puede seleccionar (`CBS_DROPDOWNLIST`).
- La instalación silenciosa en la carpeta por defecto produjo `todoflow.exe` versión `0.1.2` con `DisplayVersion / InstallLocation` correctos; la desinstalación silenciosa eliminó carpeta, registro y accesos directos.
- GitHub Actions pasó las cinco tareas en el commit de la versión.
- **Sin verificar**: firma de código del instalador, Docker en ejecución, macOS/Linux/ARM64 en hardware real.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.2)
