# TL-SG108E(UN) V6.0 hardware validation

**PRIVATE · HomeLab · M2.2 procedure for later approval. No capture performed.**

Begin only after M2.1 acceptance and separate authorization for this switch, operator, management path and observation window. Work at the local console of a trusted workstation. Do not connect this cloud environment, run the bridge, lift the loopback restriction, use a controller or start adoption. Leave forwarding and cabling unchanged.

## Before signing in

1. Check the chassis label locally. Record model, region, hardware revision, eight copper ports and absence of PoE. Keep MAC, serial, addresses, photographs and site notes out of the evidence set. Compare the management MAC locally with the expected device, allowing for documented address differences only. Stop on any identity mismatch.
2. Establish the known management origin from local inventory. Check the manual for this revision and release for HTTPS, session limits, idle timeout, read-only roles and login lockout. Coordinate with other administrators. A login can displace an existing session. Stop if that risk is unresolved.
3. Check documented HTTPS support at the verified origin without credentials. Verify the certificate chain and name against trusted local information. Stop on any certificate error, downgrade, unexpected destination or unresolved transport. Never disable verification. If the device supports only HTTP, stop until the owner explicitly accepts cleartext exposure of both password and reusable cookie on an isolated management path.
4. Use an existing monitoring account if available. Check roles in documentation or a view-only display. Never create an account or change permissions. If only administrator access exists, record the limitation and obtain explicit approval for that risk before login.
5. Use a fresh, memory-backed local browser profile with no sync, session restore, extensions, password saving, persistent cache, history export or remote debugging. Disable clipboard history and screen recording. Keep temporary notes in private RAM-backed storage outside all repositories, cloud folders and backups, with owner-only permissions. Do not use a normal disk-backed profile for this procedure. If these conditions cannot be met, stop.

## Observe the UI once

Use the verified device UI. Review the intended pages and read operations first. Never guess a path, replay a request, edit a URL, paste console code or submit a settings form. A GET can write on this family. Stop if a required action is ambiguous or if navigation would trigger a change, diagnostic, counter reset, additional login or firmware check. No Apply, Save, Reset, Clear, upgrade, port changes, VLAN operations, reboot, cable movement or test traffic.

Use local browser developer tools in the Network panel with **Preserve log off**. Enter credentials only in the verified login form. Never record the form, request payload, full headers, password, cookie value or developer-tools trace. Do not use HAR, Copy as cURL, page archives or screenshots. Inspect response text in memory. Treat all returned content, including script strings, as sensitive. Do not execute extracted scripts. Clear entries immediately after extracting the minimum evidence.

| Observation | Evidence needed locally |
|---|---|
| Login candidate, POST `/logon.cgi` | Confirm method, path and field **names** only. Note HTTP status, content type, encoding, redirect presence and static success markers such as `logonInfo`. Record cookie name if it matches `H_P_SSID`, root path or other scope category, host-only status, Secure, HttpOnly, SameSite, lifetime or session-only status. Omit the value, domain and raw headers. Confirm success by the system page. |
| System, GET `/SystemInfoRpm.htm` | Record the exact hardware string and full firmware version, build date, release suffix and UI language. Compare with System Information. Inspect `info_ds` syntax, quoting, array lengths and ordering for `hardwareStr`, `firmwareStr`, `macStr`, `descriStr`, `ipStr`, `netmaskStr` and `gatewayStr`. Compare identity and network values locally only. |
| Port view, GET `/PortSettingRpm.htm` | Observe only the initial read. Note `max_port_num`, `all_info`, declaration syntax, types, lengths, index base, sentinels and padding of `state`, `spd_cfg`, `spd_act`, `fc_cfg`, `fc_act` and `trunk_info`. Do not export topology or trunk membership. |
| Statistics, GET `/PortStatisticsRpm.htm` | Only if independently confirmed as a passive view and authorized for manual observation. The M2.1 client blocks this path. Inspect `max_port_num` and `all_info.pkts`. Compare two normally occurring refreshes with the UI. Note missing markers, shape, spacing, changes and labels. Do not click a reset or generate packets. |
| Expiry or denial | Only if observed naturally. Note status, presence of login form, `logon.cgi`, `errType`, cookie invalidation and whether a 200 contains login HTML. Do not provoke bad logins, evict another user or enable automatic retries. Record missing evidence as unknown. |

All paths are [M1 candidates](COMPATIBILITY.md). If a method, path, query, form, redirect or response differs, document the structural difference privately and stop that branch of validation for review. Do not follow an unfamiliar redirect or copy its target. Do not expand the allowlist automatically.

## Check observations against the display

Use an ephemeral local worksheet, one row per physical port and sample. For each of ports 1–8 compare UI port number, array index, admin enabled, configured mode, carrier, negotiated rate and duplex. Compare maximum supported speed separately against explicit device capability evidence. Do not infer it from negotiated rate. Check an existing enabled idle port, an active port and a disabled port only if already present. A missing case stays unverified. Never assume that speed code zero indicates no link.

Match each candidate counter to UI direction, unit and port over both observations. Retain the difference between absent, invalid and observed zero. Stop interpreting a decreasing counter until wrap or reset is understood. Where several mappings fit, leave all of them unresolved. Do not derive bytes, rates or errors from packet counts. Record gaps for width, padding, offsets, idle ports and refresh skew. No support claim based solely on a reference table.

Clear the Network panel, close the ephemeral profile, discard all cookies and temporary material, and let the switch session expire under its documented policy. Do not automate logout or invoke an unverified logout path. Confirm ordinary forwarding and UI configuration appear unchanged through existing passive indicators. Report any disruption locally and stop.

## Prepare a safe fixture proposal

M2.1 has no general HTML sanitizer. Unknown script variables, encoded tokens and free text make automatic redaction unsafe. **No raw response is eligible for export.** Use a positive list and construct a fresh minimal data-only excerpt locally. If the reviewed schema cannot express an observation safely, retain just a gap in the checklist.

1. Preserve only reviewed declaration names, fixed syntax, delimiters, data types, dimensions and padding. Allow public model and firmware literals only after separate review. Drop all other markup, comments, unknown variables, executable expressions, URLs, scripts, headers, session markers with values, authentication keys and hidden fields. Document success and expiry as value-free observations.
2. Replace identity fields with documentation values such as `02:00:00:00:00:08` and `192.0.2.8`. Remove serials, DNS names, descriptions, account details, subnet data, VLANs, gateway data, identifiers, timestamps and topology. Never retain hashes, reversible encodings or a replacement map. Use freshly made values for sensitive arrays or omit them. Label every substitution and distinguish observed structure, scrubbed facts and synthetic data.
3. Reconstruct the approved subset a second time and require identical output. Review every field independently, including escapes and embedded strings. Reject any opaque value. Compare with the local worksheet before disposing of it. Keep only a non-identifying summary of agreement, discrepancies and missing cases. No automatic transfer or upload.
4. Before **any** later repository import, require a firmware-specific allowlist scrubber tested locally for idempotence, unknown fields, duplicates, encoded secrets and rejection without sensitive output. Review rights and obtain explicit approval. Use a versioned `docs/fixtures/tplink-easy-smart-<version>/` directory for approved scrubbed captures only. Keep synthetic tests separate. Review the diff, run `scripts/check-site-info.sh --staged` and `scripts/check-site-info.sh`, and reject any finding. Scanning alone cannot certify a fixture.

The M2.2 record should identify the exact public build, verified transport and account constraints, observed page shapes, field-by-field evidence, untested cases and a decision for each candidate read. Leave uncertain mappings disabled. Stop for review before M2.3. No controller experiment or key persistence is part of this procedure.
