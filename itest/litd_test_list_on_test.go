//go:build itest

package itest

var allTestCases = []*testCase{
	{
		name: "terminal integrated mode",
		test: testModeIntegrated,
	},
	{
		name: "terminal remote mode",
		test: testModeRemote,
	},
	{
		name: "terminal stateless init mode",
		test: testStatelessInitMode,
	},
	{
		name: "terminal firewall rules",
		test: testFirewallRules,
	},
	{
		name: "terminal request logger disable",
		test: testRequestLoggerDisable,
	},
	{
		name: "terminal large http header",
		test: testLargeHttpHeader,
	},
	{
		name: "kvdb to sql migration",
		test: testKvdbSQLMigration,
	},
	{
		name: "terminal super macaroon on startup",
		test: testSuperMacaroonOnStartup,
	},
	{
		name: "terminal lnc concurrent non-lnd calls",
		test: testLNCConcurrentNonLNDCalls,
	},
	{
		name: "terminal subscribe state server active",
		test: testSubscribeStateServerActive,
	},
	{
		name: "faraday forwarding ability",
		test: testFaradayForwardingAbility,
	},
	{
		name: "terminal tapd startup stall",
		test: testTapdStartupStall,
	},
}
