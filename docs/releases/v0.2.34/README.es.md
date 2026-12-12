[绠€浣撲腑鏂嘳(https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.md) 路 **English** 路 [Espa帽ol](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.es.md) 路 [绻侀珨涓枃](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.zh-TW.md) 路 [鏃ユ湰瑾瀅(https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.ja.md)

# Todo Flow v0.2.34

Cuatro cosas: el menú de columna ya no se recorta, solo hay uno abierto y se cierra al hacer clic fuera, las columnas tienen el ancho de TickTick y los ajustes son una ventana flotante arrastrable.

## Correcciones

- **The leftmost column's menu was cut in half**: it used to render inside the column (`position: absolute`) and was clipped by the scroll container and the column itself. It is now teleported to `body` with `position: fixed` and clamped to the window bounds, so no column position can clip it.
- **Repeated right-clicks left several menus open, and outside clicks did not dismiss them**: the menu state is now owned by the board, so exactly one is open at a time; clicking anywhere outside, pressing `Esc`, or choosing an item closes it.
- **Column width**: the default moved from 282 to **320**, matching the reference layout.

## Novedades

- **Settings are a floating window**: clicking the settings icon in the rail opens a window in place (no page navigation) with all the previous sections and search.
  - drag it anywhere by the title bar;
  - close it by clicking the dimmed area outside, the `鉁昤, or pressing `Esc`;
  - click the icon again to reopen;
  - the standalone `/settings` page and route are gone, and the "Go to updates" link inside About now switches sections in this window.

## Descargas

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.34-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-0.2.34-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.34-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-0.2.34-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/SHA256SUMS.txt) |

## Instalación

1. Run `todoflow-0.2.34-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.34-windows-amd64-setup.exe /S`.

## Notas de actualización

- From v0.2.33 or earlier: install over the existing version; data is untouched.
- The column width is a setting (`appearance.boardColumnWidth`) whose default is now 320; if you changed it manually your own value stays (Settings 鈫?Appearance).
- The settings window position is not persisted; it opens centred each time.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Avisos de seguridad

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Alcance de la verificación

- Column menu: right-clicking the leftmost column shows the menu at `(120,120)`, fully visible; after right-clicking a second column the `.col-menu` count is still **1**; clicking empty space takes it to **0**.
- Column width: every column measures `320px`.
- Settings window: clicking the rail icon opens it (13 sections), dragging the title bar moved it from `(278,82)` to `(538,156)`; closing via the backdrop, via `鉁昤, and reopening all passed.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the settings window layout at very small window sizes (1280脳800 and up was checked); code signing, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.34)
