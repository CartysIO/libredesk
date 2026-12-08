// Package emailassign chooses the contact and organization of an email conversation.
//
// The support team is every non-deleted agent. Inbox addresses count the same way.
// The oldest message decides. A customer who wrote it is the contact. A support sender's
// To is the contact when those customers already exist and share one default organization.
// Anything still unknown stays on the shared "Sin cliente" contact, except a thread that
// never leaves support: that one stays with the agent, and a later message does not move it.
// Once a customer with a default organization is assigned, the assignment is locked.
// A person can still change the organization by hand, and that locks it too.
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
	// MetaAgentInitiatedOutbound marks an inbound copy of an agent's outbound email (On customer).
	MetaAgentInitiatedOutbound = "agent_initiated_outbound"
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

// Directory is the support team and one inbox. Both are addresses that are not customers.
type Directory struct {
	Team  map[string]struct{}
	Inbox map[string]struct{}
}

// Decision is who the conversation belongs to. Lock is set only for a customer
// who has a default organization. OrganizationID 0 clears the organization.
type Decision struct {
	ContactID      int
	OrganizationID int
	Lock           bool
}

// Decide reads messages oldest first. lookup returns an existing contact or agent
// and must not create one. waitingID is the shared contact used while the customer
// is unknown.
func Decide(messages []Header, lookup func(email string) *Contact, dir Directory, waitingID int) Decision {
	waiting := Decision{ContactID: waitingID}
	if len(messages) == 0 || waitingID == 0 {
		return waiting
	}
	first := messages[0]
	from := canonicalEmail(first.From)

	// The person who wrote first is the customer, even before they have an organization.
	// A later message does not replace them, and the To is not consulted.
	if dir.outside(from) {
		if c := qualified(lookup, from, dir, waitingID); c != nil {
			return locked(*c)
		}
		return waiting
	}

	var candidates []Contact
	toNamesOutsider := false
	for _, addr := range first.To {
		email := canonicalEmail(addr)
		if dir.outside(email) {
			toNamesOutsider = true
		}
		if c := qualified(lookup, email, dir, waitingID); c != nil {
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
			byEmail[canonicalEmail(c.Email)] = c
		}
		for _, msg := range messages[1:] {
			if c, ok := byEmail[canonicalEmail(msg.From)]; ok {
				return locked(c)
			}
		}
		return waiting
	}

	// The To names someone outside support, but nobody there already has an organization.
	// A later message from a customer who has one assigns them. Until then, wait.
	if toNamesOutsider {
		for _, msg := range messages[1:] {
			if c := qualified(lookup, canonicalEmail(msg.From), dir, waitingID); c != nil {
				return locked(*c)
			}
		}
		return waiting
	}

	// From and To are only support. Someone else in Cc or Bcc means this is not an internal thread.
	if namesOutsider(append(append([]string{}, first.Cc...), first.Bcc...), dir) {
		return waiting
	}

	// The thread never leaves support. The agent keeps it, and a later customer does not take it.
	return supportAgent(first, lookup, dir, waitingID)
}

// outside reports whether email belongs to a customer: not an agent and not this inbox.
func (d Directory) outside(email string) bool {
	if email == "" {
		return false
	}
	if _, ok := d.Team[email]; ok {
		return false
	}
	if _, ok := d.Inbox[email]; ok {
		return false
	}
	return true
}

func (d Directory) agent(email string) bool {
	_, ok := d.Team[email]
	return ok
}

func namesOutsider(addrs []string, dir Directory) bool {
	for _, addr := range addrs {
		if dir.outside(canonicalEmail(addr)) {
			return true
		}
	}
	return false
}

func qualified(lookup func(string) *Contact, email string, dir Directory, waitingID int) *Contact {
	if !dir.outside(email) {
		return nil
	}
	c := lookup(email)
	if c == nil || c.ID == 0 || c.ID == waitingID || c.OrganizationID == 0 {
		return nil
	}
	if !dir.outside(canonicalEmail(c.Email)) {
		return nil
	}
	return c
}

// supportAgent is the agent who sent an internal thread, or the first agent on it
// when the sender is an inbox address. With no agent, the conversation waits.
func supportAgent(first Header, lookup func(string) *Contact, dir Directory, waitingID int) Decision {
	waiting := Decision{ContactID: waitingID}
	if c := knownAgent(lookup, canonicalEmail(first.From), dir, waitingID); c != nil {
		return provisional(*c)
	}
	for _, addr := range append(append([]string{}, first.To...), append(first.Cc, first.Bcc...)...) {
		if c := knownAgent(lookup, canonicalEmail(addr), dir, waitingID); c != nil {
			return provisional(*c)
		}
	}
	return waiting
}

func knownAgent(lookup func(string) *Contact, email string, dir Directory, waitingID int) *Contact {
	if !dir.agent(email) {
		return nil
	}
	c := lookup(email)
	if c == nil || c.ID == 0 || c.ID == waitingID {
		return nil
	}
	return c
}

func locked(c Contact) Decision {
	return Decision{ContactID: c.ID, OrganizationID: c.OrganizationID, Lock: true}
}

func provisional(c Contact) Decision {
	return Decision{ContactID: c.ID, OrganizationID: c.OrganizationID}
}

func canonicalEmail(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if addr, err := mail.ParseAddress(value); err == nil && addr.Address != "" {
		return strings.ToLower(addr.Address)
	}
	return strings.ToLower(value)
}
