# Release Notes

- [Lightning Terminal](#lightning-terminal)
    - [Bug Fixes](#bug-fixes)
    - [Functional Changes/Additions](#functional-changesadditions)
    - [Technical and Architectural Updates](#technical-and-architectural-updates)
- [Integrated Binary Updates](#integrated-binary-updates)
    - [LND](#lnd)
    - [Loop](#loop)
    - [Pool](#pool)
    - [Faraday](#faraday)
    - [Taproot Assets](#taproot-assets)
- [Contributors](#contributors-alphabetical-order)

## Lightning Terminal

### Bug Fixes

### Functional Changes/Additions

* [Add a way to reconcile litd's state with
  lnd](https://github.com/lightninglabs/lightning-terminal/pull/1497):
  Added the `litcli reconcile` command and the corresponding `Reconcile` RPC
  to find litd state that is out of sync with the connected lnd node, for
  example after lnd's macaroon database was reset or lnd was restored from a
  backup. By default the command only reports what it found. With `--apply`,
  the findings that can be repaired safely are repaired: active sessions whose
  macaroon root key no longer exists in lnd are revoked, the macaroon root
  keys of revoked and expired sessions are deleted in lnd, and firewall
  actions that were left pending by a previous litd run are marked as
  errored. The `--subsystem` flag limits the checks and repairs to the given
  subsystems (`accounts`, `sessions`, `macaroons` and `firewall`). This is
  only supported for the `sqlite` and `postgres` database backends.

### Technical and Architectural Updates

## RPC Updates

* Added the `Reconcile` RPC to the `Proxy` service.

## Integrated Binary Updates

### LND

### Loop

### Pool

### Faraday

### Taproot Assets

# Contributors (Alphabetical Order)

* Cyberguru1
