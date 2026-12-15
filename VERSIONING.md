# 後端自訂版號

`VERSION` 是自訂後端版號的唯一來源，格式與前端一致：

```text
1.1.0+upstream.0.1.91
```

前半段為此 fork 獨立的 Semantic Versioning；相容功能遞增 minor，修正與維護
遞增 patch，不相容變更遞增 major。後端從 `1.0.0` 開始，與前端自訂版獨立遞增。

`upstream` 後面記錄實際整合的官方基底，不隨官方最新版本或 Git 最近的 tag 自動改動。
整合並驗證指定的官方 tag 或已標示版號的公開 commit 後，才更新 upstream 部分，
並同步遞增自訂版號；不必等待官方補上 tag。
基底為 beta 時保留完整名稱；不能將 beta 或未完整同步的來源標成較新的正式版。

`UPSTREAM_COMMIT` 記錄已整合的官方來源完整 SHA；每次更新 upstream 基底時一併更新，
並在發行紀錄註明官方版號與來源。官方已公開對應版號的原始碼時，不必等待 tag。

## 目前基底

- `v0.1.91`：`d899231`，保留 Telegram 繁中、群組優先、提醒功能與每分鐘通知檢查。
- 自訂版 `1.1.0` 同步新版輪值、通知偏好、API 權限、MCP、行事曆與專案功能。

## 初始基底與來源

- 官方基底：`v0.1.80-beta.5`，commit `560c4b8`。
- 此 fork 原本從官方 `main` 的 `5b3ca197e49bb63366bfa59020b3014b114b33f3` 延伸。
  該來源另含基底之後的還原封存任務及管理員點數調整等提交，並非官方 `v0.1.80`
  或 `v0.1.91` 的完整 release。既有 Telegram 客製修正繼續保留。
- 2026-12-07 導入獨立版號，停止將 `git describe` 的 commit 距離及 `-dirty`
  當作使用者看到的後端版本。

## 建置與部署

更新 `VERSION`、提交本次發行變更後，執行：

```sh
./scripts/build-selfhosted.sh
docker compose up -d --no-build --wait donetiaui
```

建置會驗證 `UPSTREAM_COMMIT` 存在且屬於來源歷史，不依賴官方是否建立 tag。`/api/v1/resource.api_version` 與
`/health.version` 回傳 `VERSION` 原文；完整來源 commit 另由 `api_commit`、
`/health.commit` 與映像 revision label 記錄。未提交修改另記錄於映像的
`co.tiaui.donetiaui.source.dirty` label，不附加在發行版號上。
