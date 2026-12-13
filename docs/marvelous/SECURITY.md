# Read-only security design

**PRIVATE · HomeLab · M2.1 review · 2026-12-12 UTC**

The boundary covers the physical TL-SG108E and its persistent configuration, counters and forwarding behaviour. Login necessarily creates transient session state. The collector may perform authentication and verified reads only. Controller adoption changes UniFi records and is a separate, later decision. M1 authorizes neither operation on real equipment.

## Why control settings are insufficient

The following findings apply to [the audited revision](ARCHITECTURE.md).

| Existing mechanism | Consequence |
|---|---|
| [Control](../../internal/config/config.go) and [controlScope](../../cmd/disunified/main.go) | Unset means all supported ports or outlets. Explicit `"off"` disables that scope. A non-empty write scope on a device without the corresponding controller leads to an error in service wiring. Legacy per-feature keys are ignored. There is no global read-only switch. |
| [runOne](../../cmd/disunified/main.go) | Address, clock and syslog interfaces are wired separately. Device-wide flags including reboot, hostname, IGMP, NTP, SSH keys and SNMP are enabled. `allow_initial_changes` relaxes the first-push hold. `no_seed` only skips seeding. Neither enforces read-only behaviour. |
| [deviceAs, applyPending, reconcile](../../internal/informloop/loop.go) | Interface discovery also inspects the collector. Without port and outlet controllers the loop still attempts address, NUT, syslog, clock, device settings and key installation where available. Command effects such as locate, port recovery or reboot have separate paths. Restart and failed informs can trigger reconciliation. |
| [Session](../../internal/device/session.go) and [REST provisioning](../../cmd/disunified/main.go) | A config can be marked followed, a firmware upgrade emulated or settings echoed without the device changing. Optional REST calls can write names and overrides in UniFi. Neither an acknowledgement nor an editable control indicates TP-Link support. |

## Enforced in M2.1

The unregistered [driver](../../internal/drivers/tplink-easy-smart) can be opened directly for trusted loopback mocks only. Supply only generated test credentials. A loopback address does not authenticate the process listening there. Never point it at a forwarder. The driver neither reads credential files nor launches children. Its device exposes only the four methods below and advertises no optional capabilities.

| Allowed request | Exact payload and session rule |
|---|---|
| POST `/logon.cgi` | Only the canonical URL-encoded configured username and password with `logon=Login`. No cookie. |
| GET `/SystemInfoRpm.htm` | Empty body, current session cookie only. Check identity before ports. |
| GET `/PortSettingRpm.htm` | Empty body, current session cookie only. |

The send boundary compares the method, complete URL value and body to the fixed policy before constructing a new HTTP request. The configured scheme, literal loopback address and port must match. No hostname resolution, arbitrary headers, URL credentials, path aliases, queries (even a bare question mark), redirects, proxy selection or compression. One RoundTrip per request. Normal TLS verification applies. Statistics, logout and every other path remain blocked.

The poll budget is 15 seconds including waiting and retries. Each request gets up to 3 seconds, headers up to 32 KiB and body up to 256 KiB. Close cancels work, waits for the poll, drops local references to credentials and session, and closes idle connections. Go does not guarantee memory zeroization. No persistence or logging. Errors expose categories only.

A single in-memory cookie slot accepts only a host-only `H_P_SSID` at root scope with an exact synthetic login marker. The first complete authenticated poll validates the result. Reject insecure use of Secure cookies, ambiguous headers and unsolicited cookie replacement. Honor known expiry with a three-second margin and reject Max-Age above one day as a local mock limit. No assumed lifetime. A read-side 401 or exact synthetic expiry page permits one reauthentication and full restart. Login rejection, 403, malformed responses and a second expiry end the poll. These thresholds and signals need review against [local evidence](HARDWARE-VALIDATION.md).

## Required controls for M2 through M5

1. **Restrict the method set.** Only expose `Start`, `Collect`, `Close` and `Capabilities` on the concrete device returned by `Open`. Use a private client field and no promoted methods. Do not implement even no-op `ApplyPorts`, `ApplyDevice` or `EnsureVLANs`. No planners, delegated devices or optional control features. Verify the returned dynamic type by reflection against that allowlist and test negative type assertions against [model.go](../../internal/devicemodel/model.go) and [lanes.go](../../internal/devicemodel/lanes.go).
2. **Limit requests independently.** Use a private operation table bound to one configured origin and a checking transport at the final send boundary. Permit exactly the login form and the confirmed read paths in [compatibility](COMPATIBILITY.md). Forbid queries, extra form fields, arbitrary methods, path variations, redirects, proxies, URL credentials, untrusted destination changes and requests derived from controller input. A GET can write configuration on this platform. Do not include setters, reset, cable diagnostics, flash operations, downloads, VLAN pages or a generic CGI function. Drop cookies locally on close. Evaluate logout separately only if session contention requires it and evidence shows it affects only the caller.
3. **Isolate service wiring.** While collection-only, reject service mode independently of model and control flags. In a future authorized monitoring deployment set `control.ports` and `control.outlets` to `"off"`, `control.no_seed` true and `control.allow_initial_changes` false. Exclude children, fan control, lane switches, NUT, REST API URL and API credentials, including inherited defaults. No write permission can be enabled by editing YAML. Reject incompatible requested modes. Upstream defaults for other drivers stay unchanged.
4. **Test both boundaries.** Replay saved and pending pushes, first adoption, force provisioning, reconcile after restart or failed POST, controller commands, changed control scopes and repeated polls. Assert no unsupported interface, no attempted forbidden request, no REST operation and no write after a retry. A blocked attempt fails the test too. Assert the exact allowed trace, including body shape and lack of query, without logging credentials. Run these checks on every upstream rebase.

