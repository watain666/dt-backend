# Telegram 通知語言

自架 bot 的訊息語言由後端設定，與瀏覽器或官方手機 App 的介面語言各自獨立。
個人對話與群組通知共用同一個 bot 語言。

```yaml
telegram:
  language: "zh-TW"
```

也可設定環境變數 `DONETICK_TELEGRAM_LANGUAGE=zh-TW`（優先於設定檔）。
支援 `en`、`zh-TW`，`zh-Hant`、`zh-Hant-TW` 與底線寫法也會使用台灣繁中。
未設定或不支援的語言會使用英文。此 fork 的 `config/selfhosted.yaml` 預設採台灣繁中。
變更設定後需重新啟動後端。

已翻譯到期前、到期、逾期與完成通知；任務名稱與使用者名稱保留原文。
文字會在傳送時根據結構化事件資料產生，因此既有佇列中的提醒也會套用新語言，無須重新建立任務。
Webhook 事件內容、收件人、群組 Chat ID 與排程時間不受語言設定影響。
無結構化提醒資料的自訂訊息會保留原文；已送到 Telegram 的歷史訊息不會回寫。

驗證：`go test ./config ./internal/notifier/...`。
Telegram 測試使用模擬 HTTP transport，不會對真實使用者或群組送出訊息。

## 個人與群組收件位置

共用任務啟用 `notificationMetadata.circleGroup` 並指定有效的負數
`circleGroupID` 後，Telegram 即時提醒、排程提醒與完成通知只送指定群組，
不會再另外傳送個人提醒。群組提醒不要求成員設定個人 Telegram Chat ID。

未指定群組的任務使用原本的個人通知設定；私人任務與私人專案中的任務
不會送到共用群組，即使舊資料仍保留群組欄位。專案名稱本身不決定通知目的地。
