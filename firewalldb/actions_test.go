package firewalldb

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/lightninglabs/lightning-terminal/accounts"
	litmac "github.com/lightninglabs/lightning-terminal/macaroons"
	"github.com/lightninglabs/lightning-terminal/session"
	"github.com/lightningnetwork/lnd/clock"
	"github.com/lightningnetwork/lnd/fn"
	"github.com/stretchr/testify/require"
)

var (
	testTime1 = time.Unix(12300, 0)
	testTime2 = time.Unix(32100, 0)
)

// TestActionStorage tests that the ActionsListDB CRUD logic.
func TestActionStorage(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	clock := clock.NewTestClock(testTime1)
	accountsDB := accounts.NewTestDB(t, clock)
	sessDB := session.NewTestDBWithAccounts(t, clock, accountsDB)

	db := NewTestDBWithSessionsAndAccounts(t, sessDB, accountsDB, clock)

	// Assert that attempting to add an action for a session that does not
	// exist returns an error.
	_, err := db.AddAction(ctx, &AddActionReq{
		SessionID: fn.Some(session.ID{1, 2, 3, 4}),
	})
	require.ErrorIs(t, err, session.ErrSessionNotFound)

	// Assert that attempting to add an action that links to an account
	// that does not exist returns an error.
	_, err = db.AddAction(ctx, &AddActionReq{
		AccountID: fn.Some(accounts.AccountID{1, 2, 3, 4}),
	})
	require.ErrorIs(t, err, accounts.ErrAccNotFound)

	// Add two sessions to the session DB so that we can reference them.
	sess1, err := sessDB.NewSession(
		ctx, "sess 1", session.TypeAutopilot, time.Unix(1000, 0),
		"something",
	)
	require.NoError(t, err)

	sess2, err := sessDB.NewSession(
		ctx, "sess 2", session.TypeAutopilot, time.Unix(1000, 0),
		"something",
	)
	require.NoError(t, err)

	// Add an account that we can link to as well.
	acct1, err := accountsDB.NewAccount(ctx, 0, time.Time{}, "foo")
	require.NoError(t, err)

	sess1RootKeyID := litmac.NewSuperMacaroonRootKeyID(sess1.ID)

	action1Req := &AddActionReq{
		SessionID:          fn.Some(sess1.ID),
		AccountID:          fn.Some(acct1.ID),
		MacaroonRootKeyID:  fn.Some(sess1RootKeyID),
		ActorName:          "Autopilot",
		FeatureName:        "auto-fees",
		Trigger:            "fee too low",
		Intent:             "increase fee",
		StructuredJsonData: "{\"something\":\"nothing\"}",
		RPCMethod:          "UpdateChanPolicy",
		RPCParamsJson:      []byte("new fee"),
	}

	action1 := &Action{
		AddActionReq: *action1Req,
		AttemptedAt:  testTime1,
		State:        ActionStateDone,
	}

	sess2RootKeyID := litmac.NewSuperMacaroonRootKeyID(sess2.ID)

	action2Req := &AddActionReq{
		SessionID:         fn.Some(sess2.ID),
		MacaroonRootKeyID: fn.Some(sess2RootKeyID),
		ActorName:         "Autopilot",
		FeatureName:       "rebalancer",
		Trigger:           "channels not balanced",
		Intent:            "balance",
		RPCMethod:         "SendToRoute",
		RPCParamsJson:     []byte("hops, amount"),
	}

	action2 := &Action{
		AddActionReq: *action2Req,
		AttemptedAt:  testTime2,
		State:        ActionStateInit,
	}

	actions, _, _, err := db.ListActions(
		ctx, nil,
		WithActionSessionID(sess1.ID),
		WithActionState(ActionStateDone),
	)
	require.NoError(t, err)
	require.Len(t, actions, 0)

	actions, _, _, err = db.ListActions(
		ctx, nil,
		WithActionSessionID(sess2.ID),
		WithActionState(ActionStateDone),
	)
	require.NoError(t, err)
	require.Len(t, actions, 0)

	locator1, err := db.AddAction(ctx, action1Req)
	require.NoError(t, err)
	err = db.SetActionState(ctx, locator1, ActionStateDone, "")
	require.NoError(t, err)

	clock.SetTime(testTime2)

	locator2, err := db.AddAction(ctx, action2Req)
	require.NoError(t, err)

	actions, _, _, err = db.ListActions(
		ctx, nil,
		WithActionSessionID(sess1.ID),
		WithActionState(ActionStateDone),
	)
	require.NoError(t, err)
	require.Len(t, actions, 1)
	assertEqualActions(t, action1, actions[0])

	actions, _, _, err = db.ListActions(
		ctx, nil,
		WithActionSessionID(sess2.ID),
		WithActionState(ActionStateDone),
	)
	require.NoError(t, err)
	require.Len(t, actions, 0)

	err = db.SetActionState(ctx, locator2, ActionStateDone, "")
	require.NoError(t, err)

	actions, _, _, err = db.ListActions(
		ctx, nil,
		WithActionSessionID(sess2.ID),
		WithActionState(ActionStateDone),
	)
	require.NoError(t, err)
	require.Len(t, actions, 1)
	action2.State = ActionStateDone
	assertEqualActions(t, action2, actions[0])

	_, err = db.AddAction(ctx, action1Req)
	require.NoError(t, err)

	// Check that providing no session id and no filter function returns
	// all the actions.
	actions, _, _, err = db.ListActions(ctx, &ListActionsQuery{
		IndexOffset: 0,
		MaxNum:      100,
		Reversed:    false,
	})
	require.NoError(t, err)
	require.Len(t, actions, 3)

	// Try set an error reason for a non Errored state.
	err = db.SetActionState(ctx, locator2, ActionStateDone, "hello")
	require.Error(t, err)

	// Now try move the action to errored with a reason.
	err = db.SetActionState(ctx, locator2, ActionStateError, "fail whale")
	require.NoError(t, err)

	actions, _, _, err = db.ListActions(
		ctx, nil,
		WithActionSessionID(sess2.ID),
		WithActionState(ActionStateError),
	)
	require.NoError(t, err)
	require.Len(t, actions, 1)
	action2.State = ActionStateError
	action2.ErrorReason = "fail whale"
	assertEqualActions(t, action2, actions[0])
}

