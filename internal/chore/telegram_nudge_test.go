package chore

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"donetick.com/core/config"
	chModel "donetick.com/core/internal/chore/model"
	cModel "donetick.com/core/internal/circle/model"
	cRepo "donetick.com/core/internal/circle/repo"
	"donetick.com/core/internal/notifier"
	nModel "donetick.com/core/internal/notifier/model"
	"donetick.com/core/internal/notifier/service/telegram"
	uModel "donetick.com/core/internal/user/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type telegramRoundTripper func(*http.Request) (*http.Response, error)

func (f telegramRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTelegramNudgeEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name                 string
		private              bool
		fail                 bool
		actor                int
		wantStatus, wantSent int
		delivery             string
	}{
		{"configured group replaces personal", false, false, 1, 200, 1, "telegram"},
		{"private task stays personal", true, false, 1, 200, 1, "telegram"},
		{"unrelated user cannot send private task", true, false, 2, 404, 0, "telegram"},
		{"provider failure is not success", false, true, 1, 502, 0, "telegram"},
		{"legacy push still rejects self", false, false, 1, 400, 0, "push"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := []string{}
			original := http.DefaultTransport
			http.DefaultTransport = telegramRoundTripper(func(req *http.Request) (*http.Response, error) {
				require.Equal(t, "api.telegram.org", req.URL.Host)
				response := `{"ok":true,"result":{"id":99,"is_bot":true,"first_name":"Test","username":"testbot"}}`
				if strings.HasSuffix(req.URL.Path, "/sendMessage") {
					require.NoError(t, req.ParseForm())
					calls = append(calls, req.Form.Get("chat_id"))
					if tc.fail {
						response = `{"ok":false,"error_code":403,"description":"Forbidden"}`
					} else {
						response = `{"ok":true,"result":{"message_id":1,"date":0,"chat":{"id":123,"type":"private"}}}`
					}
				} else {
					require.True(t, strings.HasSuffix(req.URL.Path, "/getMe"))
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(response)), Request: req}, nil
			})
			t.Cleanup(func() { http.DefaultTransport = original })
			cfg := &config.Config{}
			cfg.Telegram.Token = "123:test"
			bot := telegram.NewTelegramNotifier(cfg)
			require.NotNil(t, bot)
			h, db := newInheritPrivacyTestHandler(t)
			h.circleRepo = cRepo.NewCircleRepository(db)
			h.notifier = &notifier.Notifier{Telegram: bot}
			require.NoError(t, db.Create(&[]uModel.User{{ID: 1, Username: "one", DisplayName: "One", CircleID: 1}, {ID: 2, Username: "two", DisplayName: "Two", CircleID: 1}}).Error)
			require.NoError(t, db.Create(&[]cModel.UserCircle{{UserID: 1, CircleID: 1, IsActive: true, Role: "admin"}, {UserID: 2, CircleID: 1, IsActive: true, Role: "member"}}).Error)
			require.NoError(t, db.Create(&uModel.UserNotificationTarget{UserID: 1, Type: nModel.NotificationPlatformTelegram, TargetID: "123"}).Error)
			self, group := 1, int64(-100321)
			due := time.Now().UTC().Add(time.Hour)
			chore := &chModel.Chore{ID: 1, Name: "Reminder", CircleID: 1, CreatedBy: 1, AssignedTo: &self, IsPrivate: tc.private, IsActive: true, FrequencyType: chModel.FrequencyTypeOnce, NextDueDate: &due, Notification: true, NotificationMetadataV2: &chModel.NotificationMetadata{CircleGroup: true, CircleGroupID: &group}, Assignees: []chModel.ChoreAssignees{{UserID: 1}}}
			require.NoError(t, db.Create(chore).Error)
			scheduled := &nModel.Notification{ChoreID: 1, CircleID: 1, UserID: 1, TargetID: "123", TypeID: nModel.NotificationPlatformTelegram, ScheduledFor: due}
			require.NoError(t, db.Create(scheduled).Error)
			router := gin.New()
			router.POST("/chores/:id/nudge", func(c *gin.Context) {
				c.Set("id", &uModel.UserDetails{User: uModel.User{ID: tc.actor, CircleID: 1, DisplayName: "One"}})
				h.SendNudgeNotification(c)
			})
			request := httptest.NewRequest(http.MethodPost, "/chores/1/nudge", strings.NewReader(fmt.Sprintf(`{"delivery":%q,"all_assignees":false,"message":"check [this]"}`, tc.delivery)))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			require.Equal(t, tc.wantStatus, recorder.Code, recorder.Body.String())
			if tc.wantStatus == 200 {
				var body struct {
					Sent    int    `json:"sent"`
					Channel string `json:"channel"`
				}
				require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
				require.Equal(t, tc.wantSent, body.Sent)
				require.Equal(t, "telegram", body.Channel)
			}
			if tc.wantStatus == 404 || tc.wantStatus == 400 {
				require.Empty(t, calls)
			}
			if tc.wantStatus == 200 {
				if tc.private {
					require.Equal(t, []string{"123"}, calls)
				} else {
					require.Equal(t, []string{"-100321"}, calls)
				}
			}
			var existing nModel.Notification
			require.NoError(t, db.First(&existing, scheduled.ID).Error)
			require.False(t, existing.IsSent)
			require.True(t, existing.ScheduledFor.Equal(due))
		})
	}
}
