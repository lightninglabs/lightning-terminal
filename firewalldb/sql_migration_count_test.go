package firewalldb

import (
	"context"
	"testing"
	"time"

	"github.com/lightninglabs/lightning-terminal/accounts"
	"github.com/lightninglabs/lightning-terminal/session"
	"github.com/lightningnetwork/lnd/clock"
	"github.com/stretchr/testify/require"
)

// TestCountActions tests that countActions returns the number of actions in
// the KV actions store.
func TestCountActions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	clk := clock.NewTestClock(time.Now())
	dir := t.TempDir()

	acctStore, err := accounts.NewBoltStore(dir, accounts.DBFilename, clk)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, acctStore.Close()) })

	sessStore, err := session.NewDB(dir, session.DBFilename, clk, acctStore)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sessStore.Close()) })

	boltDB, err := NewBoltDB(dir, DBFilename, sessStore, acctStore, clk)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, boltDB.Close()) })

	count, err := countActions(boltDB.DB)
	require.NoError(t, err)
	require.Zero(t, count)

	const numActions = 25
	for i := 0; i < numActions; i++ {
		_, err := boltDB.AddAction(ctx, &AddActionReq{
			RPCMethod: "method",
		})
		require.NoError(t, err)
	}

	count, err = countActions(boltDB.DB)
	require.NoError(t, err)
	require.Equal(t, numActions, count)
}

// TestProgressPercent tests the progress percentage calculation.
func TestProgressPercent(t *testing.T) {
	t.Parallel()

	require.InDelta(t, 100.0, progressPercent(0, 0), 0.001)
	require.InDelta(t, 0.0, progressPercent(0, 10), 0.001)
	require.InDelta(t, 33.333, progressPercent(1, 3), 0.001)
	require.InDelta(t, 100.0, progressPercent(10, 10), 0.001)
}
