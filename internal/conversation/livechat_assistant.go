package conversation

import (
	cmodels "github.com/abhinavxd/libredesk/internal/conversation/models"
	imodels "github.com/abhinavxd/libredesk/internal/inbox/models"
)

const livechatChannel = "livechat"

// maybeAssignLivechatAssistant assigns the configured AI assistant when a new live chat conversation has no assignee.
func (m *Manager) maybeAssignLivechatAssistant(conversation cmodels.Conversation) {
	if conversation.AssignedUserID.Valid {
		return
	}
	assigneeID, err := m.resolveLivechatAssistantUserID()
	if err != nil || assigneeID <= 0 {
		return
	}
	inbox, err := m.inboxStore.GetDBRecord(conversation.InboxID)
	if err != nil {
		m.lo.Error("livechat assistant assign: inbox lookup failed", "inbox_id", conversation.InboxID, "error", err)
		return
	}
	if !livechatInboxEligible(inbox) {
		return
	}
	systemUser, err := m.userStore.GetSystemUser()
	if err != nil {
		m.lo.Error("livechat assistant assign: system user lookup failed", "error", err)
		return
	}
	if err := m.UpdateConversationUserAssignee(conversation.UUID, assigneeID, systemUser); err != nil {
		m.lo.Error("livechat assistant assign failed", "conversation_uuid", conversation.UUID, "assignee_id", assigneeID, "error", err)
	}
}

func livechatInboxEligible(inbox imodels.Inbox) bool {
	return inbox.Channel == livechatChannel && inbox.Enabled && inbox.DeletedAt == nil
}

// resolveLivechatAssistantUserID returns the configured assistant or, when unset, the sole enabled AI assistant.
func (m *Manager) resolveLivechatAssistantUserID() (int, error) {
	if m.livechatAssistantUserID > 0 {
		return m.livechatAssistantUserID, nil
	}
	var ids []int
	err := m.db.Select(&ids, `SELECT user_id FROM ai_assistants WHERE enabled = true ORDER BY id`)
	if err != nil {
		return 0, err
	}
	switch len(ids) {
	case 0:
		return 0, nil
	case 1:
		return ids[0], nil
	default:
		m.lo.Warn("livechat AI auto-assign disabled: multiple enabled ai_assistants; set ai.livechat_assistant_user_id")
		return 0, nil
	}
}
