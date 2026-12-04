package model

// TelegramGroupTarget selects the task's shared Telegram destination. Private
// tasks and projects always retain individual delivery, even with stale metadata.
func (c *Chore) TelegramGroupTarget() *int64 {
	if c.IsPrivate || (c.ProjectID != nil && c.Project == nil) || (c.Project != nil && c.Project.IsPrivate) {
		return nil
	}
	metadata := c.NotificationMetadataV2
	if metadata == nil || !metadata.CircleGroup || metadata.CircleGroupID == nil || *metadata.CircleGroupID >= 0 {
		return nil
	}
	return metadata.CircleGroupID
}
