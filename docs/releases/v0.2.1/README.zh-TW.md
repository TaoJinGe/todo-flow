[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.ja.md)

# Todo Flow v0.2.1

修復 v0.2.0 的誤刪：只應移除展開式側欄，不該連帶刪掉最左側圖示列的圖示。本版本恢復圖示列入口，並讓啟動預設落在待辦看板。

## 新增功能

- 本版本沒有新增功能，只做回檔與啟動行為修正。

## 問題修復

- **恢復最左側圖示列**：v0.2.0 只保留「待辦」一個圖示，本版恢復為 logo + 待辦看板 + 今天 / 收件匣 / 行事曆 / 四象限 / 專注 / 習慣 / 統計，底部仍是 已完成 / 回收筒 / 設定（共 11 個按鈕）。
- **啟動預設落在待辦看板**：`general.defaultPage` 預設改為「看板」（指向 `/`），`general.restoreLastLocation` 預設關閉；兩項仍可在設定中調整。
- 同步恢復上述檢視的路由與系統匣「今天」選單項目；未知路徑仍導回 `/`。

## 優化改進

- 展開式側欄維持移除，首頁仍是「一欄一清單」的看板。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.1-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁可視需要勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.1-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.0 升級：直接覆蓋安裝，資料不受影響，圖示列會恢復。
- 從 v0.1.x 升級：介面為「單頁看板 + 圖示列」，展開側欄已不存在。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- CDP 實測：`route=#/`、圖示列 11 個按鈕、`.sidebar` 不存在、看板 4 欄；點第 2 個圖示進入 `/today`（46 張卡片）正常。
- 安裝包靜默安裝為 `0.2.1`，解除安裝後目錄與登錄清空；雲端 CI 五個 job 全綠。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.1)
