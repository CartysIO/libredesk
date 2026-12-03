package migrations

import (
	"testing"

	"github.com/abhinavxd/libredesk/internal/emailassign"
	"github.com/abhinavxd/libredesk/internal/testutil"
)

func TestV2_9_0_RC10_CLYR6WaitingContact(t *testing.T) {
	db := testutil.NewDB(t, "mig_clyr_6_waiting")
	for range 2 {
		if err := V2_9_0_RC10_CLYR6(db, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := db.Get(&n, `SELECT COUNT(*) FROM users WHERE external_user_id = $1 AND first_name = $2 AND email IS NULL`, emailassign.WaitingExternalID, emailassign.WaitingName); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("waiting contacts = %d", n)
	}
}
