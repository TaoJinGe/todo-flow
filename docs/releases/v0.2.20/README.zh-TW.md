[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.es.md) · **繁體中文** · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.ja.md)

# Todo Flow v0.2.20

子任務回到看板上：父卡片下方縮排顯示最多 3 條未完成的子任務，淺灰、無法勾選，點進編輯框才能操作。

## 新增功能

- **看板上的子任務預覽**：父任務卡片下方縮排顯示它的子任務，最多 3 條，只顯示**未完成**的。這些列是淺灰色、勾選框不可點，純展示；要打勾或看全部，點卡片進編輯框。
- **編輯框裡的「新增任務」條**：詳情正文下方是與看板同款的淺灰條，點一下變輸入框，按 Enter 新增一條，輸入框保持開啟可**連續新增**。

## 問題修復

- **子任務在看板上完全不顯示**：看板查詢此前不帶子任務（`includeSubtasks: false`），只能進父任務詳情看到。現在會取回子任務並依父任務歸組顯示。
- **已完成的子任務不再外露**：在編輯框勾掉的子任務不會出現在看板預覽裡，父卡片的 `已完成/總數` 計數仍然正確。

## 優化改進

- 子任務計數（如 `0/2`）顯示在父卡片的資訊列，一眼能看出還剩幾條。

## 下載位址

| 平台 | 類型 | 下載 |
| --- | --- | --- |
| Windows x64 | **推薦**：安裝版（NSIS） | [todoflow-0.2.20-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64-setup.exe) |
| Windows x64 | 綠色免安裝版（zip） | [todoflow-0.2.20-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64.zip) |
| 伺服端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-windows-amd64.exe) |
| 伺服端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-linux-amd64) |
| 校驗 | SHA-256 清單 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/SHA256SUMS.txt) |

## 安裝說明

1. 執行 `todoflow-0.2.20-windows-amd64-setup.exe`。
2. 選擇語言、確認安裝目錄（預設 `C:\Program Files (x86)\Todo Flow`）。
3. 完成頁預設已勾選「立即執行 Todo Flow」。
4. 靜默安裝：`todoflow-0.2.20-windows-amd64-setup.exe /S`。

## 更新說明

- 從 v0.2.19 或更早版本：直接覆蓋安裝，資料不受影響。
- 只有看板查詢多了 `includeSubtasks`，資料結構與同步協定未變。
- 本版本**未設定更新簽章金鑰**，用戶端會如實顯示為未簽章。

## 安全提示

- 所有附件均為本機原生建置，`SHA256SUMS.txt` 涵蓋全部附件。
- 安裝程式**未做程式碼簽章**，SmartScreen 可能提示未知發行者。

## 驗證範圍

- 連續新增實測：在「新增任務」條輸入並按 Enter 兩次，兩條子任務都進列表（`["看板预览测试2","看板预览测试1"]`），輸入框保持開啟。
- 看板實測：關閉編輯框後，父卡片下方出現兩條縮排淺灰列，勾選框不可互動，父卡片資訊列顯示 `0/2`。
- 清理實測：刪掉這兩條測試子任務後，`.preview` 從卡片消失，測試資料已清空。
- `vue-tsc`、61 個 vitest 用例、前端生產建置、`go vet`、`go test ./app/...` 全部通過；雲端 CI 五個 job 全綠。
- 實機靜默安裝為 `0.2.20`，解除安裝後目錄與登錄清空。
- **未驗證**：程式碼簽章、Docker 容器實跑、macOS/Linux/ARM64 實機。

[返回 Release 頁面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.20)