// TestListActions tests some ListAction options.
// TODO(elle): cover more test cases here.
func TestListActions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	clock := clock.NewDefaultClock()
	sessDB := session.NewTestDB(t, clock)

	db := NewTestDBWithSessions(t, sessDB, clock)

	// Add 2 sessions that we can reference.
	sess1, err := sessDB.NewSession(
		ctx, "sess 1", session.TypeAutopilot, time.Unix(1000, 0),
		"something",
	)
	require.NoError(t, err)

	sess2, err := sessDB.NewSession(
		ctx, "sess 2", session.TypeAutopilot, time.Unix(1000, 0),
		"nothing",
	)
	require.NoError(t, err)

	actionIds := 0
	addAction := func(sessionID [4]byte) {
		actionIds++

		sessRootKeyID := litmac.NewSuperMacaroonRootKeyID(sessionID)

		actionReq := &AddActionReq{
			MacaroonRootKeyID:  fn.Some(sessRootKeyID),
			ActorName:          "Autopilot",
			FeatureName:        fmt.Sprintf("%d", actionIds),
			Trigger:            "fee too low",
			Intent:             "increase fee",
			StructuredJsonData: "{\"something\":\"nothing\"}",
			RPCMethod:          "UpdateChanPolicy",
			RPCParamsJson:      []byte("new fee"),
		}

		_, err := db.AddAction(ctx, actionReq)
		require.NoError(t, err)
	}

	type action struct {
		sessionID [4]byte
		actionID  string
	}

	assertActions := func(dbActions []*Action, al []*action) {
		require.Len(t, dbActions, len(al))
		for i, a := range al {
			require.EqualValues(
				t, a.sessionID, dbActions[i].MacaroonId(),
			)
			require.Equal(t, a.actionID, dbActions[i].FeatureName)
		}
	}

	addAction(sess1.ID)
	addAction(sess1.ID)
	addAction(sess1.ID)
	addAction(sess1.ID)
	addAction(sess2.ID)

	actions, lastIndex, totalCount, err := db.ListActions(ctx, nil)
	require.NoError(t, err)
	require.Len(t, actions, 5)
	require.EqualValues(t, 5, lastIndex)
	require.EqualValues(t, 0, totalCount)
	assertActions(actions, []*action{
		{sess1.ID, "1"},
		{sess1.ID, "2"},
		{sess1.ID, "3"},
		{sess1.ID, "4"},
		{sess2.ID, "5"},
	})

	query := &ListActionsQuery{
		Reversed: true,
	}

	actions, lastIndex, totalCount, err = db.ListActions(ctx, query)
	require.NoError(t, err)
	require.Len(t, actions, 5)
	require.EqualValues(t, 1, lastIndex)
	require.EqualValues(t, 0, totalCount)
	assertActions(actions, []*action{
		{sess2.ID, "5"},
		{sess1.ID, "4"},
		{sess1.ID, "3"},
		{sess1.ID, "2"},
		{sess1.ID, "1"},
	})

	actions, lastIndex, totalCount, err = db.ListActions(
		ctx, &ListActionsQuery{
			CountAll: true,
		},
	)
	require.NoError(t, err)
	require.Len(t, actions, 5)
	require.EqualValues(t, 5, lastIndex)
	require.EqualValues(t, 5, totalCount)
	assertActions(actions, []*action{
		{sess1.ID, "1"},
		{sess1.ID, "2"},
		{sess1.ID, "3"},
		{sess1.ID, "4"},
		{sess2.ID, "5"},
	})

	actions, lastIndex, totalCount, err = db.ListActions(
		ctx, &ListActionsQuery{
			CountAll: true,
			Reversed: true,
		},
	)
	require.NoError(t, err)
	require.Len(t, actions, 5)
	require.EqualValues(t, 1, lastIndex)
	require.EqualValues(t, 5, totalCount)
	assertActions(actions, []*action{
		{sess2.ID, "5"},
		{sess1.ID, "4"},
		{sess1.ID, "3"},
		{sess1.ID, "2"},
		{sess1.ID, "1"},
	})

	addAction(sess2.ID)
	addAction(sess2.ID)
	addAction(sess1.ID)
	addAction(sess1.ID)
	addAction(sess2.ID)

	actions, lastIndex, totalCount, err = db.ListActions(ctx, nil)
	require.NoError(t, err)
	require.Len(t, actions, 10)
	require.EqualValues(t, 10, lastIndex)
	require.EqualValues(t, 0, totalCount)
	assertActions(actions, []*action{
		{sess1.ID, "1"},
		{sess1.ID, "2"},
		{sess1.ID, "3"},
		{sess1.ID, "4"},
		{sess2.ID, "5"},
		{sess2.ID, "6"},
		{sess2.ID, "7"},
		{sess1.ID, "8"},
		{sess1.ID, "9"},
		{sess2.ID, "10"},
	})

	actions, lastIndex, totalCount, err = db.ListActions(
		ctx, &ListActionsQuery{
			MaxNum:   3,
			CountAll: true,
		},
	)
	require.NoError(t, err)
	require.Len(t, actions, 3)
	require.EqualValues(t, 3, lastIndex)
	require.EqualValues(t, 10, totalCount)
	assertActions(actions, []*action{
		{sess1.ID, "1"},
		{sess1.ID, "2"},
		{sess1.ID, "3"},
	})

	actions, lastIndex, totalCount, err = db.ListActions(
		ctx, &ListActionsQuery{
			MaxNum:      3,
			IndexOffset: 3,
		},
	)
	require.NoError(t, err)
	require.Len(t, actions, 3)
	require.EqualValues(t, 6, lastIndex)
	require.EqualValues(t, 0, totalCount)
	assertActions(actions, []*action{
		{sess1.ID, "4"},
		{sess2.ID, "5"},
		{sess2.ID, "6"},
	})

	actions, lastIndex, totalCount, err = db.ListActions(
		ctx, &ListActionsQuery{
			MaxNum:      3,
			IndexOffset: 3,
			CountAll:    true,
		},
	)
	require.NoError(t, err)
	require.Len(t, actions, 3)
	require.EqualValues(t, 6, lastIndex)
	require.EqualValues(t, 10, totalCount)
	assertActions(actions, []*action{
		{sess1.ID, "4"},
		{sess2.ID, "5"},
		{sess2.ID, "6"},
	})
}

