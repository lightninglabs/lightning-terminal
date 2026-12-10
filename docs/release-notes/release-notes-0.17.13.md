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

* [Add a way to delete firewall
  actions](https://github.com/lightninglabs/lightning-terminal/pull/1484):
  Added the `litcli actions delete` subcommand and the corresponding
  `DeleteActions` RPC to permanently delete the firewall actions that match
  the given filters. The filters are the same as the ones of `litcli
  actions`. Actions that were performed under an Autopilot session are never
  deleted, since the rules of an Autopilot session, such as the rate-limit
  rule, are enforced based on them.

### Technical and Architectural Updates

## RPC Updates

* Added the `DeleteActions` RPC to the `Firewall` service.

## Integrated Binary Updates

### LND

### Loop

### Pool

### Faraday

### Taproot Assets

# Contributors (Alphabetical Order)

* Cyberguru1
