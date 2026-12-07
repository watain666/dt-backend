package model_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"donetick.com/core/internal/chore/model"
	"github.com/gin-gonic/gin"
)

func TestTelegramGroupNotificationBinding(t *testing.T) {
	for _, tc := range []struct {
		name  string
		body  string
		valid bool
	}{
		{"group", `{"notificationMetadata":{"circleGroup":true,"circleGroupID":-123456789}}`, true},
		{"supergroup", `{"notificationMetadata":{"circleGroup":true,"circleGroupID":-1001234567890}}`, true},
		{"missing group ID", `{"notificationMetadata":{"circleGroup":true}}`, false},
		{"zero group ID", `{"notificationMetadata":{"circleGroup":true,"circleGroupID":0}}`, false},
		{"personal chat is not a group", `{"notificationMetadata":{"circleGroup":true,"circleGroupID":123456789}}`, false},
		{"personal reminders only", `{"notificationMetadata":{"circleGroup":false}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
			ctx.Request.Header.Set("Content-Type", "application/json")
			var req struct {
				NotificationMetadata *model.NotificationMetadata `json:"notificationMetadata"`
			}
			err := ctx.ShouldBindJSON(&req)
			if (err == nil) != tc.valid {
				t.Fatalf("valid = %v, want %v; error: %v", err == nil, tc.valid, err)
			}
		})
	}
}