// TestListGroupActions tests that the listGroupActions correctly returns all
// actions in a particular session group.
func TestListGroupActions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := clock.NewTestClock(testTime1)

	sessDB := session.NewTestDB(t, clock)

	// Create two sessions both linked to session 1's group.
	sess1, err := sessDB.NewSession(
		ctx, "sess 1", session.TypeAutopilot, time.Unix(1000, 0),
		"something",
	)
	require.NoError(t, err)

	// We'll first need to revoke session 1 before we can link another
	// session to the group.
	require.NoError(
		t, sessDB.ShiftState(ctx, sess1.ID, session.StateCreated),
	)
	require.NoError(
		t, sessDB.ShiftState(ctx, sess1.ID, session.StateRevoked),
	)

	group1 := sess1.GroupID

	// Create session 2 and link it to the same group as session 1.
	sess2, err := sessDB.NewSession(
		ctx, "sess 2", session.TypeAutopilot, time.Unix(1000, 0),
		"something", session.WithLinkedGroupID(&group1),
	)
	require.NoError(t, err)

	sess1RootKeyID := litmac.NewSuperMacaroonRootKeyID(sess1.ID)

	action1Req := &AddActionReq{
		SessionID:          fn.Some(sess1.ID),
		MacaroonRootKeyID:  fn.Some(sess1RootKeyID),
		ActorName:          "Autopilot",
		FeatureName:        "auto-fees",
		Trigger:            "fee too low",
		Intent:             "increase fee",
		StructuredJsonData: "{\"something\":\"nothing\"}",
		RPCMethod:          "UpdateChanPolicy",
		RPCParamsJson:      []byte("new fee"),
	}

	action1 := &Action{
		AddActionReq: *action1Req,
		AttemptedAt:  testTime1,
		State:        ActionStateDone,
	}

	sess2RootKeyID := litmac.NewSuperMacaroonRootKeyID(sess2.ID)

	action2Req := &AddActionReq{
		SessionID:         fn.Some(sess2.ID),
		MacaroonRootKeyID: fn.Some(sess2RootKeyID),
		ActorName:         "Autopilot",
		FeatureName:       "rebalancer",
		Trigger:           "channels not balanced",
		Intent:            "balance",
		RPCMethod:         "SendToRoute",
		RPCParamsJson:     []byte("hops, amount"),
	}

	action2 := &Action{
		AddActionReq: *action2Req,
		AttemptedAt:  testTime2,
		State:        ActionStateInit,
	}

	db := NewTestDBWithSessions(t, sessDB, clock)

	// There should not be any actions in group 1 yet.
	al, _, _, err := db.ListActions(ctx, nil, WithActionGroupID(group1))
	require.NoError(t, err)
	require.Empty(t, al)

	// Add an action under session 1.
	locator1, err := db.AddAction(ctx, action1Req)
	require.NoError(t, err)
	err = db.SetActionState(ctx, locator1, ActionStateDone, "")
	require.NoError(t, err)

	// There should now be one action in the group.
	al, _, _, err = db.ListActions(ctx, nil, WithActionGroupID(group1))
	require.NoError(t, err)
	require.Len(t, al, 1)
	assertEqualActions(t, action1, al[0])

	clock.SetTime(testTime2)

	// Add an action under session 2.
	_, err = db.AddAction(ctx, action2Req)
	require.NoError(t, err)

	// There should now be two actions in the group.
	al, _, _, err = db.ListActions(ctx, nil, WithActionGroupID(group1))
	require.NoError(t, err)
	require.Len(t, al, 2)
	assertEqualActions(t, action1, al[0])
	assertEqualActions(t, action2, al[1])

	// Try the reversed query too.
	al, _, _, err = db.ListActions(
		ctx, &ListActionsQuery{Reversed: true},
		WithActionGroupID(group1),
	)
	require.NoError(t, err)
	require.Len(t, al, 2)
	assertEqualActions(t, action2, al[0])
	assertEqualActions(t, action1, al[1])
}

