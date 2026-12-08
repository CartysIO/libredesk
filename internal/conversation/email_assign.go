package conversation

import (
	"time"

	"github.com/abhinavxd/libredesk/internal/conversation/models"
	"github.com/abhinavxd/libredesk/internal/emailassign"
	"github.com/abhinavxd/libredesk/internal/stringutil"
	wmodels "github.com/abhinavxd/libredesk/internal/webhook/models"
)

// routeEmailConversation files an email on the customer the thread is about before the
// conversation is created, and moves a provisional conversation when a later message
// identifies that customer.
func (m *Manager) routeEmailConversation(in models.IncomingMessage, conversationID int) (int, string, bool, error) {
	if conversationID == 0 {
		sourceIDs := append([]string{in.InReplyTo}, in.References...)
		found, err := m.messageExistsBySourceID(sourceIDs)
		if err != nil && err != errConversationNotFound {
			return 0, "", false, err
		}
		conversationID = found
	}
	if conversationID == 0 {
		return m.createEmailConversation(in)
	}
	if err := m.reassignEmailConversation(conversationID, in); err != nil {
		m.lo.Error("error assigning email conversation", "conversation_id", conversationID, "error", err)
	}
	uuid, err := m.GetConversationUUID(conversationID)
	if err != nil {
		return 0, "", false, err
	}
	return conversationID, uuid, false, nil
}

func (m *Manager) createEmailConversation(in models.IncomingMessage) (int, string, bool, error) {
	decision, err := emailassign.Evaluate(m.db, in.InboxID, []emailassign.Header{emailassign.ParseHeader(in.Meta)})
	if err != nil {
		m.lo.Error("error choosing email conversation contact", "error", err)
		decision = emailassign.Decision{ContactID: in.Contact.ID}
	}
	contactID := decision.ContactID
	if contactID == 0 {
		contactID = in.Contact.ID
	}
	var meta map[string]any
	if decision.Lock {
		meta = map[string]any{emailassign.MetaLock: true}
	}
	initialStatus := models.StatusOpen
	if dir, dirErr := emailassign.DirectoryForInbox(m.db, in.InboxID); dirErr == nil {
		if emailassign.AgentInitiatedToCustomer([]emailassign.Header{emailassign.ParseHeader(in.Meta)}, dir) {
			initialStatus = models.StatusOnCustomer
		}
	} else {
		m.lo.Error("error loading support directory for email status", "error", dirErr)
	}
	id, uuid, err := m.createConversationInOrganization(
		0,
		contactID,
		in.InboxID,
		stringutil.HTML2Text(in.Content),
		time.Now(),
		in.Subject,
		false,
		meta,
		nil,
		0,
		0,
		initialStatus,
	)
	if err != nil || id == 0 {
		return 0, "", false, err
	}
	return id, uuid, true, nil
}

func (m *Manager) reassignEmailConversation(conversationID int, in models.IncomingMessage) error {
	provisional, err := emailassign.Provisional(m.db, conversationID)
	if err != nil || !provisional {
		return err
	}
	headers, err := emailassign.LoadHeaders(m.db, conversationID)
	if err != nil {
		return err
	}
	incoming := emailassign.ParseHeader(in.Meta)
	if emailassign.HasAddress(incoming) {
		headers = append(headers, incoming)
	}
	if len(headers) == 0 {
		return nil
	}
	decision, err := emailassign.Evaluate(m.db, in.InboxID, headers)
	if err != nil {
		return err
	}
	changed, err := emailassign.Apply(m.db, conversationID, decision)
	if err != nil || !changed {
		return err
	}
	m.broadcastEmailAssignment(conversationID)
	return nil
}

func (m *Manager) broadcastEmailAssignment(conversationID int) {
	conv, err := m.GetConversation(conversationID, "", "")
	if err != nil {
		m.lo.Error("error loading conversation after email assignment", "conversation_id", conversationID, "error", err)
		return
	}
	m.BroadcastConversationUpdate(conv.UUID, map[string]any{
		"contact_id":               conv.ContactID,
		"contact":                  conv.Contact,
		"organization_id":          conv.OrganizationID,
		"organization_name":        conv.OrganizationName,
		"organization_external_id": conv.OrganizationExternalID,
	})
	if m.webhookStore != nil {
		m.webhookStore.TriggerEvent(wmodels.EventConversationContactChanged, map[string]any{
			"conversation_uuid": conv.UUID,
		})
	}
}

// LockEmailContactAssignment stops the automatic rule after a person changes the organization.
// The contact did not change, so this does not refresh the Slack thread.
func (m *Manager) LockEmailContactAssignment(uuid string) error {
	return emailassign.Lock(m.db, uuid)
}

// emailSenderSkipsDomain reports whether this address is an agent or an inbox address.
func (m *Manager) emailSenderSkipsDomain(inboxID int, email string) bool {
	if m.db == nil {
		return false
	}
	skip, err := emailassign.BlocksDomainMatch(m.db, inboxID, email)
	if err != nil {
		m.lo.Error("error checking support-team address", "email", email, "error", err)
		return false
	}
	return skip
}
