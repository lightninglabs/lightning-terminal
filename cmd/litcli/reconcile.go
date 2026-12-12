package main

import (
	"fmt"
	"strings"

	"github.com/lightninglabs/lightning-terminal/litrpc"
	"github.com/urfave/cli"
)

// reconcileSubsystems lists the subsystems that can be passed to the
// reconcile command.
var reconcileSubsystems = []string{
	"accounts", "sessions", "macaroons", "firewall",
}

var reconcileCommand = cli.Command{
	Name:     "reconcile",
	Category: "LiT",
	Usage: "Check litd's state against lnd and optionally repair it " +
		"(SQL backends only)",
	Description: "Checks litd's state against the state of the " +
		"connected lnd node and reports the state that is out of " +
		"sync, for example after lnd's macaroon database was reset " +
		"or lnd was restored from a backup. By default, nothing is " +
		"changed. With --apply, the findings that can be repaired " +
		"safely are repaired: active sessions whose macaroon root " +
		"key no longer exists in lnd are revoked, the root keys of " +
		"revoked and expired sessions are deleted in lnd, and " +
		"firewall actions that were left pending by a previous " +
		"litd run are marked as errored. All other findings are " +
		"only reported. Only the sqlite and postgres database " +
		"backends are supported.",
	Action: reconcileState,
	Flags: []cli.Flag{
		cli.StringSliceFlag{
			Name: "subsystem",
			Usage: "Only check, and repair, the given subsystem. " +
				"Can be set multiple times. Options " +
				"include: '" + strings.Join(
				reconcileSubsystems, "', '",
			) + "'. All subsystems are checked if not set.",
		},
		cli.BoolFlag{
			Name: "apply",
			Usage: "Repair the findings that can be repaired " +
				"safely, instead of only reporting them.",
		},
		cli.BoolFlag{
			Name:  "force",
			Usage: "Skip the confirmation prompt of --apply.",
		},
	},
}

func reconcileState(cli *cli.Context) error {
	ctx := getContext()

	req, err := parseReconcileRequest(cli)
	if err != nil {
		return err
	}

	if req.Apply && !cli.Bool("force") {
		fmt.Println(reconcilePrompt(req.Subsystems))
		if !promptForConfirmation("Confirm (yes/no): ") {
			return fmt.Errorf("reconcile cancelled")
		}
	}

	clientConn, cleanup, err := connectClient(cli, false)
	if err != nil {
		return err
	}
	defer cleanup()
	client := litrpc.NewProxyClient(clientConn)

	resp, err := client.Reconcile(ctx, req)
	if err != nil {
		return err
	}

	printRespJSON(resp)

	return nil
}

// parseReconcileRequest builds a ReconcileRequest from the flags of the
// reconcile command.
func parseReconcileRequest(cli *cli.Context) (*litrpc.ReconcileRequest,
	error) {

	var subsystems []string
	for _, s := range cli.StringSlice("subsystem") {
		// Also allow comma separated lists.
		for _, name := range strings.Split(s, ",") {
			name = strings.ToLower(strings.TrimSpace(name))
			if name == "" {
				continue
			}

			if !isReconcileSubsystem(name) {
				return nil, fmt.Errorf("unknown subsystem "+
					"%q, options include: %s", name,
					strings.Join(reconcileSubsystems, ", "))
			}

			subsystems = append(subsystems, name)
		}
	}

	return &litrpc.ReconcileRequest{
		Subsystems: subsystems,
		Apply:      cli.Bool("apply"),
	}, nil
}

// isReconcileSubsystem returns true if the given name is a known subsystem.
func isReconcileSubsystem(name string) bool {
	for _, s := range reconcileSubsystems {
		if s == name {
			return true
		}
	}

	return false
}

// reconcilePrompt returns the warning that is shown before the findings are
// repaired.
func reconcilePrompt(subsystems []string) string {
	scope := "all subsystems"
	if len(subsystems) > 0 {
		scope = "the " + strings.Join(subsystems, ", ") + " " +
			"subsystem(s)"
	}

	return fmt.Sprintf("This will repair the out of sync state of %s. "+
		"Sessions whose macaroon root key no longer exists in lnd "+
		"are revoked and the root keys of revoked and expired "+
		"sessions are deleted in lnd. This can not be undone. Run "+
		"the command without --apply first to see what would be "+
		"changed.", scope)
}
