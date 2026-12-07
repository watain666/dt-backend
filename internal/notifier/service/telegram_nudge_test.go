package service

import (
	"strings"
	"testing"

	cModel "donetick.com/core/internal/circle/model"
	nModel "donetick.com/core/internal/notifier/model"
	pModel "donetick.com/core/internal/project/model"
	uModel "donetick.com/core/internal/user/model"
)

func TestTelegramNudgeConfiguredGroupReplacesPersonal(t *testing.T) {
	self, group := 1, int64(-100123)
	chore := choreDueTomorrow()
	chore.CreatedBy = 1
	chore.AssignedTo = &self
	chore.NotificationMetadataV2.CircleGroup = true
	chore.NotificationMetadataV2.CircleGroupID = &group
	from := &uModel.UserDetails{User: uModel.User{ID: 1, DisplayName: "User"}}
	members := []*cModel.UserCircleDetail{member(1, true, nModel.NotificationPlatformTelegram, "123")}
	originalDue := *chore.NextDueDate
	got, err := BuildTelegramNudge(chore, from, members, false, "please [check] this_task")
	if err != nil || len(got) != 1 {
		t.Fatalf("want only group delivery, got %d, %v", len(got), err)
	}
	if got[0].TargetID != "-100123" {
		t.Fatal("wrong destinations")
	}
	if !strings.Contains(got[0].Text, `\[check]`) || !strings.Contains(got[0].Text, `this\_task`) {
		t.Fatal("Markdown was not escaped")
	}
	if !chore.NextDueDate.Equal(originalDue) {
		t.Fatal("nudge changed due date")
	}
	chore.IsPrivate = true
	got, err = BuildTelegramNudge(chore, from, members, false, "")
	if err != nil || len(got) != 1 || got[0].TargetID != "123" {
		t.Fatal("private task leaked to group")
	}
}

func TestTelegramNudgeAnyoneFiltersInactiveAndInvisibleMembers(t *testing.T) {
	chore := choreDueTomorrow()
	chore.CreatedBy = 1
	from := &uModel.UserDetails{User: uModel.User{ID: 1}}
	members := []*cModel.UserCircleDetail{member(1, true, nModel.NotificationPlatformTelegram, "one"), member(2, true, nModel.NotificationPlatformTelegram, "two"), member(3, false, nModel.NotificationPlatformTelegram, "three"), member(4, true, nModel.NotificationPlatformPushover, "four")}
	got, err := BuildTelegramNudge(chore, from, members, false, "")
	if err != nil || len(got) != 2 {
		t.Fatalf("want two eligible Telegram recipients: %v %v", len(got), err)
	}
	chore.IsPrivate = true
	got, err = BuildTelegramNudge(chore, from, members, true, "")
	if err != nil || len(got) != 1 || got[0].UserID != 1 {
		t.Fatal("private Anyone task leaked to another member")
	}
	projectID := 7
	chore.ProjectID = &projectID
	chore.Project = &pModel.Project{ID: projectID, IsPrivate: true, CreatedBy: 2}
	if _, err = BuildTelegramNudge(chore, from, members, true, ""); err == nil {
		t.Fatal("private project access was not enforced")
	}
}

func TestTelegramNudgeDeduplicatesGroupAndReportsMissingTargets(t *testing.T) {
	self, group := 1, int64(-100123)
	chore := choreDueTomorrow()
	chore.CreatedBy = 1
	chore.AssignedTo = &self
	chore.NotificationMetadataV2.CircleGroup = true
	chore.NotificationMetadataV2.CircleGroupID = &group
	from := &uModel.UserDetails{User: uModel.User{ID: 1}}
	members := []*cModel.UserCircleDetail{member(1, true, nModel.NotificationPlatformTelegram, "-100123")}
	got, err := BuildTelegramNudge(chore, from, members, false, "")
	if err != nil || len(got) != 1 {
		t.Fatal("same group was sent twice")
	}
	chore.NotificationMetadataV2 = nil
	members[0].NotificationType = nModel.NotificationPlatformNone
	if _, err = BuildTelegramNudge(chore, from, members, false, ""); err == nil {
		t.Fatal("missing recipients returned success")
	}
}

func TestTelegramNudgeGroupDoesNotRequirePersonalSettings(t *testing.T) {
	group := int64(-100123)
	chore := choreDueTomorrow()
	chore.CreatedBy = 1
	chore.NotificationMetadataV2.CircleGroup = true
	chore.NotificationMetadataV2.CircleGroupID = &group
	from := &uModel.UserDetails{User: uModel.User{ID: 1}}
	members := []*cModel.UserCircleDetail{member(1, true, nModel.NotificationPlatformNone, "")}
	for _, all := range []bool{false, true} {
		got, err := BuildTelegramNudge(chore, from, members, all, "")
		if err != nil || len(got) != 1 || got[0].TargetID != "-100123" {
			t.Fatalf("group only: %+v, %v", got, err)
		}
	}
}
