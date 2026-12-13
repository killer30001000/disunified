# TL-SG108E(UN) V6.0 hardware evidence

**PRIVATE · HomeLab · M2.2 · 2026-12-13 · Partial protocol coverage · Both windows closed · Accepted by owner**

The owner read **`1.0.0 Build 20250710 Rel.71093`** in **System Info** and confirmed that the displayed UI was German. The owner also checked the field structure in the loaded document. No response body was collected. The wire encoding, language negotiation and exact declaration syntax remain unknown.

The owner visually confirmed **TL-SG108E(UN) Ver. 6.0** on the chassis and **eight RJ45 ports**. The owner checked the intended management endpoint against local inventory and confirmed that no competing administrator session was known at intake. No device fixture was imported.

**First manual observation.** After reviewing both timeouts the owner expressly accepted HTTP exposure on the existing shared path despite unresolved HTTPS support. The owner separately authorized use of the existing administrator account. The [risk assessment](SECURITY.md#m22-manual-observation-exceptions) covers this exception to isolation. The [hardware validation procedure](HARDWARE-VALIDATION.md) otherwise remains in force.

The owner confirmed the temporary profile and local safety checks and explicitly started the 20-minute window. Scope was limited to the owner on the local Mac at the confirmed management endpoint, one manual login, System Info and the initial confirmed passive Port Setting view. Statistics, repeat login, other navigation, configuration changes and fixture transfer were excluded. Wi-Fi, cabling, network segmentation, gateway and firewall were outside the scope of any changes. These first approvals have expired.

**Second manual observation.** The owner separately accepted HTTP and native UI scripts at the same origin and separately authorized another manual administrator login, including the risk of displacing their own prior session. A new private RAM profile was prepared. The owner reconfirmed the local checks and explicitly started a 30-minute window for the known start page, one login, the automatic identity check and the initial port view on the same Mac. No statistics, other views, configuration changes or repeat login were authorized.

## Transport observation

The owner reconfirmed the local inventory match and reported no macOS network prompt or known restriction. Both checks used the same Mac, existing network and numeric management endpoint on TCP 443. Certificate and hostname verification were required. There was no discovery, other port, HTTP request, login, proxy, fallback or automatic retry.

| Authorization and operator | Result |
|---|---|
| One assistant-run local connection within a five-minute window | TCP timeout after four seconds, before TLS. |
| Separate authorization for one owner-run check in the local Terminal within ten minutes of instructions | The owner reported `TCP_TIMEOUT`. The one-use check also had a four-second TCP timeout. |

Neither check reached TLS or received a certificate. Both authorizations are exhausted. The second observation reproduces the first in a different process context on the same path. Neither an unavailable service nor filtering can be ruled out. HTTPS capability and certificate trust remain **UNKNOWN**. No automatic downgrade is permitted.

## Manual sign-in observation

With JavaScript blocked in the temporary profile, the owner reported an empty or incomplete view and found no form in the loaded document. The owner explicitly approved native UI scripts for the confirmed origin only and a single start-page reload. The empty login form then became visible. This comparison concerns rendering only. It does not establish that the driver needs a script engine.

The owner inspected the empty form and confirmed method `POST`, action `/logon.cgi` and the names `username`, `password`, `logon`. The order and values were not requested. No raw form or request payload was collected. The declared action alone cannot prove the method or encoding sent by the browser. Developer tools were to be closed for credential entry.

In the first window the owner reached System Info after one manual sign-in and locally matched both model and firmware. This is a positive UI-level success marker. There was no login trace. The actual request, response status, redirect chain, success text, cookie name and attributes, expiry and displacement behaviour are unresolved. No login was repeated within that window. No expiry test was performed.

## System Info and port observations

The owner identified `info_ds` as a dictionary with seven string-array fields in the loaded System Info document. The owner reconfirmed the field order below and exactly one string per array in this observation. No array element was retained. The inspection was of the loaded document, so network request details and byte-level syntax cannot be inferred.

| Reported field | Observed type | M2.1 position | Local comparison and limit |
|---|---|---|---|
| `descriStr` | `string[1]` | absent | Description excluded. No assumption about empty strings. |
| `macStr` | `string[1]` | 3 | Identity field. No address or formatting retained. |
| `ipStr` | `string[1]` | absent | No addressing information retained. |
| `netmaskStr` | `string[1]` | absent | No prefix or mask retained. |
| `gatewayStr` | `string[1]` | absent | No gateway information retained. |
| `firmwareStr` | `string[1]` | 2 | Displayed version confirmed independently. The literal in the array was not exported. |
| `hardwareStr` | `string[1]` | 1 | Model matched locally. No assumption about literal spelling in the array. |

M1 identifies the same seven keys. M2.1 requires a synthetic wrapper, three singleton arrays in fixed order and a firmware sentinel. The observed field set alone rules out that grammar. Substituting the displayed release in the mock would also fail its identity check. The observed length is one for each of the seven arrays. Other lengths, optionality, missing markers, assignment keyword, quoting, delimiters and encoding remain unverified. No received script was extracted or run for analysis.

**Port settings.** The owner identified a distinct view with a separate action to apply settings. The first window closed before the port check could be completed. The owner clarified that the session had not expired. No protocol deviation was observed.

In the separately authorized second window, the owner confirmed the matching System Info display after sign-in, a visible port table and an initial `GET /PortSettingRpm.htm` with no query parameters through ordinary menu navigation. This observation covers the initial read only. No settings action was used for validation.

The owner reported `max_port_num` of eight and an `all_info` object with the following fields in order. The port declarations use `var`, unquoted keys and square-bracket arrays. M2.1 requires double-quoted keys. No assumption about whitespace, exact delimiters or the syntax of System Info follows from this observation. Each array has ten integers. The final two integers were both zero in all six arrays. Their purpose, whether padding, reserved slots or another convention, is unknown. They cannot establish two additional ports or two down links.

| Field | Reported shape | M2.1 shape | Comparison |
|---|---|---|---|
| `state` | `int[10]` | `bool[8]` | Code 1 matched Enabled. Enabled status can coexist with Link Down. |
| `trunk_info` | `int[10]` | absent | Appears second. No membership data retained. |
| `spd_cfg` | `int[10]` | eight numeric codes | Length differs. Code 1 matched Auto. No fixed mode was confirmed. |
| `spd_act` | `int[10]` | eight numeric codes or the string `"down"` | Length differs. No string marker was seen in this observation. |
| `fc_cfg` | `int[10]` | absent | Zero was consistent with Off in the configuration column. |
| `fc_act` | `int[10]` | absent | Zero was consistent with Off in the actual column. |

The M2.1 parser cannot consume the observed object. A future parser needs a reviewed grammar for all six fields. It must keep the ten-slot representation separate from the eight physical ports. Arbitrarily truncating arrays or interpreting every zero as a missing value would discard evidence.

The owner matched array indices 0 through 7 to the eight displayed port rows 1 through 8 locally. The table distinguishes port number, status, configured and actual speed, and configured and actual flow control. No row contents, row counts by state or membership information were retained. This comparison checks the UI mapping only. No cables were moved to verify physical link transitions.

The owner confirmed that Enabled and Link Down can occur together. After closing the window the owner confirmed from memory that `state` code 1 matched Enabled and `spd_cfg` code 1 matched Auto. Administrative enablement alone cannot establish carrier. Auto selects negotiation and does not specify the actual or maximum rate. Both flow-control columns were consistent with zero meaning Off. Matching values cannot distinguish the two arrays independently or confirm any On code. The name `trunk_info` establishes no membership semantics.

The owner distinguished numeric `spd_act` elements from the rendered text. The following comparisons apply only to the eight mapped rows on this build. The current speed and duplex mode are separate from the model's maximum rate. The reference interprets the two `MF` labels as full duplex. This observation establishes the labels, without independent testing of either link partner.

| Numeric `spd_act` | Actual column | Interpretation and limits |
|---|---|---|
| 0 | Link Down | Carrier absent in the UI. No rate or duplex available. No implication for the two trailing zeros or counters. |
| 5 | 100MF | 100 Mb/s, consistent with the M1 full-duplex code. |
| 6 | 1000MF | 1000 Mb/s, consistent with the M1 full-duplex code. |

No live comparison covered codes 2–4, half duplex or a disabled port. A future mapping must reject ambiguous mandatory observations. Never convert an unknown code into a down link.

### Supplementary UI labels

After both windows closed, the owner supplied a text excerpt containing display tables. It was reviewed statically. Its exact source file and build were not independently established. The excerpt shows label positions but does not show the lookup expressions or the conditions under which each code occurs. No script was run, fetched or saved. The table below separates those positions from the earlier comparisons on the unit.

| UI table | Positions also matched on the unit | Additional labels in the excerpt only |
|---|---|---|
| `state_info` | 1 Enabled | 0 Disabled |
| `speed_info` | Actual mode 0 Link Down, 5 100MF and 6 1000MF. Configured mode 1 Auto. | 2 10MH, 3 10MF, 4 100MH. Index 7 contains an empty string of unknown meaning. |
| `flow_info` | 0 Off in both displayed columns | 1 On |

The speed labels are consistent with M1's half- and full-duplex interpretation. A shared table cannot establish which codes are valid for configuration, actual mode or both. Index 7 has no established meaning as a mode, sentinel or missing value. It is unrelated to the observation of zeros at positions 8 and 9 of the port arrays.

The separate `trunk_info` variable has nine string entries, an empty label followed by eight LAG labels. The field `all_info.trunk_info` has ten integers. The names overlap, but the label list provides no evidence of configured groups, supported group count or membership. The 24 zero initializers in `selState` establish neither a port count nor a port state. The excerpt uses `new Array` for these UI variables. The reviewed port data uses square brackets. Keep these contexts separate and exclude UI variables, asset loaders and executable expressions from the scrubber.

**Statistics.** No statistics view was approved. The safe decision is to leave statistics unavailable. The mock's sixteen slots cannot establish the number of fields per port or their units. No measured zero, missing marker, byte count, error count or rate can be reported.

## What the sources establish

| Source | Finding | Limit |
|---|---|---|
| Owner inspection, [V6 data sheet](https://static.tp-link.com/upload/product-overview/2023/202301/20230111/TL-SG116E%28UN%291.2%26TL-SG108E%28UN%296.0%26TL-SG105E%28UN%295.0_Datasheet.pdf) and [TP-Link switch catalogue, p. 3](https://static.tp-link.com/upload/smb/2025/202502/20250203/TP-Link%20Switch%20%26%20Router%20-%202025.pdf#page=3) | The chassis and eight connectors match the target. TP-Link lists the TL-SG108E as a non-PoE switch with eight 10/100/1000 Mb/s copper ports. | Speeds and absence of PoE are model specifications. No electrical tests, forced link states or per-port capability reads were performed. |
| [Installation guide](https://static.tp-link.com/upload/manual/2024/202408/20240809/7106511365_TL-SG116E%28UN%29_IG.pdf) | Describes auto-negotiation, browser access and DHCP by default. | An earlier address assignment may change. Confirm the management identity locally before contact. The guide does not establish a default HTTPS management origin. |
| [V6 download list](https://www.tp-link.com/de/support/download/tl-sg108e/v6/) and [release note](https://static.tp-link.com/upload/firmware/2026/202611/20261102/SG108E%28UN%29_6.0_1.0.0%20Build%2020250710%20Release%20Note.pdf) | The reported version, build and release match a published release for TL-SG108E(UN) V6.0 and three other revisions. TP-Link documents changes to description validation and protection against clickjacking. | The release alone cannot identify the chassis, confirm the installed UI language or establish HTTPS availability. Neither change establishes the response grammar. No firmware image was downloaded. |
| [Easy Smart Switch user guide](https://static.tp-link.com/upload/manual/2023/202305/20230531/1910013259_Easy%20Smart%20Switch_UG.pdf), pp. 5–6, 9, 13, 25–26 | Describes browser login, the administrator account, editable system description and port settings. Status controls enablement. Auto selects negotiation. | Family guidance. No verified monitoring role, certificate policy, lockout, concurrent session policy, idle timeout, cookie contract or page syntax for this build. |
| Same guide, pp. 37–38 | The UI separates status from link and lists TxGoodPkt, TxBadPkt, RxGoodPkt and RxBadPkt. Some jumbo frames may count in both good and bad categories. Clear and Refresh are separate actions. | Four display categories do not determine array stride. Summing them could count a frame twice. The guide alone cannot approve a statistics read. |
| [Earlier Easy Smart guide, figure 5-1](https://static.tp-link.com/2017/201712/20171222/1910012338_Easy%20Smart%20Switch_UG.pdf#page=23) | Shows configured and actual speed/duplex separately and illustrates the compact `MF` labels and a down link. | Terminology only. An earlier guide cannot establish the target's numeric codes or the electrical duplex state. |

## Compatibility matrix

Evidence grades apply to the **physical unit**. VERIFIED requires direct agreement for the stated scope. PARTIALLY VERIFIED means only specified parts were observed. NOT VERIFIED denotes an untested candidate. INCOMPATIBLE requires an observed contradiction. UNKNOWN means the property or its interpretation is unresolved. A difference between two sources alone cannot establish a hardware mismatch.

The baseline is the [M1 inventory](COMPATIBILITY.md#reference-protocol-inventory) and the [M2.1 code and synthetic samples](../../internal/drivers/tplink-easy-smart) at `fb1acfc3f3fd6470355a059ede6aba1fee0ad1ec`. The paths below identify hypotheses only. Never request them directly.

| M1 assumption | M2.1 synthetic implementation | Unit observation | Agreement or difference | Evidence | Required M2.3 decision |
|---|---|---|---|---|---|
| TL-SG108E(UN) V6.0 with eight copper ports | Fixed model and eight port indexes | Owner confirmed model, region, revision and eight RJ45 ports visually | Physical panel agrees. | VERIFIED | Match the UI identity separately before publishing ports. |
| Displayed firmware, reference `1.0.0 Build 20230218 Rel.50633` | Accepts only `synthetic-v1` | Owner read `1.0.0 Build 20250710 Rel.71093` in System Info | Version matches M1. Build and release differ. | VERIFIED | Match a separately reviewed `firmwareStr` against this display. Do not inherit the earlier build's protocol assumptions. |
| UI language unspecified | No localized UI fixture | Owner observed German in System Info | Display language confirmed. Response language and character encoding still unknown. | VERIFIED | Check encoding and locale-independent success and expiry markers before relying on text. |
| Browser management over HTTP | HTTP or verified HTTPS, numeric loopback only | The owner reached the matching System Info view after manual login over HTTP on the shared path. | HTTP access agrees with M1. The transport does not authenticate the device. | VERIFIED | Neither manual exception authorizes a production origin or automated HTTP. |
| HTTPS support unresolved | Normal TLS checks against loopback mocks | Two separately authorized TCP 443 timeouts before TLS on the same path | No certificate or HTTP status was available. HTTP-only firmware remains unproven. | UNKNOWN | Preserve certificate verification and prohibit automatic downgrade. |
| An account can read the UI | Synthetic credentials, no role checks | Only administrator access available to owner. No competing administrator session reported at intake. | No existing monitoring account available. An idle observation cannot establish eviction or lockout policy. | PARTIALLY VERIFIED | Require a separate privilege decision. Resolve session contention and denial handling before any retry. |
| POST `/logon.cgi` with username, password and logon | Exact URL-encoded form with fixed login action, no redirect | Owner confirmed the method, action and three field names in the empty form after permitting built-in UI scripts | Declared form agrees. Actual submission, encoding, fixed action value, status and redirect behaviour remain unverified. | PARTIALLY VERIFIED | Test the form contract separately from the wire request. Do not copy or execute scripts or capture the credential payload. |
| Cookie or `logonInfo` may indicate success | Exact synthetic success text, one host-only root `H_P_SSID`, valid system and port reads | System Info appeared after login with matching model and firmware. | UI success only. Token, cookie and success markup unobserved. | PARTIALLY VERIFIED | Require independent identity checks. Establish cookie name, scope, Secure, HttpOnly, SameSite and renewal without retaining values. |
| Reported 600 s session, refresh after 550 s | No default TTL. Three-second margin for known expiry. Max-Age capped at one day. | None | Mock thresholds have no device basis | UNKNOWN | Separate cookie expiry from server idle timeout and eviction. Leave unknown lifetimes unset. |
| Login HTML with `logon.cgi` and `errType` may mean expiry even on 200 | Exact synthetic expiry page or read-side 401 permits one restart. 403 stops. | None | No hardware expiry signature | NOT VERIFIED | Use only naturally observed markers. Distinguish denial from expiry. |
| GET `/SystemInfoRpm.htm`, `info_ds` arrays | Exact `var` assignment in a synthetic envelope | System Info and `info_ds` observed in the loaded document | M1 field set agrees. HTTP method, path and literal syntax remain open. | PARTIALLY VERIFIED | Verify the actual read and pin the full approved build and syntax. Compare identity locally across polls. |
| All seven M1 keys | Three of seven fields implemented | The owner confirmed seven arrays of one string each, including field order. | All M1 keys present in this observation. | VERIFIED | Distinguish the observed shape from untested variants. |
| Seven fields including `descriStr`, `ipStr`, `netmaskStr`, `gatewayStr` | Only `hardwareStr`, `firmwareStr`, `macStr` as ordered singleton arrays. Additional keys rejected. | Seven singleton string arrays in the order above | The M2.1 parser rejects four extra keys and a different order. | INCOMPATIBLE | Test the seven-field grammar after checking syntax, encoding and optional values. Exclude private values. |
| Initial GET `/PortSettingRpm.htm` without parameters | Exact GET allowed on loopback | Owner confirmed method, path, no query and visible port table. | Initial read agrees. | VERIFIED | Match only the reviewed initial read. Prohibit parameterized or settings actions. |
| Index 0 denotes port 1 | Maps index i to port i + 1 | Owner matched indexes 0–7 against rows 1–8 | All eight UI rows agree in this observation. | VERIFIED | Emit eight ports only. Verify the two remaining positions separately. |
| `max_port_num` and six fields under `all_info` | Eight slots each in `state`, `spd_cfg`, `spd_act`, no padding | Count eight, six ten-integer arrays, final two positions zero in each | Extra fields, numeric state and dimensions conflict with the mock. | INCOMPATIBLE | Test the full shape. Confirm offsets and trailing positions before exposing eight ports. |
| `state` means enabled | Boolean enablement separate from carrier | 1 matched Enabled. Enabled and Link Down coexist in the UI. | The UI table labels 0 Disabled. No disabled port was verified. | PARTIALLY VERIFIED | Decode the observed integer independently of carrier. Never infer Disabled from a down link. |
| `spd_cfg` is configured mode | 1 means auto, 2–6 are fixed settings | 1 matched Auto | Auto agrees. Fixed modes remain untested. | PARTIALLY VERIFIED | Test Auto independently of actual rate. Leave fixed configurations unverified. |
| `spd_act` reports actual mode | Codes 5 and 6 mean 100 and 1000 full | 5 maps to 100MF and 6 to 1000MF | The observed UI labels agree. | VERIFIED | Pin only observed mappings. Keep maximum rate separate. |
| Unknown speed including zero has no M1 speed | Mock rejects numeric zero and requires the string `"down"` | Numeric zero in mapped slots matches Link Down | Numeric down encoding contradicts the mock. | INCOMPATIBLE | Interpret zero only in the reviewed actual-mode slots and suppress speed and duplex when down. |
| Codes 2–4 correspond to 10 half/full and 100 half | Mapped directly | No matching live observation | The supplementary UI labels agree with M1. Hardware behaviour remains untested. | NOT VERIFIED | Keep label evidence separate from observed modes. |
| No M1 meaning for speed index 7 | Rejected | No confirmed example | Empty display label only | UNKNOWN | Do not map to down, auto or missing. Reject ambiguous mandatory data. |
| `fc_cfg`, `fc_act`, `trunk_info` | Extra keys rejected | All three present as ten-integer arrays. Zero matched Off for flow control. | The On label at index 1 is untested. Matching columns cannot prove independent assignment. | PARTIALLY VERIFIED | Distinguish the nested field from the standalone label list. Never export membership or infer topology. |
| GET `/PortStatisticsRpm.htm`, `all_info.pkts`, TX/RX pairs | Transport blocks the path. Offline parser accepts 16 nullable unsigned 64-bit slots, with zero distinct from null. | None, excluded from both windows | Four guide labels versus two assumed slots. No proven mapping. | NOT VERIFIED | Keep disabled pending two passive samples matched by direction, category, unit, stride and port. |
| No established width, sentinel, padding, byte or error mapping | No counter publication or rate calculation | None | Storage type cannot establish width | UNKNOWN | Verify missing versus zero, offsets, wrap and reset independently. Omit unsupported measurements. |

No candidate HTTP operation has enough evidence for automation. The [driver](../../internal/drivers/tplink-easy-smart/driver.go) remains unregistered and loopback-only. It cannot reach the switch. No statistics operation, logout, controller integration or service mode is enabled for this driver.

## Constraints for any separately approved follow-up

1. **Before contact** use the confirmed chassis identity to recheck the management address and MAC locally. Recheck competing sessions. Confirm the operator and existing account, approve a bounded window and exact actions, and keep the address, account name, MAC and serial local. Stop on uncertainty. Approval for a credential-free transport check does not authorize login.
2. **Before login** use the [local profile requirements](HARDWARE-VALIDATION.md#before-signing-in). A private window alone is insufficient. Check the approved origin and the remaining time. Stop on any certificate warning, unexpected redirect, downgrade, initial setup or required password change. Never change accounts or networking to proceed.
3. **During an approved observation** only the owner operates the local browser and enters credentials. Review the initial passive views once. Keep Preserve log off. Inspect text only, never run received code or retain payloads. Stop on a required change, ambiguous action, unexpected method, query, field, redirect or session conflict. No retries, replays or guessed paths.
4. **Compare locally** using the matrix and the [per-port worksheet instructions](HARDWARE-VALIDATION.md#check-observations-against-the-display). For each declaration compare syntax, key order, types, lengths, missing values and UI meaning. Keep only a non-identifying summary of agreement and gaps. Never retain which ports are active. An absent test case remains unverified.
5. **Leave statistics closed** unless the initial view is independently known to be passive and separately authorized. Compare only naturally occurring samples. Do not refresh manually, clear counters, generate traffic or move cables. Stop interpretation on a decrease or ambiguous mapping.
6. **Finish locally** by clearing network entries, closing the RAM-backed profile and discarding all cookies and temporary notes. Let the session expire. Verify unchanged operation through existing passive indicators. No browser exports, screenshots, copied requests or raw responses.

## Fixture scrubber and evidence release

The [standalone script](../../scripts/sanitize-tplink-easy-smart.py) requires exactly one explicit profile and accepts at most 4096 bytes on non-interactive standard input. The [tests](../../scripts/sanitize-tplink-easy-smart_test.py) use synthetic input only. Run them without supplying device data.

```sh
python3 -I -B scripts/sanitize-tplink-easy-smart_test.py
```

`--synthetic-v1` accepts a single system, port or statistics declaration block from the [M2.1 mock grammar](../../internal/drivers/tplink-easy-smart/testdata/synthetic). The model and firmware literals are fixed, the MAC is a documentation address and the complete port and counter arrays are synthetic, including their zero and null positions.

`--v6-20250710-rel71093` accepts only manually reconstructed structural metadata. The JSON review format is local to the scrubber. It makes no claim that the switch returns JSON. Each review record requires the public `model` and `firmware` labels and exactly one of these three sections.

* `form` requires `method`, `action` and `names` matching the confirmed method, action and set of three names. Output sorts the names to avoid preserving input order.
* `info_ds` requires seven ordered pairs of field name and the literal type label `string[1]` in the sequence confirmed above. The label records one observed element per array. Neither the element nor a different or unspecified length is accepted. No output imitates a received script.
* `port_view` requires the confirmed initial `method` and `path`, `max_port_num` of eight, `all_info` with six ordered name and `int[10]` pairs, and `common_tail` with two integer zeros. The last label is local review metadata summarizing the shared suffix. The local descriptors `declaration`, `keys` and `arrays` must be `var`, `unquoted` and `[]` respectively. The tool rejects all per-port elements, including membership, and never reconstructs a topology.

The profile rejects mixed records, additional fields, private values, session material, port states, statistics data, scripts and raw responses. It cannot certify any response as suitable for import.

Both profiles rebuild output from constants. No input value, hash, reversible encoding or replacement map survives. Invalid inputs return a generic error and no output. HTML, headers, free text, unknown or duplicate keys, extra declarations, hidden fields, encoded strings and unsupported firmware are rejected. Never feed device responses to this tool. Review any new declaration and substitution separately, test on synthetic input first and verify byte-identical results on a second pass. Check results independently against the ephemeral worksheet. Require rights review and explicit owner approval before any transfer or repository import. A clean scanner result alone grants no permission.

## Local verification record

The initial inspection was offline. A subsequent fetch of the fork's main branch confirmed zero divergence and the M2.1 merge as both tips. Branch `marvelous/m2.2-hardware-validation` starts at that merge. Public documentation, the Go toolchain and module downloads were separate from the local tests. No automated test contacted hardware or opened a management UI.

| Check on macOS arm64 | Observed result |
|---|---|
| `go version` | Initially unavailable on PATH. Downloaded the official Go archive outside the checkout and verified its SHA-256 against the Go download manifest. Temporary toolchain reported `go version go1.26.12 darwin/arm64`, satisfying Go 1.26.0. |
| `go mod download`, `go mod verify` | Passed. All modules verified. Module proxy disabled for subsequent tests and builds. |
| `go test ./...` | Passed. 25 packages OK on a fresh cache, 25 cached on repeat. `internal/powerevent` has no tests. Removed generated SONiC bytecode. |
| `go vet ./...`, `go build ./...` | Both passed. |
| `go test -race -count=1 ./internal/drivers/tplink-easy-smart` | Passed against synthetic data and loopback mocks. |
| `python3 -I -B scripts/sanitize-tplink-easy-smart_test.py` | The initial test failed before the script existed. All six groups passed with the implementation on Python 3.14.0. Covered profile selection, substitutions, idempotence, duplicate and unknown fields, embedded and encoded secrets, HTML, expressions, malformed or missing values, overflow and safe errors. All six passed again with a regression case rejecting the published 20250710 release string inside a synthetic system declaration. |
| `scripts/check-site-info_test.sh`, `python3 scripts/sanitize-controller_test.py`, `python3 scripts/sanitize-sonic_test.py` | Passed. The controller checks covered six alert and two text samples. The SONiC checks covered nine planted entries and 50 captures. Repeated successfully after the port changes with bytecode generation disabled (`-B` for the Python suites). |
| `scripts/check-site-info.sh --staged`, `scripts/check-site-info.sh` | Both passed for the initial six files and again with all seven changes including the shared-path assessment. A temporary Git index included new files and left the regular index unchanged. The repository checker covers secrets and site identifiers. |
| `git diff --check`, temporary-index `git diff --cached --check`, scope review | Passed. No changes to the Go sources, dependencies or validation procedure. |
| Local workflow and documentation checks | Parsed the CI YAML and checked its new test step. Verified relative paths, anchors and table column counts across the four edited documents. Local checks only at the time of validation. |

During the shared-network review, the same verified Go 1.26.12 toolchain passed module download and verification, the full suite with 25 uncached packages, vet, build and the focused race test again. The six synthetic scrubber test groups, checker self-test and both existing sanitizer suites also passed again. The transport observation above was independent of all automated tests.

Before the owner's check, the temporary Terminal helper passed eight simulated connection outcomes and offline checks for expiry, one-time use, mismatched input and rejection of an out-of-scope address. The helper was separate from the driver. It retained no target address, certificates or credentials and was removed after use.

The new form metadata test failed before the build-specific profile was added. All eight groups subsequently passed with the published build, synthetic name permutations, cross-profile rejection, duplicate and unknown fields, missing names, extra values, malformed inputs, encoded strings, bounded input, safe errors and idempotence.

All nine groups passed after adding tests for extra sensitive keys at both levels, incomplete form metadata and invalid types. The tests use artificial examples throughout. No hardware payload was processed.

The system metadata test failed with the form-only implementation. All eleven groups passed after adding the seven descriptors. A follow-up test for explicit singleton lengths failed before the new constraint and all eleven groups passed once the profile required one string per field. Unspecified lengths, zero and two elements are rejected. Negative cases include reordered or duplicate names, extra values, missing fields, wrong types, encoded names, duplicate sections, mixed records and other builds.

The port metadata test failed before support was added. All thirteen groups then passed. Tests reject different field orders, names, types, lengths, missing or additional fields, per-port arrays, other methods, queries, different builds, nonzero suffixes, booleans, negative zero and floating-point spellings of integers. The port syntax test failed before the three syntax descriptors were required. All thirteen groups passed again with the descriptors and rejection cases for quoted keys, alternate declarations, expressions and escapes.

After the supplementary label review, all fourteen groups passed with a synthetic regression test for standalone UI tables, lookalike field names, selection arrays, array constructors and asset loaders. The scrubber allowlist is unchanged.

The local preparation used a new private RAM volume and an independent Chrome profile opened in incognito mode on a local instruction page. Profile lock and local state were on the RAM volume. JavaScript blocking and the disabled credential service were checked in that profile before navigation. No remote debugging or browser automation is part of the manual observation.

At the first deadline the dedicated browser instance was terminated. A stale profile lock initially prevented cleanup. After verifying the process had exited and no file handles remained, normal ejection succeeded and detachment of the RAM volume was verified. No logout request was issued by the assistant. Discarding the profile does not establish server-side session expiry. No configuration operation was requested. Forwarding continuity was not measured.

The second window used a separate private RAM volume and local checklist. The dedicated process, profile lock, initial JavaScript block and disabled credential service were checked before navigation. The owner confirmed closure after the port comparison. The dedicated instance was terminated. Absence of open files and successful normal ejection were confirmed. Neither profile was reused. No device request was made for cleanup.

## Acceptance boundary

| Area | Evidence decision |
|---|---|
| Hardware, release and manual path | Confirmed for this unit and the reported build. HTTPS remains unresolved. |
| Login | Confirmed form and successful identity display. No wire-level authentication, cookie or expiry contract. |
| System and port views | Reviewed field types, ordering and dimensions. Confirmed the initial port read and selected label mappings. Both observed objects conflict with the synthetic parser. |
| Statistics | Unverified and disabled. No passive view authorization or sample. |
| Scrubber | Tested on synthetic inputs for the three reviewed structural subsets. No raw device input, approved authentic fixture or automatic schema expansion. |
| Safety | The driver, its loopback guard, the generic emulation layer and the validation procedure were unchanged. No operational integration was tested. |

## Proposed M2.3 plan

1. Pin the seven ordered singleton arrays of `info_ds` only after checking literal syntax and optionality. Write failing tests against approved minimal examples. Cover identity changes, unsupported builds, duplicate declarations, missing fields, offsets and code ranges.
2. Validate session scope, positive and negative markers, timeouts and retry limits on loopback. Assert the exact request sequence and reject all other methods, paths, queries, bodies and redirects.
3. Check six arrays of ten integers with the confirmed order and unquoted keys. Compare indices 0–7 against the eight UI rows. Treat the two trailing slots separately, reject unexpected changes and never publish extra ports. Test numeric actual codes 0, 5 and 6 separately from the configuration. Exercise enabled with no carrier. Reject ambiguous mandatory link data. Preserve optional counter absence through collection output. Leave statistics blocked unless independently proven.
4. Prove collection-only restrictions for both flags and YAML before considering registration. Test that service, state, REST, controller and write paths stay closed. Retain the [security controls](SECURITY.md) and [regression plan](ROADMAP.md#test-matrix-for-m2-and-m4).

The owner accepted M2.2 for the observed build and documented structural differences. The evidence covers two bounded manual observations. It does not establish end-to-end protocol compatibility. Session handling, exact System Info syntax, unobserved port modes and the meaning of the two trailing elements remain open. Statistics stay unavailable until independently shown to be passive and separately authorized. No authentic fixture was exported, imported or published. No M2.3 implementation has started.
