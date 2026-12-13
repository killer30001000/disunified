# Hardware, protocol and UniFi compatibility

**PRIVATE · HomeLab · M2.1 review · 2026-12-12 UTC**

**M2.3b review · 2026-12-13.** See the [session and syntax matrix](SESSION-EVIDENCE.md#compatibility-matrix).
The owner reported `username`, `password`, `logon` in the empty form.
No explicit `enctype` was found. The synthetic encoder sorts `logon`
first. The actual request order and encoding remain unverified.
In the second window the owner matched System Info after sign-in,
the `var info_ds = {` and `};` boundaries and the two public identity
members. Both literal strings match the replay constants exactly.
The loopback collector uses the synthetic page parsers. The separate
M2.3a replay accepts isolated declarations only. Agreement with a display
or a form cannot validate the wire protocol. Keep firmware access disabled.

**M2.2 update · 2026-12-13.** The owner confirmed the login form and successful manual sign-in. System Info contains all seven M1 `info_ds` fields as singleton string arrays. The initial port read has six ten-integer arrays for eight UI rows. Both structures conflict with M2.1. Code 1 matched Enabled in `state` and Auto in `spd_cfg`. The owner matched `spd_act` codes 0, 5 and 6 to Link Down, 100MF and 1000MF in the mapped slots. See the [hardware evidence matrix](HARDWARE-EVIDENCE.md#compatibility-matrix) for the limits of these findings. Statistics remain unverified. Four packet categories in the family guide cannot establish the reference pair layout or the synthetic 16 slots.

**Evidence levels.** “Source” means code or packaging inspected at the versions below. “Reference” describes behaviour reported by tplink-tool. “Target” is the requested hardware. No target firmware, controller database, packet, device page or app screen was observed in M1. Recommendations require confirmation through [the test plan](ROADMAP.md).

## Version and license record

| Component | Evidence and consequence |
|---|---|
| disunified | [041a5e4c04d46dd619b54e3f6c9d1d9955f0620f](https://github.com/TechBlueprints/disunified/commit/041a5e4c04d46dd619b54e3f6c9d1d9955f0620f), [MIT](../../LICENSE), copyright 2026 Clint Goudie-Nice (TechBlueprints). Retain copyright and permission notice in copies or substantial portions. Preserve [NOTICE](../../NOTICE) and third-party credits. Contributions follow upstream MIT terms. |
| unifi-emu | [v0.5.5](https://github.com/jamesbraid/unifi-emu/tree/v0.5.5), MIT, James Braid. disunified uses its inform package and catalogue and maintains a fork of session and table code. Independent project, unaffiliated with Ubiquiti. |
| tplink-tool | [PyPI 0.2.1](https://pypi.org/project/tplink-tool/0.2.1/) source archive `tplink_tool-0.2.1.tar.gz`, SHA-256 `4f42a48695886c77498dce412852738b81610b23de4b2574f9d95318d3a349e5`, matched [PyPI metadata](https://pypi.org/pypi/tplink-tool/0.2.1/json). Inspected statically. PyPI, `pyproject.toml` and `PKG-INFO` declare MIT. The packaged `LICENSE` contains GPL v3 and the README explicitly names GPL v3. Licensing is unresolved. |
| Target | The owner visually confirmed TL-SG108E(UN) V6.0 and eight RJ45 ports. TP-Link specifies Gigabit copper without PoE. The owner read `1.0.0 Build 20250710 Rel.71093` in the German System Info view. The approved observations used HTTP and administrator access. The build differs from the M1 reference. See the [manual access conditions](SECURITY.md#m22-manual-observation-exceptions) and [protocol evidence](HARDWARE-EVIDENCE.md). |
| Reference hardware | README lists TL-SG108E v6.0 with firmware `1.0.0 Build 20230218 Rel.50633` using cookie sessions. It does not establish a match for the target region or installed build. The README also reports broken cable diagnostics on this build. Exclude diagnostics. |
| Other families | The reference's TL-SG1016DE v2.0 uses client-IP sessions and different page structures. No fallback to this protocol. The driver name must not imply coverage of other models, revisions or PoE variants. |

**License decision.** Use the Python package for research only. Write an independent Go implementation from documented observations and authorized, scrubbed captures. Do not copy, translate, vendor or redistribute its code, tests, sample pages or documentation. No runtime or build dependency on Python for polling. Require rights clarification before any proposed reuse. Review provenance and distribution rights of new fixtures before publication. No firmware extraction.

## Reference protocol inventory

Sources are the archive's README and `src/tplink_tool/__init__.py`, especially `Switch`, `make_switch`, `_extract_var`, `PortSpeed` and the read methods below. Paths are candidates taken from this source, **not an authorization to contact a switch**. The SDK reads a frameset web UI over HTTP port 80. The relevant pages embed JavaScript data literals rather than providing a documented JSON API.

| Reference operation | Method and path | Evidence to validate before enabling |
|---|---|---|
| `Switch.login` | `POST /logon.cgi` | Form fields `username`, `password`, `logon=Login`. Verify recognized success/error markup and session cookie, then an authenticated system page. Never save the form or cookie value. |
| `get_system_info` | `GET /SystemInfoRpm.htm` | `info_ds` arrays with first entries `hardwareStr`, `firmwareStr`, `descriStr`, `macStr`, `ipStr`, `netmaskStr`, `gatewayStr`. Validate format, hardware and identity before accepting port data. |
| `get_port_settings` | `GET /PortSettingRpm.htm` | `max_port_num` and `all_info` arrays `state`, `spd_cfg`, `spd_act`, `fc_cfg`, `fc_act`, `trunk_info`. Index zero represents physical port 1 in the SDK. Verify lengths, padding and state semantics. |
| `get_port_statistics` | `GET /PortStatisticsRpm.htm` | `max_port_num`, `all_info.pkts`. SDK assumes TX then RX packet pairs per port and warns that layout varies with firmware. Optional until verified. |
| `logout` | `GET /Logout.htm` | Session teardown in the reference. Excluded from the initial request set pending confirmation of scope. |

The initial driver allowlist is limited to the first three operations plus statistics only for a proven schema. No query parameters. The reference also performs **configuration writes with GET** and some with POST. README reports automatic saving on the SG108E. HTTP verb filtering alone cannot enforce read-only use. See [security controls](SECURITY.md).

### Session evidence

The README reports `H_P_SSID` with a 600-second lifetime. The SDK refreshes after 550 seconds. `Switch.login` checks `errType` and can probe a system page if the cookie is absent. The factory checks `logonInfo` or the cookie. On reads the SDK detects login markup containing `logon.cgi` and `errType` even with HTTP 200, then retries once. These are distinct heuristics. Neither the exact TTL nor these indicators are guaranteed for the target.

Require a verified authentication contract and a matching identity page.
Until expiry can be distinguished from denial, stop without retry or
renewal. Do not infer success from status 200, fall back to IP authentication,
assume ten minutes or accept arbitrary HTML. Resolve session contention
before operational use without displacing an administrator to test it.

### Interpreting ports and statistics

| SDK speed value | Meaning in the reference |
|---|---|
| 1 | Automatic configuration |
| 2 / 3 | 10 Mb/s half / full duplex |
| 4 / 5 | 100 Mb/s half / full duplex |
| 6 | 1000 Mb/s full duplex |

The [supplementary UI labels](HARDWARE-EVIDENCE.md#supplementary-ui-labels) agree with the M1 speed table at indices 1–6. Only configured mode 1 and actual modes 0, 5 and 6 were matched on the unit. The blank label at index 7 has no verified meaning. A standalone LAG label list shares a name with the nested numeric field `all_info.trunk_info`. It cannot establish port membership.

The SDK maps unrecognized codes including 0 to no speed. It treats `state` as enabled. Its formatted UP/DOWN text alone is insufficient proof of physical carrier. Confirm an enabled idle port, an active port and any available disabled-port observation against the device UI without changing port settings. Only a proven no-link encoding can map to down. Compare both configured and negotiated values. Enumeration of possible settings alone does not establish supported speeds on each port.

The SDK's mocked tests use padded arrays and synthetic packet pairs. They cannot establish real offsets. Do not copy its defaults of eight ports or zero for missing counters. Require evidence for each physical index, any trailing padding, counter width, direction, unit and wrap/reset behaviour. Compare passive consecutive samples with the UI. Do not reset counters or generate network changes. When a counter decreases discard the interval for rate calculations. Missing measurements remain unavailable. Packet counts cannot establish byte volume, throughput, packet loss or error rates.

### VLAN discovery deferred to M5

The following read surfaces are documented by the same `Switch` source. All are excluded from M2–M4.

| Page | Reference interpretation |
|---|---|
| `VlanMtuRpm.htm` | `mtu_ds` reports MTU VLAN isolation mode and uplink. This feature is distinct from Ethernet frame MTU. |
| `VlanPortBasicRpm.htm` | `pvlan_ds` holds port-based VLAN state, IDs and membership masks. |
| `Vlan8021QRpm.htm` | `qvlan_ds` holds 802.1Q state, IDs, names and tagged/untagged masks. The SDK maps bit zero to port 1. |
| `Vlan8021QPvidRpm.htm` | `pvid_ds.pvids` supplies per-port PVIDs. Verify separately from untagged egress membership. |

Treat each mode separately. Confirm active mode, mask ordering, overlapping membership and port count before proposing a neutral mapping. No evidence here establishes LLDP, an FDB, an upstream port or client topology. Omit unsupported data.

## UniFi model decision

**No exact match in the audited catalogue.** Checked the binary's `-list-models`, the embedded [model_profiles.json](https://github.com/jamesbraid/unifi-emu/blob/v0.5.5/model_profiles.json) (Network 10.4.57) and the project's [Network 10.6.106 table](../unifi-models.md). Of ten eight-port `usw` entries in the embedded file, only one has no nonzero port PoE capability. It has eight SFP+ slots. These findings do not establish the catalogue installed on the Cloud Gateway Ultra. Public Ubiquiti fingerprint and product documentation checks returned HTTP 403 in this environment.

| Candidate | Source finding | Decision |
|---|---|---|
| `US8`, `USC8` | Eight GE ports. Both carry `poe_caps=7` on all eight entries in this catalogue. This describes the encoded profile, not a physical power budget. | Reject. `Rank` scores count and media, ignores PoE and breaks ties by code, so eight copper ports would select `US8`. |
| `US8P60`, `USC8P60`, `USL8LP`, `USL8LPB`, `USM8P`, `USM8P60`, `USM8P210` | Nonzero PoE capability on at least one port. | Reject. |
| `USL8A` (Aggregation) | Eight SFP+ entries with no PoE bits. `MediaCopper1G` maps to `GE` in the port table. The controller may retain aggregation branding, SFP+ defaults or 10G options. | Only a candidate for offline payload evaluation. Never claim optical or 10G support. No live recommendation. |
| `UDC48X6` (Leaf) | Upstream fallback has 54 ports. | Reject phantom ports even though it can display vendor firmware. |

**Recommendation.** Check the target Network version and authorized profile evidence again before M4. Prefer a supported eight-GE, non-PoE profile that both registries recognize. Never rely on automatic selection or invent a model code. If none exists, keep collection-only mode unless a verified presentation meets every acceptance criterion below. A cosmetic icon change by itself is insufficient.

### M2.1 offline model experiment

A temporary Go test overlay used [stub](../../internal/drivers/stub/stub.go) with a synthetic YAML panel of eight indexed, enabled `1G-T` ports, no links, no speed capabilities and no uplink. It called `SuggestFor`, `DescriptorFor` with UDAPI version `1.0.0`, `FWCapsFor` with empty capabilities, then `NewSession`, `SetCapabilities`, `SetSnapshot` and `BuildPayload`. No store, service loop, POST or controller. The first probe failed by assuming a pending payload already had a port table. The corrected probe checked its absence and used a separate in-memory `State{Adopted:true}` solely to inspect managed JSON.

| Local observation | US8 | USL8A |
|---|---|---|
| Catalogue medium | GE | SFP+ |
| Managed table with stub media | 8 GE | 8 GE |
| Rows with nonzero PoE capability | 8 | 0 |
| Profile uplinks despite unknown uplink | 1 | 1 |
| Rows with speed capabilities | 0 | 0 |
| Rows carrying a zero RX packet count without evidence | 8 | 8 |

Automatic selection returned US8 with score 0. Clearing `PoECaps` and `IsUplink` on a private copy of each descriptor before session creation produced eight GE rows with no nonzero PoE bits and no uplink in both cases. This was an offline experiment only. The profile code and branding persisted. Empty capabilities still produced `fw_caps=1073741827`, connect port 22, CPU 1.5, 128 MiB memory and 17 seconds of uptime after 17 seconds of simulated bridge time. The managed branch also hardcodes platform and kernel metadata. A missing speed bitmap leaves the controller's default choices unresolved.

**Feasibility.** Local port rows are feasible. Neither profile is approved for truthful end-to-end use. Upstream [controller observations](../../CLAUDE.md) indicate UDAPI version matters for speed and media and that PoE and naming can follow the controller profile. No local override proves what a particular Network version stores or displays.

**Plan only.** Check the target catalogue first. If warranted, explore an opt-in presentation policy on copied descriptors and the final merged payload, including provisioned fields. Require explicit suppression of unsupported power, optics, uplinks, management and platform claims. Track availability through snapshot output, rates, tables and health summaries. Compare legacy payload contracts with the policy absent. Repeat the stub experiment across fresh, provisioned and restored states before separately authorized controller testing. Reject any model that restores misleading controls or hardware claims.

### Required wire and app checks before release

1. [descriptor.go](../../internal/device/descriptor.go) copies profile ports, including a default uplink if none is known. [tables.go](../../internal/device/tables.go) can override media but copies profile PoE bits even when `port_poe` is false. Require exactly eight GE ports, no PoE controls or bits, no SFP/10G options and no unsupported uplink. Verify in decoded payload, stored record and app.
2. [caps.go](../../internal/device/caps.go) currently defaults to empty capabilities despite older guidance in the device checklist. Explicit empty capabilities still leave SSH, STA_STAT and LLDP bits in `FWCapsFor`. [session.go](../../internal/device/session.go) also advertises a connect-back port. Suppress unsupported claims through a narrowly scoped, optional presentation policy. Check provisioned values cannot restore them.
3. `sysStats` supplies fixed CPU and memory figures when memory is absent. The session can substitute bridge uptime. Port and uplink tables emit scalar counters, byte rates, inferred STP state and satisfaction even when inputs are missing. Require availability-aware output across all these paths. No synthetic health scores, zero-filled missing counters or stale readings presented as fresh. Compare legacy payloads for regressions.
4. Only the Leaf normally reports vendor firmware, reduced to a numeric wire format. Other models use a catalogue version and can emulate upgrades. Preserve the actual hardware and complete firmware in the collector. Verify an honest, distinguishable presentation of both in UniFi before claiming app coverage. No forced fake version, update action or representation of an emulated upgrade as a real TP-Link change.
5. The app can expose configuration regardless of driver support. Confirm controller behaviour with read-only overrides and unavailable fields. Never describe a stored UniFi preference as switch state. If the controller requires misleading claims, stop at local monitoring.

## M2.3a interpretation of release 71093

The [evidence-derived reconstructed fixtures](../../internal/drivers/tplink-easy-smart/testdata/reconstructed-v6-71093)
exercise a provisional grammar. No authentic response, device poll or
controller display was tested. Only the exact public label pair is accepted
for replay. Other spellings and builds require independent review.

| Input | Mapping in the offline result | Evidence boundary |
|---|---|---|
| System | Seven ordered singleton strings | M2.2 established the shape. [M2.3b](SESSION-EVIDENCE.md#second-window) confirms assignment boundaries and both public identity members. Other member syntax, separators, encoding and optionality remain open. |
| Panel | Six ordered arrays of ten integers, indexes 0–7 become ports 1–8 | Observed shape and row mapping. Remaining slots checked for zero only. |
| state | 1 enabled, 0 disabled | Only 1 observed. Enabled with no carrier is valid. Disabled with carrier is rejected as ambiguous. |
| spd_cfg | 1 Auto or fixed 2–6 | Only Auto observed. No inferred negotiated mode. |
| spd_act | 0 down, 2/3 10 half/full, 4/5 100 half/full, 6 1000 full in Mb/s | Only 0, 5 and 6 matched UI rows. Reject Auto, 7 and unknown codes. |
| fc_cfg and fc_act | Separate Off (0) and On (1) flags | Zero consistent with Off. On comes from labels alone. Independent column assignment remains provisional. |
| trunk_info | Validate nested shape only | No membership or group count. Standalone labels and selState are outside the grammar. |
| Physical maximum | 1000 Mb/s per copper port, no PoE | Manufacturer specification. No capability bitmap inferred. |

UsesStaticLabels marks a row using any unobserved mapping. A clear flag
means its individual codes have UI comparisons, without confirming that
combination or row on a device. US8 still advertises PoE and USL8A uses
SFP+. Descriptor experiments do not establish controller presentation.
No model selection or payload change.
