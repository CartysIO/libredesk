package migrations

import (
	"testing"

	"github.com/abhinavxd/libredesk/internal/testutil"
)

func TestV2_9_0_RC10_CLYR7Idempotent(t *testing.T) {
	db := testutil.NewDB(t, "mig_clyr_7_agent_initiated")
	for range 2 {
		if err := V2_9_0_RC10_CLYR7(db, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
}