The negative interface checks must cover `Controller`, `DeviceController`, `VLANController`, `AddressController`, `ManagementIPv6Controller`, `ClockController`, `SyslogController`, `FanModeController`, `SSHKeyInstaller`, `Locator`, `Rebooter`, `PortCycler`, `PortRecoverer`, `OutletController`, `OutletCycler`, `LaneProvider` and `LaneVLANController`. Review new interfaces before dependency or upstream updates. Optional active management would require separate authorization and a distinct concrete implementation.

## Transport, secrets and failure policy

- **Transport risk.** The reference uses plaintext HTTP, including the login form and reusable session cookie. Verify target HTTPS availability separately. Enforce certificate validation where available, with no silent downgrade. If only HTTP is available, require an explicit risk decision and isolated management access before any deployment. Use least privilege if the firmware offers a read-only account. Its existence is unknown. A read-only client cannot limit the rights of stolen admin credentials.
- **Network isolation.** Restrict egress to the approved management origin and, in M4 only, the approved inform destination. Use a fixed verified address or validate resolution at dial time. Do not follow an unapproved inform URI supplied by adoption or restored state. Keep the bootstrap exchange on a trusted segment. No inbound service, host socket, packet interception or published container ports. Use one process per identity. Test mocks on loopback only.
- **Credentials.** M1 stores none. Later, supply credentials in memory from an approved runtime secret provider. Upstream supports `username_env` and `password_env`, but Compose environment values may be inspectable and an env file persists them. Do not put credentials in the Compose file, config, image, command line, repository, fixtures, error text or logs. For TrueNAS, evaluate read-only ephemeral secret mounts and generic file input support before deployment. The existing config loader does not implement such file input. The distroless image has no shell wrapper to assume.
- **Session.** One memory-only cookie jar per switch. Serialize login and polling. Bound responses and the full operation, respect cancellation and refresh before observed expiry. On a confirmed expired session clear cookies, authenticate once and restart the entire sample once within budget. A second failure ends the poll. Treat explicit credential rejection or lockout as non-retryable inside the poll. Prevent unattended retries from causing lockout, including the command's outer startup retry. Require a cooldown or operator reset for persistent denial before service mode.
- **Failure reporting.** Distinguish timeout, transport failure, bad credentials, session eviction, malformed page, unsupported firmware, changed identity and missing optional statistics. Log only operation name, category and counts. Never include request or response bodies, headers, raw URLs, site identifiers or unfiltered HTTP errors. Test redaction of stdout, stderr, state and logs. Preserve optional counter absence on error. Discard any sample with uncertain identity or link state. Resume only on a fresh validated snapshot.

## Identity and the persistence conflict

Upstream derives the device identity from the observed MAC and normally a MAC-derived serial. Preserve a stable logical name. Bind it to the verified hardware identity and detect a replacement before resuming. Never reuse one adoption across devices or run two replicas. A stable MAC alone cannot recover an adopted session.

[Store.Save](../../internal/device/state.go) writes `state/<name>/device.json` beneath `state_dir` atomically with mode 0600. It contains the adoption key, inform URL, adoption and crypto state, applied and pending configuration, and possibly other secrets. The [recorder](../../internal/informloop/recorder.go) and payload redaction reduce log exposure. They do not sanitize the state file. Reply log `max_size: "off"` removes the size cap. It does not disable recording. Treat even redacted diagnostics and one-shot output as private inventory.

**Decision required before M4.** Under the current prohibition on storing credentials, keys and tokens, do not persist upstream adoption state or perform a live adoption. M2 and M3 can exercise identity with scrubbed fixtures and collection-only runs. For restart-safe adoption, seek a separate decision on externally protected key custody and minimal sanitized state. If permitted later, isolate state per identity, restrict permissions to the nonroot process, encrypt storage and backups, minimize logging and test restore and key rotation offline. A standard persistent volume alone does not meet the prohibition. If no approved key custody is possible, stop at collection.

The [device checklist](../adding-a-device.md) reports deletion of the previous UniFi client record, fixed-IP reservation and DNS name during adoption. Confirm the target Network version, independent management reachability and a recovery plan for those records first. Stopping the bridge does not undo controller changes. No change to a switch address, port or VLAN is part of this plan.

## Evidence handling and release

Only use authorized scrubbed captures. Strip credentials, cookies, tokens, private addresses, serials, MACs, names, descriptions, topology and embedded script values before retention. Exclude login request bodies. Keep the structural evidence needed by parsers. Require a second scrub to be idempotent, manual review and `scripts/check-site-info.sh --staged`. No raw traces or support bundles in Git. Respect the [license discrepancy](COMPATIBILITY.md). A private plan grants no publication, issue, PR, push, merge, deployment or device access permission.
