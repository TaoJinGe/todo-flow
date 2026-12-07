# Todo Flow v0.1.0

[简体中文](README.md) · [English](README.en.md) · [Español](README.es.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja.md)

> Borrador de preparación. La fecha y los archivos reales son los que muestre la página de descarga. Los artefactos los genera el flujo de Release del repositorio.

## Contenido de esta versión

- Aplicación de escritorio Windows para tareas y gestión del tiempo, offline-first. Los datos se guardan en SQLite local; no requiere cuenta.
- Vistas: Bandeja de entrada, Hoy, Próximos 7 días, Calendario, Cuadrantes, Tablero, Enfoque, Hábitos, Estadísticas, Búsqueda y Papelera.
- Tareas: subtareas, etiquetas, prioridad, fecha/hora límite, repetición, recordatorios, adjuntos y notas Markdown.
- Experiencia: bandeja del sistema, atajo global, inicio automático, notificaciones/No molestar, temas claro/oscuro y centro de ajustes.
- Datos: copia/restauración local, CSV de TickTick, importación/exportación JSON e ICS, comprobación de integridad.
- Idiomas: chino simplificado, inglés, español, chino tradicional y japonés.
- Sincronización opcional: servidor Go + Gin + PostgreSQL con LWW por registro, lápidas, mutaciones idempotentes y pull paginado; incluye Docker y TLS con Caddy.

## Descarga e instalación

- Instalador de Windows / zip portable: consulta los adjuntos de esta página de Release.
- Verificación: `SHA256SUMS.txt` cuando esté disponible. Las actualizaciones exigen suma de comprobación; sin claves de firma se muestran como no firmadas.
- Directorio de datos: `%LOCALAPPDATA%\TodoFlow`. Crea una copia antes de actualizar.

## Servidor (opcional)

```bash
cd docker
cp .env.example .env    # define DOMAIN / POSTGRES_PASSWORD / JWT_SECRET
docker compose --profile tls up -d
```

Activa `ALLOW_REGISTRATION=true` solo mientras creas la primera cuenta; luego vuelve a `false` y reinicia.
Consulta `docs/server-deployment.md` para despliegue, proxy inverso, copias y seguridad.

## Alcance verificado

- Pruebas Go de escritorio y servidor, 61 pruebas unitarias de frontend, comprobación de tipos y build de producción.
- 28 comprobaciones de humo de UI; pruebas de integración con PostgreSQL 16 real (migraciones, idempotencia, cuota, bloqueo de acceso, rotación de tokens).
- El entorno de desarrollo no tiene daemon de Docker; los contenedores y la emisión de certificados Caddy no se ejecutaron localmente. macOS/Linux solo se compilaron de forma cruzada.

## Limitaciones conocidas

- Esta versión no ofrece soporte de ejecución en macOS/Linux, solo configuración de compilación cruzada.
- El despliegue debe configurar sus propias claves de firma de actualizaciones.
- La retención de lápidas para dispositivos mucho tiempo desconectados sigue en revisión; ver `docs/known-issues.md`.

## Enlaces

- Repositorio: https://github.com/TaoJinGe/todo-flow
- Documentación: `docs/`
- Incidencias: https://github.com/TaoJinGe/todo-flow/issues

[Volver al Release](https://github.com/TaoJinGe/todo-flow/releases)