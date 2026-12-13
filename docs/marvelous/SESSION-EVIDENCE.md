# TL-SG108E(UN) V6.0 session and declaration evidence

**PRIVATE · HomeLab · M2.3b · 2026-12-13 · Both windows closed · Accepted with partial protocol coverage**

The owner confirmed a successful manual sign-in and matched both **exact
public identity literals** in the loaded System Info document to the
M2.3a reconstruction. The declaration boundaries and the syntax of those
two members also agree. The empty form order was observed separately.

Keep firmware authentication and device polling disabled. The M2.3a
offline replay has no HTTP path. The collector reached through the test
driver still parses synthetic pages. Neither path establishes a usable
session contract for release 71093.

## Provenance

| Source | Scope |
|---|---|
| M2.3b owner reports | First window for the empty form. Second window for the matching post-login view, system declaration boundaries and two public array elements. No HTTP trace. |
| [M2.2 owner observations](HARDWARE-EVIDENCE.md) | German UI, displayed build, form declaration, successful identity display, field shapes and the initial port read. Both earlier permissions expired. |
| [Manufacturer sources reviewed in M2.2](HARDWARE-EVIDENCE.md#what-the-sources-establish) | Model specifications and published release. Several revisions share the release. No evidence of HTTP grammar or installed device identity from a release note alone. |
| [M1 reference](COMPATIBILITY.md#reference-protocol-inventory) | A different build, release 50633. Paths, names, lifetime and error indicators are hypotheses. |
| [M2.1 mock and M2.3a replay](../../internal/drivers/tplink-easy-smart) | Independent test inputs. Neither the synthetic pages nor the reconstructed declarations came from the switch. |

## Local conditions

### First window

The owner checked the intended management endpoint and MAC against local
inventory for this unit, confirmed authority to operate the Mac and reported
no known competing administrator session. All identifiers stayed local.
No monitoring account was established. The owner separately accepted
plain HTTP on the existing home network, one manual administrator login
and native UI scripts confined to that origin. The approved scope was
the known start page, one System Info display and, only for missing syntax,
the initial Port Setting view. The limit was 30 minutes from explicit
start, ending earlier on completion or a [stop condition](SESSION-VALIDATION.md).

Both earlier TCP 443 checks timed out before TLS. HTTPS and certificate
trust remain **UNKNOWN**. No new transport check, alternate port, discovery
or TLS bypass. The shared path still exposes credentials, reusable session
material and page integrity to an on-path party. An administrator session
has write privileges. The temporary profile cannot mitigate interception.
See the [security decision](SECURITY.md#m23b-manual-scope-and-authentication-limits).

A fresh Chrome instance used an owner-only directory on a private RAM
volume for its profile, cache and temporary directory. Before navigation,
the dedicated process, profile lock, local state, incognito mode, disabled
sync and extensions, password preferences, start-up mode, initial script
block and absence of remote debugging were checked. The owner confirmed
the exact-origin script exception, disabled screen capture and clipboard
history, and no competing session. The owner requested the start signal.
The owner reported `username`, `password`, `logon` in that order on the
empty form and could not find an explicit `enctype`. No post-login result
was confirmed in this first window.

The window began at 15:33 CET with a deadline of 16:03 CET. **It ended
early at 15:36 CET.** Following an interruption, the dedicated browser
process was no longer running. The window was explicitly closed. No
session was reused and no request was replayed to recover evidence.

The cleanup check found no open profile handles. Normal ejection succeeded.
Both the mount point and the RAM disk device disappeared. No browser
export, credentials, cookies, raw responses or site identifiers were
collected by the assistant. No automated logout, configuration action,
network change or verification traffic. No disruption was reported.
Forwarding continuity, any separate owner notes and server-side session
state could not be verified independently.

### Second window

The owner reconfirmed the unit, locally verified management endpoint,
operator, absence of competing or unidentified administrator sessions
and local safety checks. The owner separately accepted shared-path HTTP,
native scripts at the verified origin and one personal administrator
sign-in, including the risk of displacing an earlier session of their own.
The scope was the known start page, one System Info display and the
initial Port Setting view for syntax only. The start signal was given
at 15:53 CET with a deadline of 16:23 CET.

A separate RAM volume and an independent incognito instance replaced the
first profile. Before the start signal, the dedicated process, profile
lock and local state, cache location, disabled sync, extensions, password
saving and restoration, initial script block and absence of remote
debugging were checked. The owner confirmed the origin-specific exception.
The local checklist contained public comparison criteria only. The
assistant did not inspect the browser contents or operate the switch.

After signing in personally, the owner confirmed that System Info showed
the expected switch with firmware `1.0.0 Build 20250710 Rel.71093`.
The owner then compared the declaration in the already loaded document
without sending any device text. The comparison covered the following
individual fragments. Their presentation here is reconstructed from
public constants and the owner's confirmation.

| Compared item | Exact match in the loaded document | Limit |
|---|---|---|
| Declaration start | `var info_ds = {` | Keyword, variable, assignment and opening brace. Whitespace outside strings was excluded from the comparison. |
| Declaration end | `};` | Closing brace and semicolon. No statement about preceding commas or neighbouring declarations. |
| Firmware member | `firmwareStr:["1.0.0 Build 20250710 Rel.71093"]` | Bare key, colon, square brackets and one double-quoted string. Case, spaces, build and release spelling match. |
| Hardware member | `hardwareStr:["TL-SG108E(UN) V6.0"]` | Same member syntax. Case, region, space, revision prefix and digits match. |

**The second window ended at 15:57 CET** after the comparison. The
dedicated process ended before its deadline. The profile had no open
handles and normal ejection succeeded. The mount point and RAM device
were confirmed absent. No session was transferred, no logout or test
traffic was generated and no configuration action was requested. No
disruption was reported. There was no independent continuity measurement
or confirmation of server-side expiry. Both approvals have expired.

## What remains open

**Login.** M2.2 established the declared POST action `/logon.cgi`.
The new order differs from the synthetic encoder's sort order below.
This comparison does not establish a wire incompatibility. An explicit
encoding attribute was not found by the owner. Its absence is unproven.
The public submit value, actual method, path, submitted fields and order,
Content-Type, status, redirects and response markers remain open.

**Session.** No safely value-free cookie observation was reported. Name,
count, host-only versus domain scope, path, Secure, HttpOnly, SameSite,
session versus persistent storage, declared lifetime and renewal remain
unknown. There is no confirmed denial or natural expiry observation,
including status, returned login form, redirect, error marker or cookie
invalidation. Browser termination cannot establish expiry. No failed login
or forced timeout was requested.

**System Info.** No new method, path, query presence, status, media type
or charset was established. M2.2 identified `info_ds` in the loaded
document with one string per array. The field order was `descriStr`, `macStr`,
`ipStr`, `netmaskStr`, `gatewayStr`, `firmwareStr`, `hardwareStr`.
The [second comparison](#second-window) did not establish the response
envelope, automatic versus menu navigation, byte encoding, syntax of
the other five members, field separators, a trailing comma, adjacent
declarations, escaping or optionality. Do not extrapolate the two public
examples to private fields or infer ASCII-only behaviour.

**Port Setting.** No new syntax was reported. M2.2 established
`max_port_num` of eight, `var`, unquoted keys and bracket arrays in
`all_info`. The order was `state`, `trunk_info`, `spd_cfg`, `spd_act`,
`fc_cfg`, `fc_act`. Each held ten integers ending in two zeros. Exact
assignment boundaries, separators, numeric spelling, trailing commas
and semicolons are open. Statistics remain excluded.

## What the code assumes

The loopback client submits a URL-encoded POST. Its form builder sorts
the keys as `logon`, `password`, `username` and fixes `logon` to `Login`.
It rejects redirects and requires HTTP 200 on success. It does not check
the response media type. The exact synthetic success page and one
nonempty `H_P_SSID` with no Domain and root path are mandatory. The
mock refuses Secure over HTTP and rejects replacement on ordinary reads.
It does not require HttpOnly or a particular SameSite setting. It caps
positive Max-Age at one day and subtracts three seconds from a known
expiry. These are local choices.

The mock treats a login 401, a 403 or the exact synthetic expiry page
at login as denial. A read-side 401 or that page during a read permits
one restart. Status alone cannot establish the cause on this firmware.
The mock pins a parsed unicast identity before ports and only completes
a new session after a valid full sample. The separate replay has no
session code.

The replay matches whole declarations of at most 4096 bytes each.
It expects bare keys, double-quoted printable ASCII values up to 255
bytes without escapes or angle brackets, colon-separated key/value
pairs, comma-separated entries and a final semicolon. For ports it
expects the count immediately before the object, two semicolons and
canonical unsigned decimals of up to nine digits with two literal zero
slots at the end of each array. These bounds are test choices. Matching
one document would not establish optional fields, an escaping algorithm
or general encoding support.

## Compatibility matrix

Grades apply to the unit and the precise claim in each row. VERIFIED
means direct agreement. PARTIALLY VERIFIED identifies an observed subset.
NOT VERIFIED marks a specific untested candidate. INCOMPATIBLE requires
a contradiction. UNKNOWN means the property remains unresolved.

| Claim | Grade | Evidence and consequence |
|---|---|---|
| Empty form method, action and name set | VERIFIED | M2.2 observed POST, `/logon.cgi` and the three names `username`, `password`, `logon`. |
| Declared control order | VERIFIED | M2.3b owner report on the empty form. The M2.2 scrubber sorts the names and cannot preserve this distinction. |
| Explicit form encoding | UNKNOWN | No `enctype` found during inspection. Do not assign a default as an observation. |
| Login request and response | NOT VERIFIED | The mock POST, encoding, body order, submit value and status policy cannot be inferred from that declaration. |
| Session cookie | NOT VERIFIED | `H_P_SSID` comes from M1 and the mock. A name alone would not prove acceptance or renewal. |
| Post-login System Info display | VERIFIED | The owner reconfirmed the expected device and build after manual sign-in in the second M2.3b window. |
| Authentication success detection | PARTIALLY VERIFIED | The identity display is a UI success indicator. There is no verified machine-readable login response marker. |
| Denial or error recognition | NOT VERIFIED | No failed login experiment. Neither the mock status mapping nor M1's `errType` is a validated classifier. |
| Expiry or displacement | UNKNOWN | Browser lifetime, server timeout and eviction are distinct. No basis for an automatic retry. |
| System Info request | NOT VERIFIED | `GET /SystemInfoRpm.htm` without a query is a candidate. The view and object alone cannot establish the request. |
| System shape | VERIFIED | M2.2 established the seven ordered singleton string arrays. |
| Declaration boundaries and public members | VERIFIED | The owner matched `var info_ds = {`, `};`, both bare identity keys, colons, square brackets and double quotes. |
| M2.3a system parser | PARTIALLY VERIFIED | Shape, boundaries and both public identity members agree. The remaining member syntax, delimiters and page extraction are untested. |
| Public model and displayed release | VERIFIED | The owner matched the chassis and displayed build in M2.2. |
| Exact `hardwareStr` check | VERIFIED | The owner matched the array element to `modelV6`, including region and revision. |
| Exact `firmwareStr` check | VERIFIED | The owner matched the array element to `build71093`, including spaces and punctuation. |
| Initial port request | VERIFIED | M2.2 observed `GET /PortSettingRpm.htm` without a query. This covers only the initial view. |
| M2.3a port parser | PARTIALLY VERIFIED | Dimensions, field order and selected codes agree. Additional mode meanings and the purpose of the suffix are open. |
| M2.1 page parsers used by the mock collector | INCOMPATIBLE | Three system fields and three eight-slot port arrays contradict both observed shapes. The firmware sentinel also differs. |

## M2.3c implementation plan

These are proposed changes only. Keep the driver unregistered and on
numeric loopback. Do not select a firmware protocol by sending a mock login.

1. In [driver.go](../../internal/drivers/tplink-easy-smart/driver.go)
   separate explicit test profile selection from the synthetic default.
   Reject an incomplete contract before constructing a request. Preserve
   rejection of inherited options, SSH and non-loopback origins.
2. In [client.go](../../internal/drivers/tplink-easy-smart/client.go)
   test exact methods, targets, query absence, body and media types against
   independent evidence. Keep one bounded round trip, certificate checks,
   redirect refusal, size limits and category-only errors. No fallback,
   parameter variants, statistics or logout. Do not infer request order
   from the Go form encoder.
3. In [session.go](../../internal/drivers/tplink-easy-smart/session.go)
   isolate mock markers and cookie rules. Require verified success and
   scope before accepting a provisional session. Test missing, ambiguous,
   replaced and invalid cookies with artificial values only. Keep unknown
   lifetimes unset. Do not adopt the M1 600-second lifetime or 550-second
   refresh schedule.
4. In [replay.go](../../internal/drivers/tplink-easy-smart/replay.go)
   retain both exact identity checks. Test the verified assignment and
   both members against changed case, spaces, region, revision, build and
   release. Keep tests for all other punctuation explicitly provisional.
   Separately establish bounded page extraction, encoding and unique
   declaration boundaries. Reject duplicate fields, executable expressions,
   unsupported identities and unexplained suffixes. Never evaluate scripts.
   Keep the private identity comparison in memory. Publish only eight
   mapped ports and omit unavailable measurements.
5. In [collector.go](../../internal/drivers/tplink-easy-smart/collector.go)
   keep serialized, bounded sampling and the identity check before any
   port read. Separate the firmware policy from the mock's two attempts.
   On denial, possible expiry, unexpected login HTML, changed identity or
   any uncertain state, clear the session, discard the sample and stop.
   Assert no further request or outer restart. No inferred renewal.
6. Test the complete sequence and all stop paths against loopback mocks,
   including cancellation, redaction and no partial output. Keep the
   existing command and capability tests. Require a separate decision
   before any controlled device test or use of HTTP by a collector.

## Evidence handling

The [scrubber](../../scripts/sanitize-tplink-easy-smart.py) keeps the
[three M2.2 shapes](HARDWARE-EVIDENCE.md#fixture-scrubber-and-evidence-release)
unchanged. Use the separate `--v6-20250710-rel71093-form-order` profile
only for a manually reconstructed description of the empty form. It
requires the two fixed public labels and one `form_declaration` object.
Only the reviewed method, action, ordered names and the literal
`not_observed` for `enctype` are accepted. This label records an evidence
gap. No submit value, request, cookie, host, redirect or session trace
is eligible.

The `--v6-20250710-rel71093-system-review` profile accepts the same public
labels and one fixed `system_review` object. The `matching_system_info`
label describes the owner's visual check. It is local metadata and has
no status as a firmware response marker. Only the reviewed declaration
boundaries and the two public members are expressible. The five other
fields, page bytes, delimiters between members, charset and request
metadata are excluded. The profile does not expand the Go request policy.

The [tests](../../scripts/sanitize-tplink-easy-smart_test.py) construct
artificial records. The CLI accepts at most 4096 bytes of non-interactive
input, rejects duplicates, escapes, malformed or additional content,
and rebuilds output solely from constants. Rejection produces empty
stdout and a fixed diagnostic. A passing check cannot authorize transfer,
prove a source or validate a device response. No hardware fixture was
imported or transmitted.

## Local verification

The checkout was clean. Fetched the fork's main branch and fast-forwarded
local main. Both tips matched the two-parent [PR #4](https://github.com/killer30001000/disunified/pull/4)
merge `3df919d26a864559f02f0e6df4418050515ce751`. Created
`marvelous/m2.3b-session-validation` there. The change targets only the owner's fork.

| Local check | Result |
|---|---|
| `go version` | Go was absent from PATH. Verified the temporary official archive against the Go download manifest using SHA-256. Go 1.26.12 darwin/arm64. |
| `go mod verify` | Initial offline attempt lacked a module. Ran `go mod download` via the Go module proxy. All modules then verified with the proxy disabled. |
| `go test ./...`, `go vet ./...`, `go build ./...` | Passed with module proxy disabled. 25 packages passed, one had no test files. Removed generated SONiC bytecode. |
| `go test -race -count=1 -cover ./internal/drivers/tplink-easy-smart` | Passed, 98.7% statement coverage on synthetic data and loopback. |
| `python3 -I -B scripts/sanitize-tplink-easy-smart_test.py` | Each new positive test failed before its profile was introduced. 18 groups passed after the form review and 20 after the system comparison. Coverage includes idempotence, size boundary, malformed input, unknown and duplicate fields, credentials, cookies, tokens, private addresses and names, encoded secrets, redirects, expressions, unsupported syntax, profile separation and safe errors. |
| Local constant comparison | Both public labels in the scrubber matched `modelV6` and `build71093` in `replay.go` exactly. Go source, module files and the original hardware evidence remained unchanged. |
| `python3 -B scripts/sanitize-controller_test.py`, `python3 -B scripts/sanitize-sonic_test.py` | Passed, including six alert and two text samples, nine planted entries and 50 SONiC captures. |
| `scripts/check-site-info_test.sh` | Passed the scanner's own rules. |
| `git diff --check`, temporary-index `git diff --cached --check` | Passed. Included the new evidence file without staging changes in the normal index. |
| `scripts/check-site-info.sh --staged` and `scripts/check-site-info.sh` | Both passed using the temporary index. The combined checker covers secrets and site identifiers. No nonempty local denylist was present. |

## Acceptance boundary

The owner accepted M2.3b with partial protocol coverage. Acceptance covers
the local endpoint check, form order, manual sign-in, confirmed system
syntax subset, public literal matches, scrubber changes and implementation
plan. The wire contract, cookie policy and remaining page grammar are
unresolved. The driver remains unregistered and restricted to loopback.
No live collector test, further hardware access or M2.3c work is authorized.
