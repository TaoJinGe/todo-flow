[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.ja.md)

# Todo Flow v0.2.3

看板體驗補完：最後一欄右側新增「新增分組」按鈕，空白分組顯示與頁面不同的淺色底。

## 新增功能

- **看板末尾「新增分組」**：在最後一欄右側，點擊後輸入名稱按 Enter 即可新增一欄。按清單分組時新增的是一欄清單，按分組維度分組時新增的是一個分組。
- 新欄會立即出現在看板末尾，可直接新增任務。

## 問題修復

- 本版本沒有 bug 修復。

## 優化改進

- **空白分組有底色**：沒有任務的分組顯示淺灰圓角面板（`#f7f7f7`），與白色頁面背景區分。
- 欄間距改為 10px，較容易分辨相鄰分組。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.3-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.3-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.2 或更早版本：直接覆蓋安裝，資料不受影響。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- CDP 實測：看板末尾出現「新增分組」按鈕；輸入名稱按 Enter 後欄數由 4 變 5；新空白欄背景 `rgb(247, 247, 247)`、頁面背景 `rgb(255, 255, 255)`。
- 實機靜默安裝為 `0.2.3`，解除安裝後目錄與登錄清空；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.3)
