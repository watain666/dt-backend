package telegram

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"

	nModel "donetick.com/core/internal/notifier/model"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

//go:embed locales/*.json
var localeFiles embed.FS

var messages = loadMessages()

func loadMessages() map[string]map[string]string {
	catalogs := make(map[string]map[string]string)
	for _, language := range []string{"en", "zh-TW"} {
		content, err := localeFiles.ReadFile("locales/" + language + ".json")
		if err != nil {
			panic(err)
		}
		var catalog map[string]string
		if err := json.Unmarshal(content, &catalog); err != nil {
			panic(err)
		}
		catalogs[language] = catalog
	}
	return catalogs
}

func normalizeLanguage(language string) string {
	code := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(language), "_", "-"))
	if code == "zh" || code == "zh-tw" || code == "zh-hant" || strings.HasPrefix(code, "zh-hant-") {
		return "zh-TW"
	}
	return "en"
}

func message(language, key string, values ...interface{}) string {
	template := messages[normalizeLanguage(language)][key]
	if template == "" {
		template = messages["en"][key]
	}
	return fmt.Sprintf(template, values...)
}

func escapeName(value string) string {
	return tgbotapi.EscapeText(tgbotapi.ModeMarkdown, value)
}

// Format at delivery time so already-queued reminders follow the bot language too.
// RawEvent remains unchanged for webhooks, and unknown/custom messages are preserved.
func notificationText(notification *nModel.NotificationDetails, language string) string {
	name, ok := notification.RawEvent["name"].(string)
	if !ok || name == "" {
		return notification.Text
	}
	eventType := fmt.Sprint(notification.RawEvent["type"])
	switch eventType {
	case "due", "pre_due", "overdue":
	default:
		return notification.Text
	}
	assignee, _ := notification.RawEvent["assignee"].(string)
	if assignee == "" {
		return message(language, eventType+"_anyone", escapeName(name))
	}
	return message(language, eventType+"_assigned", escapeName(name), escapeName(assignee))
}
