package reconcile

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestParseSubsystems tests the parsing of the subsystem names.
func TestParseSubsystems(t *testing.T) {
	t.Parallel()

	subsystems, err := ParseSubsystems(nil)
	require.NoError(t, err)
	require.Equal(t, AllSubsystems, subsystems)

	subsystems, err = ParseSubsystems([]string{
		"firewall", " Sessions ", "firewall",
	})
	require.NoError(t, err)
	require.Equal(t, []string{
		SubsystemSessions, SubsystemFirewall,
	}, subsystems)

	_, err = ParseSubsystems([]string{"accounts", "loop"})
	require.ErrorContains(t, err, `unknown subsystem "loop"`)
}
