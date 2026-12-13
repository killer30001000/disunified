# Marvelous UniFi Bridge — roadmap and verification

**PRIVATE · HomeLab · M2.3b session and syntax validation · 2026-12-13**

M0 through M2.3b were accepted. Fork main merged M1 in PR #1 and M2.1 in [PR #2](https://github.com/killer30001000/disunified/pull/2) at `fb1acfc3f3fd6470355a059ede6aba1fee0ad1ec`. All [M2.2](HARDWARE-EVIDENCE.md) and [M2.3b](SESSION-EVIDENCE.md#local-conditions) observation windows have ended. Further device access, adoption, deployment and configuration changes remain outside scope.

## M1 baseline

Tested the clean source at [041a5e4c04d46dd619b54e3f6c9d1d9955f0620f](https://github.com/TechBlueprints/disunified/commit/041a5e4c04d46dd619b54e3f6c9d1d9955f0620f) on Linux amd64. Compared with [CI](../../.github/workflows/ci.yml). Build artifacts stayed outside the checkout. The Go tests generated Python bytecode under the SONiC driver, removed after testing.

| Check | Observed result |
|---|---|
| `go version` | Initially failed with `Go: Unknown option: version` from the default executable. Used the official Go 1.26.12 Linux amd64 archive outside the checkout after verifying the published SHA-256. Result `go version go1.26.12 linux/amd64`. |
| `go mod verify` | Passed before tests and again after dependencies downloaded. Output `all modules verified`. |
| `go test ./...` | Exit 0. 24 packages reported OK. `internal/powerevent` has no test files. The longest reported packages were `internal/drivers/sonic` (367.037 s) and `internal/informloop` (196.917 s). |
| `go vet ./...`, `go build ./...` | Both passed. |
| Static binary | Passed with `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.buildVersion=ci" -o /tmp/m1cli ./cmd/disunified`. The binary was statically linked. `-build-version` returned `ci`, `-list-drivers` listed nine entries and `-list-models` exposed the catalogue. No TP-Link driver exists at this revision. |
| Repository checks | `scripts/check-site-info.sh`, `scripts/check-site-info_test.sh`, `python3 scripts/sanitize-controller_test.py` and `python3 scripts/sanitize-sonic_test.py` passed. |
| Docker Buildx | A clean `git archive HEAD` build with the stock [Containerfile](../../Containerfile) failed at line 21 during `go mod download`. The builder could not verify the TLS issuer for proxy.golang.org while fetching the snappy module. Retry passed with a temporary Containerfile stream mounting the host CA bundle as a BuildKit secret during that step and setting `SSL_CERT_FILE`. TLS verification stayed enabled. No repository edit. The resulting local image passed `-build-version` and `-list-drivers` with networking disabled. |
| Debian package | Additional amd64 check from the archive with `VERSION=0.0.0+m1`. Under umask 0077, `dpkg-deb` refused control directory mode 0700 (exit 2). Repeating `scripts/build-deb.sh amd64` with process-local umask 0022 passed, including `dpkg-deb -I` and `-c`. No installation. |

These are upstream baseline results. No new driver, device fixture, race run, ARM build, TrueNAS deployment, app test or live controller test was performed. Public vendor documentation requests returned 403 as noted in [compatibility](COMPATIBILITY.md). Neither the external reference nor the existing suite proves target compatibility.

## Milestones and acceptance

| Milestone | Outcome required to close |
|---|---|
| M0 — Project planning | Completed per brief. |
| M1 — Architecture & discovery | Four English plans, source and license record, baseline with limitations, design and unresolved decisions. Accepted. |
| M2 — Read-only TP-Link driver | In progress. Real scrubbed evidence, reliable identity, eight accurate ports, verified available counters, no writer interfaces or forbidden calls. Collection only. |
| M2.1 — Read-only driver foundation | Accepted and merged. Original synthetic fixtures and loopback tests only. Registration withheld. |
| M2.2 — Hardware validation | Accepted. [Owner observations](HARDWARE-EVIDENCE.md) confirm the chassis, firmware, HTTP form and login, seven system fields, initial port read, six arrays of ten integers, eight UI rows and three actual-mode codes. The build-specific scrubber covers reviewed metadata for these three views only. M2.1 cannot parse either observed object. Session details, exact system syntax and unobserved modes remain open. Statistics stay disabled. Follow [the local procedure](HARDWARE-VALIDATION.md) under a fresh authorization for any further observation. |
| M2.3a — Firmware-aware offline collector | Accepted and merged in [PR #4](https://github.com/killer30001000/disunified/pull/4) at `3df919d26a864559f02f0e6df4418050515ce751`. Offline declaration replay and availability handling only. |
| M2.3b — Local session and syntax validation | [Accepted with partial protocol coverage](SESSION-EVIDENCE.md#acceptance-boundary). Form order, matching post-login display, system declaration boundaries and both public identity literals confirmed. Wire contract, cookie, expiry and full page syntax remain open. No registration. |
| M2.3c — Firmware authentication | Pending a separate decision. The owner prefers a bounded local diagnostic tool that automates checks with one consolidated approval and, if needed, one secure local password entry. Start with offline contract tests and stop on unknown authentication states. Any hardware access requires fresh authorization. |
| M3 — Docker integration | Reproducible pinned fork image and isolated TrueNAS Compose design. Exercise one-shot collection against mocks, nonroot permissions, cancellation, secret handling and recreation without network privileges. No controller traffic. |
| M4 — UniFi adoption & monitoring | Separate authorization after resolving the profile, payload, key custody and controller-side risks. Pass offline replay first. Then, only in an authorized isolated lab, verify pending, adoption, accurate app display, stale/offline transition, recovery and restart with the same identity. No physical writes. |
| M5 — Network topology & VLAN discovery | For each supported read source, add authorized captures and tests for mode, port mapping, tagging and PVID. Prove topology independently. Report unknown when no evidence exists. No VLAN changes. |
| M6 — Optional active management | Separate go/no-go decision, risk model and isolated test hardware. Require a distinct opt-in implementation, bounded scope, diff and idempotence tests, recovery plan and independent review. Preserve the read-only device type. May be skipped. |
| M7 — Open source release & upstream contribution | Owner approval, provenance and license review, complete scrubbing, CI and reproducible evidence. Follow [CONTRIBUTING](../../CONTRIBUTING.md) with an approved issue first, focused branch and PR, updated support matrix, feature map and driver guide. No private plans or site data in a public contribution. No direct merge to main. |

## M2.1 verification record

Tested locally on Linux amd64 on branch `marvelous/m2.1-driver-foundation` based on `81d1bfe`. Upstream requires real captures for contributions. This private milestone explicitly uses original synthetic data in the package's `testdata/synthetic` directory. It makes no firmware compatibility claim. No new dependency or change to the command, generic model, emulation layer, existing drivers, go.mod or go.sum.

| Check | Observed result |
|---|---|
| Toolchain | System `go version` failed with `Go: Unknown option: version`. Used official Go 1.26.12 outside the checkout after checking the archive against the published SHA-256. `go version go1.26.12 linux/amd64` meets go.mod's 1.26.0 requirement. |
| Build and regression | `go mod download`, `go mod verify`, `go vet ./...` and `go build ./...` passed. `go test ./...` passed on the base (24 packages OK) and with the driver (25 OK, including 24 cached results). `internal/powerevent` has no tests. Removed generated SONiC bytecode. |
| Driver | Initial parser test compilation failed on the intentionally missing implementation. Passed after implementation. Final `go test -race -shuffle=on -count=5 -coverprofile=coverage.out ./internal/drivers/tplink-easy-smart` passed using a temporary profile outside the checkout. 18 top-level tests, 98.4% statement coverage. The parser, policy predicate and session functions reached 100% in this run. |
| Security | Repository scanner (whole tree and staged), `scripts/check-site-info_test.sh`, `python3 scripts/sanitize-controller_test.py` and `python3 scripts/sanitize-sonic_test.py` passed. Python runs existing CI checks only. Clean gofmt and whitespace checks. |
| Command | Built the CLI outside the tree. `-list-drivers` listed the nine existing drivers. Flag and YAML `-collect-once` with a loopback URL and synthetic configuration both returned exit 1, unknown driver, as required. YAML without credentials or an auth exception failed generic validation first. No successful CLI collection or service run for this driver. |
| Presentation | `-list-models` listed ten eight-port candidates. The [temporary stub probe](COMPATIBILITY.md) initially failed on a missing pending table. The corrected pending and locally simulated managed cases passed. No payload was sent. |
| Limits | No target access, real capture, TP-Link controller replay, adoption, deployment, Docker, TrueNAS or app validation. Existing contract and replay tests cover upstream drivers. The M2.1 negative tests enforce isolation before these paths. |

## M2.2 and M2.3 implementation order after acceptance

1. **Obtain evidence before coding.** Establish the exact model string, region, installed firmware and available authentication options. Use already authorized, sanitized read captures or obtain separate permission for collection in a lab. No existing TP-Link fixtures were found. Do not manufacture responses from SDK tests. If evidence is missing, leave the affected support claim open.
2. **Prepare the fixture set.** Extend the [build-specific scrubber](../../scripts/sanitize-tplink-easy-smart.py) only for independently reviewed structures. Require independent review and explicit owner approval before importing any reconstructed subset under `docs/fixtures/tplink-easy-smart-<version>/`. Keep session evidence value-free. Pair link state and any separately authorized counter samples with independent UI observations. Record gaps without triggering failures or changing ports. Offline work is scoped to M2.3. Registration and live work remain deferred.
3. **Write failing tests first.** Specify the [neutral mapping](ARCHITECTURE.md) and [approved request set](COMPATIBILITY.md). Establish snapshot expectations and the absence of all write methods. Test driver registration collisions and CLI/YAML service refusal before general availability.
4. **Build the isolated collector.** In `internal/drivers/tplink-easy-smart/`, separate driver registration and validation, session transport, bounded literal parser and snapshot assembly. Keep vendor code here. No endpoint discovery, scripting engine, switch writes, controller client or additional runtime. Confirm context cancellation and cleanup with the mock server.
5. **Address missing data explicitly.** Design the smallest optional neutral observation metadata and safe collection output. Prove byte-for-byte or semantic compatibility for existing drivers as appropriate. Do not emit unknown counters as zero. If statistics cannot be validated, omit them and record the coverage gap. If carrier cannot be distinguished from administrative state, M2 remains incomplete.
6. **Wire and prove.** Add only the necessary command registration and generic collection-only protection. Verify `-list-drivers` and `-collect-once` against loopback fixtures, including failure exits. Keep the profile suggestion advisory and flag unsupported automatic matches. Verify unchanged behaviour for existing drivers. Update the driver documentation and test evidence without claiming live support.

### Test matrix for M2 and M4

| Layer | Acceptance checks |
|---|---|
| Unit and parser | Supported hardware and build, malformed or duplicate variables, missing fields, bounds, integer overflow, escaped strings, documented padding, unknown speed codes, disabled versus down, eight stable indexes, counter reset, genuine zero versus absent. Fuzz from scrubbed captures. Never evaluate script code. |
| Fixture | Reproduce each permitted page from one firmware-specific set. Compare startup with subsequent polls. Reject wrong device, unexpected count, inconsistent MAC or incompatible schema. A change of firmware requires a new reviewed fixture set. |
| Mock HTTP | Use `httptest.Server` on loopback with an exact request recorder and controlled clock. Check cookie reuse, expiration before and during a poll, login HTML with status 200, denial, repeated expiry, refused redirects, timeout, cancellation, truncated and oversized replies, concurrent calls and cleanup. Use captured protocol bodies. Derive faults by truncation, delay or transport errors. |
| Driver and command | Test the concrete device method allowlist and all exclusions in [security](SECURITY.md). Run first with absent control, then off, all and subsets, with initial changes allowed and seeding toggled. Invalid service attempts must stop before controller I/O. Inspect outputs for secret leakage. |
| Offline integration | Use [contract tests](../../internal/device/contract_test.go) and [replay tests](../../internal/informloop/replay_test.go) with existing scrubbed controller evidence. Drive the collector through the test harness without opening service mode. Include adoption, stored and pending pushes, repeated pushes, failed inform, restart, locate, reboot, upgrade, reset, port and VLAN requests where evidence exists. Assert zero attempted mutation, including GETs, and zero REST calls. Mark gaps where captures are missing. |
| Regression | Require `go mod verify`, `go vet ./...`, `go test ./...`, focused `go test -race` for driver and integration packages, static builds, scrubber tests and site checks. Preserve all prior fixture contracts. |
| M4 presentation | Decode fresh, stale, post-provision and resumed informs. Test omission of unavailable metrics and profile defaults across controller versions. Verify app and controller records separately. Exercise loss of switch access, controller access and container termination independently. Measure offline delay and verify unchanged forwarding and configuration in a separately authorized lab. |

## Open decisions

- **Before M2 support can be claimed**, which sanitized firmware-specific captures establish login, carrier and packet layout? Can a least-privilege account be used without evicting an operator?
- **Before M3 deployment**, can the target use authenticated TLS and can TrueNAS inject secrets without storing them in Compose or exposing them through inspection?
- **Before M4**, which Network and app versions are installed? Can a compatible profile and truthful payload be demonstrated? Is protected external key custody authorized? How will management reachability survive possible client reservation and DNS loss?
- **Before distribution**, what rights apply to any proposed third-party material, and which evidence may be published? An independent implementation with original tests avoids depending on disputed SDK terms.

The collector is a viable next step subject to evidence. End-to-end UniFi monitoring remains conditional. Failure to resolve an M4 requirement leaves a usable local collector and keeps adoption disabled.

## M2.3a offline review · 2026-12-13

Based on [PR #3](https://github.com/killer30001000/disunified/pull/3)
at 6df1994d19292a724193c850a3a38f078c1c8f85. The private reconstruction
is separate from upstream capture fixtures. No support matrix promotion.
Stop for owner review before [local session validation](SESSION-VALIDATION.md).
The next evidence needed is the system read and its literal syntax, plus
a safe way to establish authentication and expiry without recording secrets.
Statistics need independent passive-read approval and mapping evidence.
No M3, M4 or M5 work is enabled by this checkpoint.
