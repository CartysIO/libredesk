package emailassign

import "github.com/jmoiron/sqlx"

// AgentInitiatedToCustomer reports whether the oldest message is a support agent writing to
// at least one address that is not on the team and not an inbox address. An empty slice
// or a customer-sent first message returns false.
func AgentInitiatedToCustomer(messages []Header, dir Directory) bool {
	if len(messages) == 0 {
		return false
	}
	first := messages[0]
	from := canonicalEmail(first.From)
	if from == "" || !dir.agent(from) {
		return false
	}
	for _, addr := range first.To {
		if dir.outside(canonicalEmail(addr)) {
			return true
		}
	}
	return false
}

// CustomerRepliedAfterFirst reports whether any message after the first has a From address
// outside the support team and inbox. messages must be oldest first.
func CustomerRepliedAfterFirst(messages []Header, dir Directory) bool {
	for _, msg := range messages[1:] {
		if dir.outside(canonicalEmail(msg.From)) {
			return true
		}
	}
	return false
}

// DirectoryForInbox loads the support team and inbox addresses for Decide-style checks.
func DirectoryForInbox(db *sqlx.DB, inboxID int) (Directory, error) {
	team, err := teamEmails(db)
	if err != nil {
		return Directory{}, err
	}
	inboxAddrs, err := inboxEmails(db, inboxID)
	if err != nil {
		return Directory{}, err
	}
	return Directory{Team: team, Inbox: inboxAddrs}, nil
}
