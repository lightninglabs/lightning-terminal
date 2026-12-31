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

* [Hide the channel initiator in more
  RPCs](https://github.com/lightninglabs/lightning-terminal/pull/1504):
  Without the `ClearChanInitiator` privacy flag, the privacy mapper now also
  randomizes the channel initiator in `PendingChannels` and `ClosedChannels`,
  as it already did in `ListChannels`. Before, the real initiator could be
  read from those calls under the same pseudo channel point.

### Functional Changes/Additions

### Technical and Architectural Updates

## RPC Updates

## Integrated Binary Updates

### LND

### Loop

### Pool

### Faraday

### Taproot Assets

# Contributors (Alphabetical Order)

* Cyberguru1
