//go:build test_db_postgres || test_db_sqlite

package firewalldb

import (
	"context"
	"testing"
	"time"

	"github.com/lightninglabs/lightning-terminal/session"
	"github.com/lightningnetwork/lnd/clock"
	"github.com/stretchr/testify/require"
)

// TestFailStaleActions tests that FailStaleActions only moves the actions that
// are in the init state and that were created before the given time to the
// error state.
func TestFailStaleActions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	start := time.Unix(1000, 0)
	testClock := clock.NewTestClock(start)

	sessDB := session.NewTestDB(t, testClock)
	db := NewTestDBWithSessions(t, sessDB, testClock)

	sqlDB, ok := db.(*SQLDB)
	require.True(t, ok)

	// addAction adds an action at the given time and moves it to the
	// given state.
	addAction := func(at time.Time, method string, state ActionState) {
		testClock.SetTime(at)

		locator, err := db.AddAction(ctx, &AddActionReq{
			RPCMethod: method,
		})
		require.NoError(t, err)

		if state == ActionStateInit {
			return
		}

		var reason string
		if state == ActionStateError {
			reason = "some error"
		}

		err = db.SetActionState(ctx, locator, state, reason)
		require.NoError(t, err)
	}

	cutoff := start.Add(time.Hour)

	// Actions created before the cutoff. Only the init one is stale.
	addAction(start, "old-init", ActionStateInit)
	addAction(start, "old-done", ActionStateDone)
	addAction(start, "old-error", ActionStateError)

	// Actions created after the cutoff. None of them is stale.
	addAction(cutoff.Add(time.Minute), "new-init", ActionStateInit)
	addAction(cutoff.Add(time.Minute), "new-done", ActionStateDone)

	// An empty reason is not allowed.
	_, err := sqlDB.FailStaleActions(ctx, cutoff, "")
	require.Error(t, err)

	// Use a different time zone for the cutoff to make sure that the
	// comparison is done in UTC.
	numFailed, err := sqlDB.FailStaleActions(
		ctx, cutoff.In(time.FixedZone("test", 5*60*60)), "stale",
	)
	require.NoError(t, err)
	require.EqualValues(t, 1, numFailed)

	actions, _, _, err := db.ListActions(ctx, nil)
	require.NoError(t, err)
	require.Len(t, actions, 5)

	type result struct {
		state  ActionState
		reason string
	}
	expected := map[string]result{
		"old-init":  {ActionStateError, "stale"},
		"old-done":  {ActionStateDone, ""},
		"old-error": {ActionStateError, "some error"},
		"new-init":  {ActionStateInit, ""},
		"new-done":  {ActionStateDone, ""},
	}
	for _, a := range actions {
		exp, ok := expected[a.RPCMethod]
		require.True(t, ok)
		require.Equal(t, exp.state, a.State, a.RPCMethod)
		require.Equal(t, exp.reason, a.ErrorReason, a.RPCMethod)
	}

	// Running it again doesn't change anything.
	numFailed, err = sqlDB.FailStaleActions(ctx, cutoff, "stale")
	require.NoError(t, err)
	require.Zero(t, numFailed)
}
