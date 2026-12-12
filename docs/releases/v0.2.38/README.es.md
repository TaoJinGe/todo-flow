[绠€浣撲腑鏂嘳(https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.md) 路 **English** 路 [Espa帽ol](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.es.md) 路 [绻侀珨涓枃](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.zh-TW.md) 路 [鏃ユ湰瑾瀅(https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.ja.md)

# Todo Flow v0.2.38

"Settings 鈫?Appearance 鈫?Font size" now really resizes the whole interface, and the main board follows along.

## Correcciones

- **The font size setting barely affected the main page**: it only changed `body`'s `font-size`, while **258 font sizes in the UI were hardcoded in px** (12px / 11px / 13px 鈥?, so card titles, column names, dates and button labels never moved.
  - Every hardcoded size is now `font-size: calc(Xpx * var(--fs-scale, 1))`;
  - `--fs-scale` is derived from the setting: `size / 14`, so choosing 18px scales everything by 1.286;
  - the baseline stays 14px, so at 14 the result is identical to before 鈥?no surprise reflow.
- **Changes did not apply immediately**: `setMany()` now applies visual effects right after saving, without waiting for the backend's `settings:changed` broadcast or a restart.

## Descargas

| Platform | Type | Download |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.38-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-0.2.38-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.38-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-0.2.38-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/SHA256SUMS.txt) |

## Instalación

1. Run `todoflow-0.2.38-windows-amd64-setup.exe`.
2. Choose the language and confirm the folder (default `C:\Program Files (x86)\Todo Flow`).
3. The final page has "Run Todo Flow now" pre-checked.
4. Silent install: `todoflow-0.2.38-windows-amd64-setup.exe /S`.

## Notas de actualización

- From v0.2.37 or earlier: install over the existing version; data is untouched.
- The range is still 12鈥?0px with a default of 14px; the setting key and storage format are unchanged, so your existing value keeps working.
- **No update signing key is configured**; updates are reported as unsigned and only SHA-256 is verified.

## Avisos de seguridad

- All assets are built locally; `SHA256SUMS.txt` covers every asset.
- The installer is **not code-signed**; SmartScreen may warn about an unknown publisher.

## Alcance de la verificación

- Scaling: with `--fs-scale` set to `18/14`, card titles and column headers went from `14px` to `18px`, and small text (dates, buttons) grew in step; restoring `1` returned them to `14px`.
- **78 files, 258 declarations** changed from `font-size: Npx` to `calc(Npx * var(--fs-scale, 1))`; at scale 1 the computed values equal the originals (spot-checked `11px`, `12px`, `14px`).
- Visual check: side-by-side 14px and 18px captures show cards, column names, dates and the add-task button all scaled proportionally, with card heights adapting and no clipping.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 vitest tests and the production build pass; GitHub Actions all five jobs green.
- **Not verified**: line wrapping at the 20px maximum in very narrow windows; code signing, Docker, macOS/Linux/ARM64 hardware.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.38)
