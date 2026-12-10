package main

import (
	"flag"
	"testing"

	"github.com/lightninglabs/lightning-terminal/litrpc"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli"
)

// newDeleteActionsContext returns a cli.Context for the delete actions
// command with the given command line arguments parsed into its flags.
func newDeleteActionsContext(t *testing.T, args ...string) *cli.Context {
	t.Helper()

	set := flag.NewFlagSet(deleteActionsCommand.Name, flag.ContinueOnError)
	for _, f := range deleteActionsCommand.Flags {
		f.Apply(set)
	}
	require.NoError(t, set.Parse(args))

	return cli.NewContext(nil, set, nil)
}

// TestParseDeleteActionsRequest tests that the flags of the delete actions
// command are correctly mapped to a DeleteActionsRequest.
func TestParseDeleteActionsRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		args        []string
		expected    *litrpc.DeleteActionsRequest
		errContains string
	}{
		{
			name:     "no flags",
			expected: &litrpc.DeleteActionsRequest{},
		},
		{
			name: "all filters",
			args: []string{
				"--feature=autofees",
				"--actor=user",
				"--method=/lnrpc.Lightning/GetInfo",
				"--session_id=00010203",
				"--group_id=04050607",
				"--start_timestamp=100",
				"--end_timestamp=200",
				"--state=error",
			},
			expected: &litrpc.DeleteActionsRequest{
				FeatureName:    "autofees",
				ActorName:      "user",
				MethodName:     "/lnrpc.Lightning/GetInfo",
				SessionId:      []byte{0, 1, 2, 3},
				GroupId:        []byte{4, 5, 6, 7},
				StartTimestamp: 100,
				EndTimestamp:   200,
				State:          litrpc.ActionState_STATE_ERROR,
			},
		},
		{
			name: "pending state",
			args: []string{"--state=pending"},
			expected: &litrpc.DeleteActionsRequest{
				State: litrpc.ActionState_STATE_PENDING,
			},
		},
		{
			name:        "invalid state",
			args:        []string{"--state=unknown"},
			errContains: "unknown action state",
		},
		{
			name:        "invalid session ID",
			args:        []string{"--session_id=xyz"},
			errContains: "invalid session_id",
		},
		{
			name:        "invalid group ID",
			args:        []string{"--group_id=xyz"},
			errContains: "invalid group_id",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ctx := newDeleteActionsContext(t, test.args...)
			req, err := parseDeleteActionsRequest(ctx)
			if test.errContains != "" {
				require.ErrorContains(t, err, test.errContains)
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.expected, req)
		})
	}
}

// TestDeleteActionsPrompt tests that a stronger warning is shown when no
// filters are set.
func TestDeleteActionsPrompt(t *testing.T) {
	t.Parallel()

	ctx := newDeleteActionsContext(t)
	require.Zero(t, ctx.NumFlags())
	require.Contains(t, deleteActionsPrompt(true), "No filters were set")

	ctx = newDeleteActionsContext(t, "--method=GetInfo")
	require.NotZero(t, ctx.NumFlags())
	require.NotContains(
		t, deleteActionsPrompt(false), "No filters were set",
	)
}
