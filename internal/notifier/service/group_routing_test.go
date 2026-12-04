package service

import (
	"context"
	"fmt"
	"testing"

	"donetick.com/core/internal/database"
	cModel "donetick.com/core/internal/circle/model"
	cRepo "donetick.com/core/internal/circle/repo"
	nModel "donetick.com/core/internal/notifier/model"
	nRepo "donetick.com/core/internal/notifier/repo"
	pModel "donetick.com/core/internal/project/model"
	uModel "donetick.com/core/internal/user/model"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestPlannerGroupReplacesPersonal(t *testing.T) {
	for _, tc := range []struct {
		name                                                       string
		private, privateProject, anyone, noPersonal, otherPlatform bool
		want                                                       string
	}{
		{name: "group only", want: "-100123"},
		{name: "anyone group only", anyone: true, want: "-100123"},
		{name: "no personal settings required", noPersonal: true, want: "-100123"},
		{name: "group always uses Telegram", otherPlatform: true, want: "-100123"},
		{name: "private task stays personal", private: true, want: "123"},
		{name: "private project stays personal", privateProject: true, want: "123"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
			require.NoError(t, err)
			require.NoError(t, database.Migration(db))
			require.NoError(t, db.Create(&uModel.User{ID: 1, Username: "one", DisplayName: "One", CircleID: 5}).Error)
			require.NoError(t, db.Create(&cModel.UserCircle{UserID: 1, CircleID: 5, IsActive: true, Role: "admin"}).Error)
			platform := nModel.NotificationPlatformTelegram
			if tc.otherPlatform {
				platform = nModel.NotificationPlatformPushover
			}
			if !tc.noPersonal {
				require.NoError(t, db.Create(&uModel.UserNotificationTarget{UserID: 1, Type: platform, TargetID: "123"}).Error)
			}
			chore := choreDueTomorrow()
			chore.CreatedBy = 1
			chore.IsPrivate = tc.private
			self, group := 1, int64(-100123)
			if !tc.anyone {
				chore.AssignedTo = &self
			}
			chore.NotificationMetadataV2.CircleGroup = true
			chore.NotificationMetadataV2.CircleGroupID = &group
			if tc.privateProject {
				id := 9
				chore.ProjectID = &id
				chore.Project = &pModel.Project{ID: id, CreatedBy: 1, IsPrivate: true}
			}
			planner := NewNotificationPlanner(nRepo.NewNotificationRepository(db), cRepo.NewCircleRepository(db))
			require.True(t, planner.GenerateNotifications(context.Background(), chore))
			var got []nModel.Notification
			require.NoError(t, db.Find(&got).Error)
			require.Len(t, got, 1, fmt.Sprintf("unexpected delivery rows: %+v", got))
			require.Equal(t, tc.want, got[0].TargetID)
			require.Equal(t, nModel.NotificationPlatformTelegram, got[0].TypeID)
			require.True(t, got[0].ScheduledFor.Equal(*chore.NextDueDate))
		})
	}
}
