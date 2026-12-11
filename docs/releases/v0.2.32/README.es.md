[绠€浣撲腑鏂嘳(https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.md) 路 **English** 路 [Espa帽ol](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.es.md) 路 [绻侀珨涓枃](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.zh-TW.md) 路 [鏃ユ湰瑾瀅(https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.ja.md)

# Todo Flow v0.2.32

Corrige «las columnas vacías se estrechan»: cada columna mantiene exactamente el ancho configurado, tenga tareas o no.

## Correcciones

- **Empty columns collapsed into slivers**: a column with no tasks carries the `empty` modifier, and `board-view.css` happened to define a generic `.empty { flex: 1 }` (intended for the "whole board is empty" placeholder). CSS class selectors do not care about the element, so the rule also hit empty columns, turning them from `flex: 0 0 auto` into stretchable `flex: 1` 鈥?and as soon as the board overflowed horizontally, empty columns were squashed to about 110px.
  - The board placeholder is now `.board-empty`, plus an explicit `.column.empty { flex: 0 0 auto }` as a safety net.
- **Columns squeezed when overflowing**: after the fix, nine columns (five of them empty) all measure 282px with `flex-shrink: 0`, with or without horizontal overflow.

## Descargas

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.32-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-0.2.32-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.32-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-0.2.32-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/SHA256SUMS.txt) |

## Instalación

1. Run `todoflow-0.2.32-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.32-windows-amd64-setup.exe /S`.

## Notas de actualización

- From v0.2.31 or earlier: install over the existing version; data is untouched.
- Only CSS selectors and a class name changed; the data model and sync protocol are unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Avisos de seguridad

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Alcance de la verificación

- Reproduction: five new empty columns made the board overflow (`scrollWidth 2081 > clientWidth 1485`); the empty columns then had `flex-shrink: 1` and measured 111鈥?13px.
- After the fix, under the same conditions: all nine columns measure 282px with `flex-shrink: 0`, and the board still scrolls horizontally.
- The five temporary columns were removed with the context menu's "Delete this column", leaving the original four.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: code signing, Docker, macOS/Linux/ARM64 hardware.

[Back to the release page](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.32)
