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

* [Only report lnd's `SERVER_ACTIVE` state once litd is
  ready](https://github.com/lightninglabs/lightning-terminal/pull/1492):
  When lnd's `State` service is called through litd, the `SERVER_ACTIVE`
  state of `SubscribeState` is now only sent once litd is ready to proxy calls
  to lnd, and `GetState` reports `RPC_ACTIVE` until then. Previously, tools
  like `lndinit wait-ready` could return before litd allowed calls to lnd.

### Functional Changes/Additions

### Technical and Architectural Updates

## Integrated Binary Updates

### LND

### Loop

### Pool

### Faraday

### Taproot Assets

# Contributors (Alphabetical Order)

* Cyberguru1
