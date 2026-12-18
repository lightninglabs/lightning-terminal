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

* [Avoid the integrated tapd startup stall](https://github.com/lightninglabs/lightning-terminal/pull/1371):
  Start tapd before waiting for LND chain sync, since LND's block processing
  can call tapd's aux sweeper during startup. Loop, Pool and Faraday still
  start after chain sync. Require the HTLC interceptor when tapd runs in
  process so forwards cannot bypass its policy checks when no interceptor is
  attached. Bitcoin forwards also fail during these gaps, including indefinitely
  if the interceptor does not reconnect. An explicit `lnd.requireinterceptor=false`
  is overridden and logged as a warning.

### Functional Changes/Additions

### Technical and Architectural Updates

* [Building `litd` from source requires Go
  1.27.5](https://github.com/lightninglabs/lightning-terminal/pull/1488):
  The Go version that the integrated `lnd` release requires.

* [LiT uses btcd's v2
  modules](https://github.com/lightninglabs/lightning-terminal/pull/1438): The
  updated `lnd`, Loop, Pool, Faraday and Taproot Assets versions use the v2
  modules of btcd, so LiT's Bitcoin types now come from those packages. Go
  projects that import LiT's packages and pass Bitcoin types to them need to
  use the v2 packages as well.

* [Building `litd` from source requires a newer
  NodeJS](https://github.com/lightninglabs/lightning-terminal/pull/1483):
  The web UI's dependencies were updated, and the new versions of its test
  and lint tools don't install on older NodeJS releases. Use NodeJS 22 (22.13
  or newer) or NodeJS 24, otherwise `yarn install` fails. The Docker image
  builds already use a supported version.

## RPC Updates

## Integrated Binary Updates

### LND

* [PR](https://github.com/lightninglabs/lightning-terminal/pull/1488): Bump:
  `lnd@v0.22.0-beta`.

### Loop

* [PR](https://github.com/lightninglabs/lightning-terminal/pull/1488): Bump:
  `loop@v0.36.2-beta`.

### Pool

* [PR](https://github.com/lightninglabs/lightning-terminal/pull/1488): Bump:
  `pool@v0.7.4-beta`.

### Faraday

* [PR](https://github.com/lightninglabs/lightning-terminal/pull/1488): Bump:
  `faraday@v0.2.21-alpha`, `faraday/frdrpc@v1.0.3`.

### Taproot Assets

* [PR](https://github.com/lightninglabs/lightning-terminal/pull/1488): Bump:
  `taproot-assets@v0.9.0`, `taproot-assets/taprpc@v1.4.0`.

# Contributors (Alphabetical Order)

* George Tsagkarelis
* Jamal James
* Slyghtning
* ViktorT-11
