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

### Technical and Architectural Updates

* [Building `litd` from source requires a newer
  NodeJS](https://github.com/lightninglabs/lightning-terminal/pull/1483):
  The web UI's dependencies were updated, and the new versions of its test
  and lint tools don't install on older NodeJS releases. Use NodeJS 22 (22.13
  or newer) or NodeJS 24, otherwise `yarn install` fails. The Docker image
  builds already use a supported version.

## RPC Updates

## Integrated Binary Updates

### LND

### Loop

### Pool

### Faraday

### Taproot Assets

# Contributors (Alphabetical Order)

* Jamal James
