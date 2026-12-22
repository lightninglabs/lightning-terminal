package macaroons

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/macaroon.v2"
)

func TestRootKeyIDFromMacaroonEmptyID(t *testing.T) {
	t.Parallel()

	mac, err := macaroon.New([]byte("rootkey"), []byte{}, "lit", macaroon.LatestVersion)
	require.NoError(t, err)

	_, err = RootKeyIDFromMacaroon(mac)
	require.Error(t, err)

	_, err = RootKeyIDFromMacaroon(nil)
	require.Error(t, err)
}
