[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.ja.md)

# Todo Flow v0.1.1

Esta versión solo modifica el instalador. Las funciones de escritorio son idénticas a v0.1.0; el formato de datos, el protocolo de sincronización y el esquema de la base de datos no cambian.

## Novedades

- **Elección del idioma de instalación**: la primera página ofrece 简体中文 / English / 繁體中文 / 日本語 / Español, con el idioma del sistema por defecto. Si eliges otro idioma, el instalador se reinicia una vez en ese idioma y todas las páginas y botones posteriores lo usan.
- **Elección de la unidad de instalación**: la página de ubicación incluye un desplegable que muestra solo las unidades fijas y extraíbles reales del equipo (las unidades ópticas y las virtuales `subst` no aparecen). Al cambiar de unidad, la ruta pasa a `<unidad>:\Program Files (x86)\Todo Flow`; solo cambia la letra de unidad.
- **Espacio libre**: la página muestra el espacio libre real de la unidad de destino y se actualiza al cambiar de unidad.

## Correcciones

- Corregido que la interfaz del instalador estuviera solo en inglés: ahora están traducidas la página de idioma, la de bienvenida, la de ubicación, la final y los avisos.
- Corregida la carpeta vacía que quedaba tras desinstalar (el directorio de trabajo del desinstalador seguía dentro de la carpeta de instalación).

## Mejoras

- La ubicación de instalación por defecto pasa a `C:\Program Files (x86)\Todo Flow`, igual que muestra el asistente.
- El instalador escribe `InstallLocation` en el registro, de modo que una instalación posterior reutiliza la carpeta elegida.
- La versión del instalador se inyecta desde la variable de compilación, evitando que el paquete y el programa difieran.
- La instalación y desinstalación silenciosas (`/S`) siguen funcionando y nunca muestran la página de idioma.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.1.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.1.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/SHA256SUMS.txt) |

**No** se publican versiones de escritorio para macOS / Linux ni para Windows ARM64: esas plataformas no se han verificado en hardware real.

## Instalación

1. Ejecuta `todoflow-0.1.1-windows-amd64-setup.exe`.
2. Elige el idioma en la primera página; si lo cambias, el instalador se reinicia una vez.
3. En «Elegir ubicación de instalación» confirma la carpeta — por defecto `C:\Program Files (x86)\Todo Flow`. Para otra unidad usa el desplegable o Examinar.
4. Pulsa Instalar. Se requieren permisos de administrador.
5. Instalación silenciosa: `todoflow-0.1.1-windows-amd64-setup.exe /S` (carpeta por defecto, idioma del sistema).
6. Portable: descomprime `todoflow-0.1.1-windows-amd64.zip` y ejecuta `todoflow.exe`.
7. En el primer inicio la aplicación crea su base de datos y ajustes en `%LOCALAPPDATA%\TodoFlow`. La cuenta es opcional; funciona totalmente en local.

## Notas de actualización

- Desde v0.1.0: basta con instalar v0.1.1. Las funciones y el formato de datos no cambian.
- **La ubicación de instalación ha cambiado**: v0.1.0 se instalaba en `C:\Program Files\Todo Flow\Todo Flow`, mientras que v0.1.1 usa por defecto `C:\Program Files (x86)\Todo Flow`. Desinstala la versión anterior desde «Aplicaciones y características» antes de instalar esta, para no tener dos copias. La desinstalación no borra los datos de `%LOCALAPPDATA%\TodoFlow`.
- **No hay clave de firma de actualizaciones** configurada; el cliente muestra la actualización como no firmada y solo verifica la integridad SHA-256.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos, así que puedes verificarlos tras la descarga.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido. Verifica el hash antes de ejecutarlo.
- El servidor de sincronización se distribuye con el registro desactivado (`ALLOW_REGISTRATION=false`); actívalo brevemente para crear la primera cuenta y vuelve a desactivarlo.
- En producción termina TLS en un proxy inverso; usa un secreto JWT aleatorio de al menos 32 caracteres y no subas `docker/.env`.

## Alcance de la verificación

- Compilado con `makensis 3.13` (5 tablas de idioma, 4 páginas); la versión del instalador es `0.1.1`.
- Verificado en hardware real con capturas: página de idioma (chino simplificado por defecto, botones Aceptar/Cancelar), página de ubicación con `C:\Program Files (x86)\Todo Flow`, cambio de unidad que solo modifica la letra y interfaz completamente en inglés tras elegir English.
- La instalación silenciosa en la carpeta por defecto produjo `todoflow.exe` versión `0.1.1` con `DisplayName / DisplayVersion / InstallLocation` correctos; la desinstalación silenciosa eliminó carpeta, registro y accesos directos.
- GitHub Actions pasó las cinco tareas en el commit de la versión.
- **Sin verificar**: firma de código del instalador, Docker en ejecución, macOS/Linux/ARM64 en hardware real.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.1)