// TestDeleteActions tests that DeleteActions deletes exactly the actions that
// match the given filters, and that actions performed under an Autopilot
// session are never deleted.
func TestDeleteActions(t *testing.T) {
	t.Parallel()

	var (
		time1 = time.Unix(1000, 0)
		time2 = time.Unix(2000, 0)
		time3 = time.Unix(3000, 0)
	)

	// testSetup holds the sessions that the test actions are linked to.
	type testSetup struct {
		db FirewallDBs

		// apSess1 and apSess2 are Autopilot sessions in the same group.
		apSess1 *session.Session
		apSess2 *session.Session

		// apSess3 is an Autopilot session in a group of its own.
		apSess3 *session.Session

		// macSess is a non-Autopilot session.
		macSess *session.Session
	}

	// newSetup creates a fresh DB and populates it with the following
	// actions, where each action is identified by its Intent:
	//
	//	intent  session  time   feature    actor      method   state
	//	ap1     apSess1  time1  auto-fees  Autopilot  Policy   done
	//	mac1    macSess  time1             user       Info     done
	//	ap2     apSess2  time2  rebalance  Autopilot  Route    done
	//	mac2    macSess  time2  manual     user       Invoice  init
	//	ap3     apSess3  time3  auto-fees  Autopilot  Policy   error
	//	none             time3                        Info     error
	newSetup := func(t *testing.T) *testSetup {
		ctx := context.Background()
		clock := clock.NewTestClock(time1)
		sessDB := session.NewTestDB(t, clock)

		apSess1, err := sessDB.NewSession(
			ctx, "ap 1", session.TypeAutopilot,
			time.Unix(10000, 0), "something",
		)
		require.NoError(t, err)

		// Session 1 must be revoked before another session can be
		// linked to its group.
		require.NoError(t, sessDB.ShiftState(
			ctx, apSess1.ID, session.StateCreated,
		))
		require.NoError(t, sessDB.ShiftState(
			ctx, apSess1.ID, session.StateRevoked,
		))

		apSess2, err := sessDB.NewSession(
			ctx, "ap 2", session.TypeAutopilot,
			time.Unix(10000, 0), "something",
			session.WithLinkedGroupID(&apSess1.GroupID),
		)
		require.NoError(t, err)

		apSess3, err := sessDB.NewSession(
			ctx, "ap 3", session.TypeAutopilot,
			time.Unix(10000, 0), "something",
		)
		require.NoError(t, err)

		macSess, err := sessDB.NewSession(
			ctx, "mac", session.TypeMacaroonAdmin,
			time.Unix(10000, 0), "something",
		)
		require.NoError(t, err)

		db := NewTestDBWithSessions(t, sessDB, clock)

		addAction := func(sess *session.Session, at time.Time,
			intent, feature, actor, method string,
			state ActionState) {

			req := &AddActionReq{
				ActorName:   actor,
				FeatureName: feature,
				Intent:      intent,
				RPCMethod:   method,
			}
			if sess != nil {
				rootKeyID := litmac.NewSuperMacaroonRootKeyID(
					sess.ID,
				)
				req.SessionID = fn.Some(sess.ID)
				req.MacaroonRootKeyID = fn.Some(rootKeyID)
			}

			clock.SetTime(at)
			locator, err := db.AddAction(ctx, req)
			require.NoError(t, err)

			if state == ActionStateInit {
				return
			}

			var errReason string
			if state == ActionStateError {
				errReason = "failed"
			}
			err = db.SetActionState(ctx, locator, state, errReason)
			require.NoError(t, err)
		}

		addAction(
			apSess1, time1, "ap1", "auto-fees", "Autopilot",
			"Policy", ActionStateDone,
		)
		addAction(
			macSess, time1, "mac1", "", "user", "Info",
			ActionStateDone,
		)
		addAction(
			apSess2, time2, "ap2", "rebalance", "Autopilot",
			"Route", ActionStateDone,
		)
		addAction(
			macSess, time2, "mac2", "manual", "user", "Invoice",
			ActionStateInit,
		)
		addAction(
			apSess3, time3, "ap3", "auto-fees", "Autopilot",
			"Policy", ActionStateError,
		)
		addAction(
			nil, time3, "none", "", "", "Info", ActionStateError,
		)

		return &testSetup{
			db:      db,
			apSess1: apSess1,
			apSess2: apSess2,
			apSess3: apSess3,
			macSess: macSess,
		}
	}

	allIntents := []string{"ap1", "mac1", "ap2", "mac2", "ap3", "none"}

	tests := []struct {
		name    string
		opts    func(s *testSetup) []ListActionOption
		deleted []string
	}{
		{
			name:    "no filters keeps autopilot actions",
			deleted: []string{"mac1", "mac2", "none"},
		},
		{
			name: "end time",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionEndTime(time2),
				}
			},
			deleted: []string{"mac1", "mac2"},
		},
		{
			name: "start time",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionStartTime(time2),
				}
			},
			deleted: []string{"mac2", "none"},
		},
		{
			name: "method",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionMethodName("Info"),
				}
			},
			deleted: []string{"mac1", "none"},
		},
		{
			name: "state",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionState(ActionStateError),
				}
			},
			deleted: []string{"none"},
		},
		{
			name: "actor",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionActorName("user"),
				}
			},
			deleted: []string{"mac1", "mac2"},
		},
		{
			name: "autopilot actor keeps autopilot actions",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionActorName("Autopilot"),
				}
			},
			deleted: nil,
		},
		{
			name: "feature",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionFeatureName("manual"),
				}
			},
			deleted: []string{"mac2"},
		},
		{
			name: "autopilot feature keeps autopilot actions",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionFeatureName("auto-fees"),
				}
			},
			deleted: nil,
		},
		{
			name: "non-autopilot session",
			opts: func(s *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionSessionID(s.macSess.ID),
				}
			},
			deleted: []string{"mac1", "mac2"},
		},
		{
			name: "autopilot session",
			opts: func(s *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionSessionID(s.apSess1.ID),
				}
			},
			deleted: nil,
		},
		{
			name: "autopilot group",
			opts: func(s *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionGroupID(s.apSess1.GroupID),
				}
			},
			deleted: nil,
		},
		{
			name: "combined filters",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionEndTime(time2),
					WithActionMethodName("Info"),
				}
			},
			deleted: []string{"mac1"},
		},
		{
			name: "no matches",
			opts: func(_ *testSetup) []ListActionOption {
				return []ListActionOption{
					WithActionMethodName("Unknown"),
				}
			},
			deleted: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			s := newSetup(t)

			var opts []ListActionOption
			if test.opts != nil {
				opts = test.opts(s)
			}

			numDeleted, err := s.db.DeleteActions(ctx, opts...)
			require.NoError(t, err)
			require.EqualValues(t, len(test.deleted), numDeleted)

			var expected []string
			for _, intent := range allIntents {
				if !slices.Contains(test.deleted, intent) {
					expected = append(expected, intent)
				}
			}

			actions, _, _, err := s.db.ListActions(ctx, nil)
			require.NoError(t, err)

			remaining := make([]string, 0, len(actions))
			for _, a := range actions {
				remaining = append(remaining, a.Intent)
			}
			require.ElementsMatch(t, expected, remaining)
		})
	}
}

