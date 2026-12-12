[绠€浣撲腑鏂嘳(https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.md) 路 **English** 路 [Espa帽ol](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.es.md) 路 [绻侀珨涓枃](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.zh-TW.md) 路 [鏃ユ湰瑾瀅(https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.ja.md)

# Todo Flow v0.2.37

Al arrastrar una columna, llevar el puntero al borde izquierdo o derecho del tablero ahora **desplaza el tablero automáticamente**, así que una columna del extremo derecho por fin puede arrastrarse al principio.

## Novedades

- **Edge auto-scroll**: while dragging, when the pointer enters the **80px** zone at the board's left or right edge, the board keeps scrolling in that direction 鈥?even if the pointer stops moving, until the column is brought into view.
- **Faster nearer the edge**: speed ramps linearly from **2 to 14px per frame**; leaving the zone stops it immediately.
- **Live drop target**: the insertion point keeps being recomputed from the other columns' midpoints during the scroll, so the placeholder slides to first/last place and dropping lands there.
- **Both directions, stops at the ends**: scrolling clamps naturally at both ends; releasing, pressing `Esc` or leaving the window stops the auto-scroll instantly.

## Descargas

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.37-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.37-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/SHA256SUMS.txt) |

## Instalación

1. Run `todoflow-0.2.37-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.37-windows-amd64-setup.exe /S`.

## Notas de actualización

- From v0.2.36 or earlier: install over the existing version; data is untouched.
- Column order is still persisted the same way (`lists.reorder` / `sections.reorder`); model and protocol unchanged.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Avisos de seguridad

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Alcance de la verificación

- Dragging the rightmost column (瀵煎叆鏃ュ巻) to the left edge and holding for 1.2s: `scrollLeft` auto-scrolled from `173.6` to `0`, the placeholder became first place, and releasing persisted `[瀵煎叆鏃ュ巻, Inbox, 椤圭洰鐪嬫澘4978, 瀵煎叆娓呭崟]`.
- Reverse check: dragging it to the right edge auto-scrolled `scrollLeft` to the maximum `173.6`; 600ms after release `scrollLeft` was unchanged, confirming the auto-scroll had stopped.
- The order was restored to `[Inbox, 椤圭洰鐪嬫澘4978, 瀵煎叆娓呭崟, 瀵煎叆鏃ュ巻]` afterwards.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: the feel with a real mouse inside WebView2 (logic covered by synthetic events); code signing, Docker, macOS/Linux/ARM64 hardware.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.37)
