// Package emailassign chooses the contact and organization of an email conversation.
//
// The support team is every non-deleted agent. Inbox addresses count the same way.
// A conversation stays provisional (the shared "Sin cliente" contact, or the agent
// when the thread has nobody else) until a customer with a default organization is
// known. After that the assignment is locked. A person can still change the
// organization by hand, and that locks it too.
package emailassign

import (
	"net/mail"
	"strings"
)

const (
	// WaitingExternalID marks the shared contact used until a customer is known.
	WaitingExternalID = "clyr:unassigned"
	// WaitingName is the name shown for that contact.
	WaitingName = "Sin cliente"

	// MetaLock is the conversations.meta key that stops automatic reassignment.
	MetaLock = "contact_assignment_locked"
	// MetaSlackPending marks a root Slack message that still shows the previous contact.
	MetaSlackPending = "contact_assignment_slack_pending"
)

// Contact is an existing person the decision may assign. OrganizationID is 0 when
// the person has no default organization.
type Contact struct {
	ID             int    `db:"id"`
	Email          string `db:"email"`
	OrganizationID int    `db:"organization_id"`
}

// Header is the From/To/Cc/Bcc stored on one message. From is a single address.
type Header struct {
	From string
	To   []string
	Cc   []string
	Bcc  []string
}

// Decision is who the conversation belongs to. Lock is set only for a customer
// who has a default organization. OrganizationID 0 clears the organization.
type Decision struct {
	ContactID      int
	OrganizationID int
	Lock           bool
}

// Decide reads messages oldest first. lookup returns an existing contact or agent
// and must not create one. team and inbox are canonical addresses. waitingID is
// the shared contact used while the customer is unknown.
func Decide(messages []Header, lookup func(email string) *Contact, team, inbox map[string]struct{}, waitingID int) Decision {
	waiting := Decision{ContactID: waitingID}
	if len(messages) == 0 || waitingID == 0 {
		return waiting
	}
	first := messages[0]
	from := canon(first.From)

	// The person who wrote first is the customer, even before they have an organization.
	// A later message does not replace them, and the To is not consulted.
	if external(from, team, inbox) {
		if c := qualified(lookup, from, team, inbox, waitingID); c != nil {
			return locked(*c)
		}
		return waiting
	}

	var candidates []Contact
	for _, addr := range first.To {
		if c := qualified(lookup, canon(addr), team, inbox, waitingID); c != nil {
			candidates = append(candidates, *c)
		}
	}
	if len(candidates) > 0 {
		org := candidates[0].OrganizationID
		same := true
		for _, c := range candidates[1:] {
			if c.OrganizationID != org {
				same = false
				break
			}
		}
		if same {
			// First qualifying address in the To. A later pass picks the same one.
			return locked(candidates[0])
		}
		byEmail := make(map[string]Contact, len(candidates))
		for _, c := range candidates {
			byEmail[canon(c.Email)] = c
		}
		for _, msg := range messages[1:] {
			if c, ok := byEmail[canon(msg.From)]; ok {
				return locked(c)
			}
		}
		return waiting
	}

	// The To named nobody we already know. A later message from a customer does.
	for _, msg := range messages[1:] {
		if c := qualified(lookup, canon(msg.From), team, inbox, waitingID); c != nil {
			return locked(*c)
		}
	}

	for _, addr := range append(append([]string{}, first.Cc...), first.Bcc...) {
		if external(canon(addr), team, inbox) {
			return waiting
		}
	}

	// The thread never leaves the team. The agent who sent it keeps it, provisionally.
	if _, ok := team[from]; ok {
		if c := lookup(from); c != nil && c.ID != 0 && c.ID != waitingID {
			return Decision{ContactID: c.ID, OrganizationID: c.OrganizationID}
		}
	}
	return waiting
}

func qualified(lookup func(string) *Contact, email string, team, inbox map[string]struct{}, waitingID int) *Contact {
	if !external(email, team, inbox) {
		return nil
	}
	c := lookup(email)
	if c == nil || c.ID == 0 || c.ID == waitingID || c.OrganizationID == 0 {
		return nil
	}
	if !external(canon(c.Email), team, inbox) {
		return nil
	}
	return c
}

func locked(c Contact) Decision {
	return Decision{ContactID: c.ID, OrganizationID: c.OrganizationID, Lock: true}
}

func external(email string, team, inbox map[string]struct{}) bool {
	if email == "" {
		return false
	}
	if _, ok := team[email]; ok {
		return false
	}
	if _, ok := inbox[email]; ok {
		return false
	}
	return true
}

func canon(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if addr, err := mail.ParseAddress(value); err == nil && addr.Address != "" {
		return strings.ToLower(addr.Address)
	}
	return strings.ToLower(value)
}
