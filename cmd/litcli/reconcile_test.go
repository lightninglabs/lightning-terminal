package main

import (
	"flag"
	"testing"

	"github.com/lightninglabs/lightning-terminal/litrpc"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli"
)

// newReconcileContext returns a cli.Context for the reconcile command with the
// given command line arguments parsed into its flags.
func newReconcileContext(t *testing.T, args ...string) *cli.Context {
	t.Helper()

	set := flag.NewFlagSet(reconcileCommand.Name, flag.ContinueOnError)
	for _, f := range reconcileCommand.Flags {
		f.Apply(set)
	}
	require.NoError(t, set.Parse(args))

	return cli.NewContext(nil, set, nil)
}

// TestParseReconcileRequest tests that the flags of the reconcile command are
// correctly mapped to a ReconcileRequest.
func TestParseReconcileRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		args        []string
		expected    *litrpc.ReconcileRequest
		errContains string
	}{
		{
			name:     "no flags",
			expected: &litrpc.ReconcileRequest{},
		},
		{
			name: "apply",
			args: []string{"--apply"},
			expected: &litrpc.ReconcileRequest{
				Apply: true,
			},
		},
		{
			name: "multiple subsystems",
			args: []string{
				"--subsystem=accounts",
				"--subsystem=Sessions",
				"--apply",
			},
			expected: &litrpc.ReconcileRequest{
				Subsystems: []string{"accounts", "sessions"},
				Apply:      true,
			},
		},
		{
			name: "comma separated subsystems",
			args: []string{"--subsystem=macaroons, firewall"},
			expected: &litrpc.ReconcileRequest{
				Subsystems: []string{"macaroons", "firewall"},
			},
		},
		{
			name:        "unknown subsystem",
			args:        []string{"--subsystem=loop"},
			errContains: `unknown subsystem "loop"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ctx := newReconcileContext(t, test.args...)
			req, err := parseReconcileRequest(ctx)
			if test.errContains != "" {
				require.ErrorContains(t, err, test.errContains)
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.expected, req)
		})
	}
}

// TestReconcilePrompt tests that the confirmation prompt names the selected
// subsystems.
func TestReconcilePrompt(t *testing.T) {
	t.Parallel()

	require.Contains(t, reconcilePrompt(nil), "all subsystems")
	require.Contains(
		t, reconcilePrompt([]string{"sessions", "macaroons"}),
		"the sessions, macaroons subsystem(s)",
	)
}