// TestDeleteActionsThenAdd tests that the action store keeps working as
// expected after actions have been deleted from it.
func TestDeleteActionsThenAdd(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	clock := clock.NewTestClock(testTime1)
	sessDB := session.NewTestDB(t, clock)
	db := NewTestDBWithSessions(t, sessDB, clock)

	sess, err := sessDB.NewSession(
		ctx, "mac", session.TypeMacaroonAdmin, time.Unix(10000, 0),
		"something",
	)
	require.NoError(t, err)

	addAction := func(intent string) {
		_, err := db.AddAction(ctx, &AddActionReq{
			SessionID: fn.Some(sess.ID),
			MacaroonRootKeyID: fn.Some(
				litmac.NewSuperMacaroonRootKeyID(sess.ID),
			),
			Intent:    intent,
			RPCMethod: "GetInfo",
		})
		require.NoError(t, err)
	}

	assertIntents := func(expected ...string) {
		t.Helper()

		actions, _, _, err := db.ListActions(
			ctx, nil, WithActionSessionID(sess.ID),
		)
		require.NoError(t, err)

		var intents []string
		for _, a := range actions {
			intents = append(intents, a.Intent)
		}
		require.Equal(t, expected, intents)
	}

	// Deleting from an empty store is a no-op.
	numDeleted, err := db.DeleteActions(ctx)
	require.NoError(t, err)
	require.Zero(t, numDeleted)

	addAction("1")
	addAction("2")
	assertIntents("1", "2")

	numDeleted, err = db.DeleteActions(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 2, numDeleted)
	assertIntents()

	// New actions can still be added and are listed as usual.
	clock.SetTime(testTime2)
	addAction("3")
	addAction("4")
	assertIntents("3", "4")

	// Deleting again only removes the actions that are left.
	numDeleted, err = db.DeleteActions(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 2, numDeleted)
	assertIntents()
}
