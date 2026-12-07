package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"donetick.com/core/config"
	chModel "donetick.com/core/internal/chore/model"
	nModel "donetick.com/core/internal/notifier/model"
	uModel "donetick.com/core/internal/user/model"
)

type fakeTelegramTransport func(*http.Request) (*http.Response, error)

func (f fakeTelegramTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type sentMessage struct{ text, target, parseMode string }

// Replace the transport, so neither getMe nor sendMessage can contact Telegram.
func captureBot(t *testing.T, language string) (*TelegramNotifier, *[]sentMessage) {
	t.Helper()
	encoded, err := json.Marshal(map[string]interface{}{"telegram": map[string]string{"token": "unit-test-token", "language": language}})
	if err != nil {
		t.Fatal(err)
	}
	var cfg config.Config
	if err := json.Unmarshal(encoded, &cfg); err != nil {
		t.Fatal(err)
	}
	delivered := []sentMessage{}
	previous := http.DefaultTransport
	http.DefaultTransport = fakeTelegramTransport(func(r *http.Request) (*http.Response, error) {
		response := `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"Test","username":"UnitTestBot"}}`
		if strings.HasSuffix(r.URL.Path, "/sendMessage") {
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			delivered = append(delivered, sentMessage{r.Form.Get("text"), r.Form.Get("chat_id"), r.Form.Get("parse_mode")})
			response = `{"ok":true,"result":{"message_id":1}}`
		} else if !strings.HasSuffix(r.URL.Path, "/getMe") {
			t.Fatalf("unexpected Telegram request: %s", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(response)), Request: r}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = previous })
	bot := NewTelegramNotifier(&cfg)
	if bot == nil {
		t.Fatal("fake Telegram client was not initialized")
	}
	return bot, &delivered
}

func queuedReminder(eventType, assignee string) *nModel.NotificationDetails {
	return &nModel.NotificationDetails{Notification: nModel.Notification{
		TargetID: "-100123", Text: "📅 Reminder: *倒垃圾* is due today and assigned to 小明.",
		RawEvent: nModel.JSONB{"type": eventType, "name": "倒垃圾", "assignee": assignee, "id": 7},
	}}
}

func TestTelegramReminderUsesConfiguredTaiwanLanguage(t *testing.T) {
	bot, delivered := captureBot(t, "zh-TW")
	notification := queuedReminder("due", "小明")
	originalText := notification.Text
	originalEvent := nModel.JSONB{"type": "due", "name": "倒垃圾", "assignee": "小明", "id": 7}
	if err := bot.SendNotification(context.Background(), notification); err != nil {
		t.Fatal(err)
	}
	want := sentMessage{"📅 提醒：*倒垃圾* 已到期，執行人：小明。", "-100123", "Markdown"}
	if len(*delivered) != 1 || (*delivered)[0] != want {
		t.Fatalf("Telegram messages = %+v, want %+v", *delivered, want)
	}
	if notification.Text != originalText || !reflect.DeepEqual(notification.RawEvent, originalEvent) {
		t.Fatal("stored notification or webhook event was changed")
	}
}

func TestTelegramReminderTimingAndAssignee(t *testing.T) {
	cases := []struct{ language, event, assignee, want string }{
		{"zh-TW", "pre_due", "小明", "⏰ 提醒：*倒垃圾* 即將到期，執行人：小明。"},
		{"zh-TW", "overdue", "小明", "⚠️ 提醒：*倒垃圾* 已逾期，執行人：小明。"},
		{"zh-TW", "due", "", "📅 提醒：*倒垃圾* 已到期，任何成員皆可完成。"},
		{"zh-TW", "pre_due", "", "⏰ 提醒：*倒垃圾* 即將到期，任何成員皆可完成。"},
		{"zh-TW", "overdue", "", "⚠️ 提醒：*倒垃圾* 已逾期，任何成員皆可完成。"},
		{"en", "due", "Alice", "📅 Reminder: *倒垃圾* is due today and assigned to Alice."},
		{"en", "pre_due", "", "⏰ Reminder: *倒垃圾* is due soon and can be completed by anyone."},
		{"en", "overdue", "Alice", "⚠️ Reminder: *倒垃圾* is overdue and assigned to Alice."},
	}
	for _, test := range cases {
		t.Run(test.language+"/"+test.event+"/"+test.assignee, func(t *testing.T) {
			bot, delivered := captureBot(t, test.language)
			if err := bot.SendNotification(context.Background(), queuedReminder(test.event, test.assignee)); err != nil {
				t.Fatal(err)
			}
			if got := (*delivered)[0].text; got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestTelegramLanguageAliasesAndFallback(t *testing.T) {
	for _, test := range []struct{ language, part string }{
		{"zh-Hant", "提醒"}, {"zh_Hant_TW", "提醒"}, {"", "Reminder"}, {"fr", "Reminder"},
	} {
		t.Run(test.language, func(t *testing.T) {
			bot, delivered := captureBot(t, test.language)
			if err := bot.SendNotification(context.Background(), queuedReminder("due", "小明")); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains((*delivered)[0].text, test.part) {
				t.Fatalf("unexpected language: %q", (*delivered)[0].text)
			}
		})
	}
}

func TestTelegramPreservesUnknownAndCustomMessages(t *testing.T) {
	for _, event := range []nModel.JSONB{nil, {"type": "custom", "name": "倒垃圾"}, {"type": "due"}} {
		bot, delivered := captureBot(t, "zh-TW")
		notification := queuedReminder("due", "")
		notification.Text = "使用者自訂內容 _unchanged_"
		notification.RawEvent = event
		if err := bot.SendNotification(context.Background(), notification); err != nil {
			t.Fatal(err)
		}
		if (*delivered)[0].text != notification.Text {
			t.Fatalf("custom message was changed: %q", (*delivered)[0].text)
		}
	}
}

func TestTelegramEscapesNamesAndSupportsPersistedEvents(t *testing.T) {
	bot, delivered := captureBot(t, "zh-TW")
	notification := queuedReminder("due", "小_明")
	if err := notification.RawEvent.Scan(`{"type":"due","name":"任務_[測試]*","assignee":"小_明"}`); err != nil {
		t.Fatal(err)
	}
	if err := bot.SendNotification(context.Background(), notification); err != nil {
		t.Fatal(err)
	}
	want := "📅 提醒：*任務\\_\\[測試]\\** 已到期，執行人：小\\_明。"
	if (*delivered)[0].text != want {
		t.Fatalf("got %q, want %q", (*delivered)[0].text, want)
	}
}

func TestTelegramCompletionUsesBotLanguageAndGroupOnly(t *testing.T) {
	for _, test := range []struct{ language, want string }{
		{"zh-TW", "🎉 *倒垃圾* 已完成！謝謝你，小明！🌟"},
		{"en", "🎉 *倒垃圾* is completed! Great job, 小明! 🌟"},
	} {
		t.Run(test.language, func(t *testing.T) {
			bot, delivered := captureBot(t, test.language)
			group := int64(-100123)
			chore := &chModel.Chore{Name: "倒垃圾", NotificationMetadataV2: &chModel.NotificationMetadata{CircleGroup: true, CircleGroupID: &group}}
			user := &uModel.User{DisplayName: "小明", ChatID: 1234}
			bot.SendChoreCompletion(context.Background(), chore, user)
			if len(*delivered) != 1 {
				t.Fatalf("got %d targets", len(*delivered))
			}
			for i, target := range []string{"-100123"} {
				if (*delivered)[i] != (sentMessage{test.want, target, "Markdown"}) {
					t.Fatalf("unexpected message: %+v", (*delivered)[i])
				}
			}
		})
	}
}

func TestTelegramCompletionPrivateTaskStaysPersonal(t *testing.T) {
	bot, delivered := captureBot(t, "zh-TW")
	group := int64(-100123)
	chore := &chModel.Chore{Name: "私人任務", IsPrivate: true, NotificationMetadataV2: &chModel.NotificationMetadata{CircleGroup: true, CircleGroupID: &group}}
	bot.SendChoreCompletion(context.Background(), chore, &uModel.User{DisplayName: "小明", ChatID: 1234})
	if len(*delivered) != 1 || (*delivered)[0].target != "1234" {
		t.Fatalf("private completion must stay personal: %+v", *delivered)
	}
}

func TestTelegramCatalogsHaveMatchingKeysAndParameters(t *testing.T) {
	en, tw := messages["en"], messages["zh-TW"]
	if len(en) != len(tw) {
		t.Fatal("catalog key counts differ")
	}
	for key, value := range en {
		translated := tw[key]
		if translated == "" || strings.Count(value, "%s") != strings.Count(translated, "%s") {
			t.Fatalf("missing or incompatible translation for %s", key)
		}
	}
}
