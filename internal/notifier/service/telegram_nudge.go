package service

import (
	"errors"
	"fmt"
	"strings"

	chModel "donetick.com/core/internal/chore/model"
	cModel "donetick.com/core/internal/circle/model"
	nModel "donetick.com/core/internal/notifier/model"
	uModel "donetick.com/core/internal/user/model"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Telegram nudges are explicit one-off messages, including to the sender's own
// configured target. They do not create, delete, or reschedule reminders.
func BuildTelegramNudge(chore *chModel.Chore, from *uModel.UserDetails, members []*cModel.UserCircleDetail, allAssignees bool, message string) ([]*nModel.NotificationDetails, error) {
	if !canReceiveChore(chore, from.ID, members) {
		return nil, errors.New("Chore not found")
	}
	targets := make(map[int]bool)
	if allAssignees {
		for _, assignee := range chore.Assignees {
			targets[assignee.UserID] = true
		}
	} else if chore.AssignedTo != nil && *chore.AssignedTo != 0 {
		targets[*chore.AssignedTo] = true
	}
	anyone := (chore.AssignedTo == nil || *chore.AssignedTo == 0) && len(chore.Assignees) == 0
	text := fmt.Sprintf("👋 %s 提醒你處理任務：%s", from.DisplayName, chore.Name)
	if strings.TrimSpace(message) != "" {
		text += "\n\n" + strings.TrimSpace(message)
	}
	text = tgbotapi.EscapeText(tgbotapi.ModeMarkdown, text)
	notifications := make([]*nModel.NotificationDetails, 0)
	seen := make(map[string]bool)
	appendTarget := func(userID int, target string) {
		if target == "" || seen[target] {
			return
		}
		seen[target] = true
		notifications = append(notifications, &nModel.NotificationDetails{Notification: nModel.Notification{ChoreID: chore.ID, CircleID: chore.CircleID, UserID: userID, TargetID: target, TypeID: nModel.NotificationPlatformTelegram, Text: text}})
	}
	for _, member := range notifiableMembers(members) {
		if member.NotificationType != nModel.NotificationPlatformTelegram || (!anyone && !targets[member.UserID]) || !canReceiveChore(chore, member.UserID, members) {
			continue
		}
		appendTarget(member.UserID, member.TargetID)
	}
	// A private task or project must never fan out to a shared chat.
	if !chore.IsPrivate && (chore.Project == nil || !chore.Project.IsPrivate) && chore.NotificationMetadataV2 != nil && chore.NotificationMetadataV2.CircleGroup && chore.NotificationMetadataV2.CircleGroupID != nil && *chore.NotificationMetadataV2.CircleGroupID < 0 {
		appendTarget(from.ID, fmt.Sprint(*chore.NotificationMetadataV2.CircleGroupID))
	}
	if len(notifications) == 0 {
		return nil, errors.New("Task has no configured Telegram recipients")
	}
	return notifications, nil
}
