package chore

import (
	"net/http"

	chModel "donetick.com/core/internal/chore/model"
	nps "donetick.com/core/internal/notifier/service"
	uModel "donetick.com/core/internal/user/model"
	"donetick.com/core/logging"
	"github.com/gin-gonic/gin"
)

func (h *Handler) sendTelegramNudge(c *gin.Context, chore *chModel.Chore, from *uModel.UserDetails, req NudgeRequest) {
	members, err := h.circleRepo.GetCircleUsers(c, chore.CircleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to load reminder recipients"})
		return
	}
	notifications, err := nps.BuildTelegramNudge(chore, from, members, req.AllAssignees, req.Message)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "Chore not found" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	if h.notifier == nil || h.notifier.Telegram == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Telegram notifier not available"})
		return
	}
	sent, failed := 0, 0
	for _, notification := range notifications {
		if err := h.notifier.Telegram.SendNotification(c, notification); err != nil {
			failed++
			logging.FromContext(c).Errorw("Telegram nudge delivery failed", "choreID", chore.ID, "error", err)
		} else {
			sent++
		}
	}
	if sent == 0 {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Telegram delivery failed", "sent": 0, "failed": failed})
		return
	}
	response := gin.H{"message": "Telegram reminder sent", "channel": "telegram", "sent": sent, "failed": failed}
	if failed > 0 {
		response["warnings"] = []string{"Some Telegram reminders could not be delivered"}
	}
	c.JSON(http.StatusOK, response)
}
