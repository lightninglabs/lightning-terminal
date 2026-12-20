package terminal

import (
	"math"
	"testing"
	"time"

	"github.com/lightningnetwork/lnd/sqldb/v2"
	"github.com/stretchr/testify/require"
)

func TestParseSessionExpiryTimestamp(t *testing.T) {
	t.Parallel()

	maxUnix := uint64(sqldb.MaxValidSQLTime.Unix())
	future := uint64(time.Now().Add(time.Hour).Unix())
	past := uint64(time.Now().Add(-time.Hour).Unix())

	cases := []struct {
		name    string
		seconds uint64
		wantErr string
	}{
		{
			name:    "maximum supported expiry",
			seconds: maxUnix,
		},
		{
			name:    "maximum plus one",
			seconds: maxUnix + 1,
			wantErr: "beyond the maximum supported time",
		},
		{
			name:    "math max int64",
			seconds: uint64(math.MaxInt64),
			wantErr: "beyond the maximum supported time",
		},
		{
			name:    "math max uint64",
			seconds: math.MaxUint64,
			wantErr: "beyond the maximum supported time",
		},
		{
			name:    "expired timestamp",
			seconds: past,
			wantErr: "expiry must be in the future",
		},
		{
			name:    "ordinary valid timestamp",
			seconds: future,
		},
		{
			name: "int64 overflow past without uint64 max",
			seconds: uint64(math.MaxInt64) -
				62135596800 + 1,
			wantErr: "beyond the maximum supported time",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseSessionExpiryTimestamp(tc.seconds)
			if tc.wantErr != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.wantErr)

				return
			}

			require.NoError(t, err)
			require.Equal(t, int64(tc.seconds), got.Unix())
		})
	}
}