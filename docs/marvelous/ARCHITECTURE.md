# Marvelous UniFi Bridge — architecture

**PRIVATE · HomeLab · M2.1 review · 2026-12-12 UTC**

The first useful deliverable is an independently testable, read-only Go collector for the TL-SG108E(UN) V6.0. **Keep the UniFi service path closed until M4.** The current catalogue has no exact hardware match, and the current payload and state defaults violate parts of the monitoring brief. See [compatibility and evidence](COMPATIBILITY.md), [security](SECURITY.md) and [milestones](ROADMAP.md).

## Scope and evidence

At M1 discovery the [fork](https://github.com/killer30001000/disunified), the local work branch and [upstream main](https://github.com/TechBlueprints/disunified/commit/041a5e4c04d46dd619b54e3f6c9d1d9955f0620f) all resolved to `041a5e4c04d46dd619b54e3f6c9d1d9955f0620f` (commit date 2026-12-05). Both remote HEADs pointed to main. The module remains `github.com/TechBlueprints/disunified`, Go 1.26.0, with `github.com/jamesbraid/unifi-emu` v0.5.5.

Reviewed [project notes](../../CLAUDE.md), [contribution rules](../../CONTRIBUTING.md), [device checklist](../adding-a-device.md), [driver rules](../../internal/drivers/CLAUDE.md), [models](../unifi-models.md) and [feature map](../feature-map.md). No AGENTS.md was present. Source at this revision takes precedence over older examples. Findings below describe that revision. The design and release gates are proposals. The switch, gateway, TrueNAS host and app have not been tested.

## Existing execution path

| Stage | Code and behaviour |
|---|---|
| Configuration | [config.Load](../../internal/config/config.go) reads one controller and named `devices` (legacy `switches`), validates URL/SSH/local transport, resolves credential environment references and defaults the model to `auto`. The command also supports single-device flags and environment defaults. |
| Device lifecycle | [main.go](../../cmd/disunified/main.go) wires each device independently. `runOne` looks up the driver, builds `DriverConfig`, passes generic options such as `state_dir` and `probe`, then calls `openAndStart`. Failed starts close the device. Service retries start at 15 seconds and double up to five minutes. `-collect-once` fails fast or prints the snapshot, layout and suggestion before loading adoption state or informing. |
| Identity and profile | [Driver registry](../../internal/devicemodel/driver.go) → [Snapshot](../../internal/devicemodel/model.go) → [SuggestFor](../../internal/unifimodel/select.go) → [DescriptorFor](../../internal/device/descriptor.go). The command normally takes the MAC from the switch, derives a serial from the MAC and resolves the reported IP. The descriptor copies the model's ports. The collector supplies the live values. |
| Adoption | [Session](../../internal/device/session.go) starts pending with the shared default key and CBC or resumes [stored state](../../internal/device/state.go). The bridge initiates binary POSTs to the configured inform URL (default HTTP on port 8080, path `/inform`). A pending 404 is normal. `set-adopt` can replace key and URI. `setparam` can adopt a new management key while still on the default key and negotiate GCM. The loop considers the device connected on a reply to an inform sent as adopted. |
| Poll and inform | [Loop.Run](../../internal/informloop/loop.go) reconciles stored intent at startup, collects before each inform, encodes through the session and unifi-emu's inform package, processes replies and adjusts cadence. YAML starts at 10 seconds. Default collect timeout is 20 seconds. The controller can change the interval. |
| Provisioning | `setparam` stages `system_cfg` and its version. [unificfg](../../internal/unificfg) parses intent. `applyPending` calls supported operations and `MarkApplied` advances the version. `reconcile` revisits stored intent even after a failed POST. `setstate` tables can be echoed, including merged port data. Controller acknowledgement does not prove a switch accepted anything. |
| Separate REST path | [unifiapi](../../internal/unifiapi) can name devices and ports, seed overrides and perform other controller operations. Config mode enables provisioning when API URL and key are supplied. Disable this path for the MVP. Inform adoption itself changes controller state. |

## Driver precedents

- [arista-eos](../../internal/drivers/arista-eos) separates a command transport, collector, fixture replay and optional writers. Reuse its registration and tests. Its configuration transport is unnecessary.
- [sonic](../../internal/drivers/sonic) collects a database snapshot via SSH or local commands, plans diffs and applies batches. [proxmox](../../internal/drivers/proxmox) maps virtual interfaces to ports. Both illustrate stable port identities and the consequences of implementing optional control interfaces.
- [podman](../../internal/drivers/podman) is a caution. Its port path is read-only, yet `ApplyAddress` and `ApplyDevice` exist. [stub](../../internal/drivers/stub) has no writers and is useful for isolated controller experiments. [apc-backups](../../internal/drivers/apc-backups/nmc.go) demonstrates testing an authenticated web UI, with a different login protocol.
- [breakout](../../internal/drivers/breakout) delegates to a parent. The TP-Link has eight fixed copper ports and needs no children, lanes, shell, local commands, packet capture or extra daemon.

## M2.1 implementation boundary

The [native Go package](../../internal/drivers/tplink-easy-smart) is isolated from the command. Its only project dependency is `devicemodel`. The branch starts at fork main `81d1bfe`, the M1 merge. The implementation uses the [M1 inventory](COMPATIBILITY.md) for field names, request candidates and reference speed codes. The mock protocol is an original test design. No code, tests, fixtures or example values from tplink-tool were used. The existing MIT and NOTICE files are unchanged.

- `driver.go` implements `Driver` directly for the test harness. Only a numeric loopback URL with explicit port and nonempty synthetic user and password is accepted. SSH and every option are rejected. There is no registration or blank import.
- `client.go` and `session.go` enforce the [transport policy](SECURITY.md). `collector.go` serializes the whole sample and pins a normalized unicast MAC even across interrupted startup. Each success returns a fresh snapshot. Failure returns no snapshot.
- `parser.go` matches a closed subset of literal assignments. The synthetic marker, hardware spelling, firmware sentinel, field order, boolean state, literal down marker and strict lengths are test conventions. Only the exact synthetic identity is supported. The manufacturer follows the target model. Hardware revision stays in Model. The eight 1G copper media entries reflect the target specification. Negotiated rates are separate from configuration. No speed capability list, address, health or topology is inferred.
- The standalone statistics parser preserves nullable slots with no semantic assignment. A Go snapshot has no absence flag for its scalar counters. Its unpopulated fields are unavailable. No one-shot JSON, log or inform publishes them. The generic serializer and model selector remain unchanged.

**Registration deferred to M2.3.** Generic YAML checks transport and credentials before driver lookup. It cannot grant collection-only privileges. Both command paths can reach the same driver, inject options and select a misleading profile. No control flag closes all adoption, REST, provisioning or reconciliation paths. Require the restrictions in step 5 below and availability-aware output before registering. The service remains closed until separate M4 approval. The existing command can also emulate a manually specified identity without opening any driver if no transport is supplied. Do not rely on a driver name alone to disable that independent mode.

## Proposed full M2 boundary after validation

`tplink-easy-smart` follows the lower-case vendor/family convention of `arista-eos` and `apc-backups`. It is unused in the registry. Use directory `internal/drivers/tplink-easy-smart`, Go package `tplinkeasysmart`, driver name `tplink-easy-smart`. The family name confers no support for other models.

1. Implement `Driver.Name`, `Describe` and `Open(ctx, DriverConfig)`. Register in `init` with `devicemodel.RegisterDriver` and blank-import from the command. Validate the single web origin and credentials. Reject SSH, local transport, ambiguous targets and unsupported options. Do not dial generic `probe` or persist session data in `state_dir`.
2. Return an unexported concrete device with only `Start`, `Collect`, `Close` and `Capabilities`. Use explicit empty `devicemodel.Capabilities{}`. Keep a private, named client field. No embedding, writer stubs or generic request API. See [the read-only invariant](SECURITY.md).
3. `Start` authenticates and exercises every enabled read. Validate hardware, firmware schema, management MAC, eight unique port indexes and required fields before returning the initial snapshot. `Collect` repeats a serialized, bounded poll. Publish a new immutable snapshot only after validation. Discard the whole sample on identity change, lost authentication or missing mandatory link data. `Close` cancels work, drops cookies and closes idle connections.
4. Keep parsing, session handling and schema selection in the driver. Use Go's HTTP client, cookie jar, context and bounded readers. Extract only captured data literals, never execute page scripts. No Python runtime. Keep UniFi fields out of the driver.
5. Before enabling the blank import in a usable build, add a small, opt-in, vendor-neutral restriction in command wiring for collectors still under evaluation. Permit collection only, reject service startup before inform, state, REST or automatic children. Exercise both flag and YAML paths. A driver registration alone would permit automatic profile selection. If this restriction cannot be included, defer production registration and use the test harness only.

## Data contract proposed for M2

| Observation | Neutral representation and acceptance rule |
|---|---|
| System | `System.Vendor`, `Model` including verified hardware revision, `Version` with the full reported firmware, normalized `MAC`, verified `Addresses` and `Gateway`. Treat the editable description as a label. Do not infer a hostname, serial, region or uptime from it. |
| Front panel | Exactly eight sorted `Port` entries. Stable `Index` 1–8 and deterministic local labels such as `Port 1` when unnamed. `MediaCopper1G`, one lane, copper present even when link is down. Check identity across startup and polls. |
| Link | Map administrative enable to `Enabled`, carrier to `Up`, negotiated rate to `SpeedMbps` and duplex to `FullDuplex` only with evidence. Separate `AutoNeg` and `AdminSpeed`. An enabled empty port must remain down. Unknown carrier fails the sample. Leave `SpeedCaps` nil until the device provides capability evidence. |
| Statistics | Populate `Counters.TxPackets` and `RxPackets` only after confirming units, order and stride. Preserve real zeroes. A verified packet count says nothing about bytes, errors or throughput. Do not extrapolate or sum unknowns. |
| Freshness | `TakenAt` records a successful observation. Track last success, failure category and age separately. An active HTTP session or a running container alone proves no device health. |
| Out of scope | No PoE, guessed uplink, fake neighbours, VLAN membership, STP, optics, CPU, memory, uptime, client counts or fabricated rates. Defer topology to M5. |

**Required compatibility work.** Many neutral fields are Go scalars. A zero value cannot distinguish unavailable from measured zero. Propose optional observation metadata for limited collectors with a nil legacy default. Apply it to one-shot output and, separately, to all inform tables and derived statistics. Only emit measured fields or explicitly mark them unavailable in local output. Preserve existing drivers' JSON and wire contracts with regression tests. If the controller requires fictitious values, keep UniFi mode disabled. [Compatibility](COMPATIBILITY.md) lists the exact paths to test.

## Availability and deployment

The proposed TrueNAS Compose service polls the switch management UI and later sends informs to the gateway. Ordinary Ethernet frames travel directly through the physical switch. No packet forwarding, inline proxy, DNS, DHCP, routing, VLAN service or traffic path depends on the container.

The current loop keeps the previous snapshot on collection error and withholds informs starting at the fifth consecutive failure by default. It resumes after success. UniFi determines when to show Disconnected. For strict monitoring, use the existing loop's `StaleAfter` value of 1 in the opt-in wiring before M4, with tests. This is a proposed code-level setting, not a YAML key. Distinguish stale telemetry, authentication failure, device unreachable, controller unreachable and bridge stopped. Never turn poll failure into eight down links. A container outage stops reporting and may cause a delayed offline indication. It must leave port configuration and forwarding untouched.

Reuse [Containerfile](../../Containerfile) and the shape of [deploy/compose.yaml](../../deploy/compose.yaml). Build a pinned fork image once the driver exists. Run one nonroot replica, read-only configuration at `/etc/disunified/config.yaml`, no published ports, no privileged mode or host networking. Use a one-shot command with no restart loop in M3. Reserve `/var/lib/disunified` for explicitly approved state in M4. [Security](SECURITY.md) explains why simply mounting the upstream volume would violate the current secret rule.

## M2.3 decision · offline collection only

The [replay collector](../../internal/drivers/tplink-easy-smart/replay.go)
takes two isolated declarations in memory. It has no HTTP client, session,
driver interface or automatic fallback. One sequential series pins a
six-byte unicast MAC before checking ports, even across a failed panel.
Only the public profile labels and port results leave the parser.
Description and network fields undergo structural checks only.

The grammar caps each declaration at 4096 bytes. It matches complete,
ordered literal objects with Go regular expressions. The provisional
system syntax uses var, bare keys, double-quoted printable ASCII strings
up to 255 bytes without escapes or angle brackets, and a final semicolon.
These bounds and the exact label spellings are reconstruction choices.
Each port array allows eight unsigned canonical decimal slots of up to
nine digits followed by two literal zeros. Reject any other suffix.
No script extraction, evaluation, extra declarations or UI constructors.

The local observation type keeps missing fields out of JSON. A present
false value survives encoding. Auto omits the configured fixed mode.
Down omits negotiated rate and duplex. Invalid mandatory values reject
the whole observation. Statistics are unavailable and PoE is unsupported.
CPU, memory, uptime, packet counters and rates have no output fields.
The M2.1 offline nullable-slot test still distinguishes numeric zero from
absence. A future verified counter decoder needs per-field presence,
validity, direction and units before adding any statistics to this type.

The command encodes Snapshot directly and the inform layer derives defaults
from scalar zeros. Neither consumes this observation. Keep both contracts
unchanged. Registration remains deferred beyond M2.3. Revisit optional
generic availability metadata only with a tested collection-only gate and
a separate review of every consumer.
