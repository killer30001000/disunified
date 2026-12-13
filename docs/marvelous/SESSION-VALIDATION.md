# Local session validation checklist

**PRIVATE · HomeLab · M2.3b · No authorization to connect**

Keep the Go client on loopback. This checklist narrows the
[manual procedure](HARDWARE-VALIDATION.md) under the [security controls](SECURITY.md).
See [session evidence](SESSION-EVIDENCE.md) for results. Past windows confer
no permission. Only the owner operates the browser.

1. Confirm the unit, origin, account, absence of competing sessions, exact
   views, time limit and stop conditions locally. Obtain fresh approval.
   The two M2.2 TCP timeouts left HTTPS unknown. Do not retry without a
   new reason and separate approval. Never bypass verification or fall back
   automatically. HTTP on the existing shared path, native scripts at the
   verified origin and administrator access each require explicit consent.
   Leave networking, firewall, switch configuration and cabling unchanged.
2. Use a disposable RAM profile without sync, password saving, persistent
   logs or remote debugging. Check the empty form once. Close developer
   tools before entering credentials and keep them closed through submission.
   Only the owner signs in once. Never capture the payload, headers,
   cookie values, HAR, screenshots or scripts.
3. Compare the resulting System Info view locally with inventory. If visible
   without recording secrets, classify response status, redirect presence,
   success marker, cookie name and scope, Secure, HttpOnly, SameSite and
   declared lifetime. Record only reviewed, value-free metadata. Leave
   unobservable details unknown. A form does not establish wire encoding.
   Stop on unexpected navigation, denial, conflict or any required change.
4. For a separately approved initial system read, compare method, path,
   query absence, encoding, declaration boundaries, quotes, types and
   public model/build spelling. Keep identifiers local. Never replay a
   request. Leave statistics closed. Observe expiry only if spontaneous.
   Never induce failure, displacement, a second login or a retry.
5. Clear temporary entries, discard the profile and notes, let the session
   expire and check passive indicators for disruption. No automated logout.
   Close the dedicated instance and verify normal RAM volume ejection.
   Explicitly end the window at completion, any stop condition or the
   deadline, whichever comes first. Do not generate verification traffic.
   Review the gaps before designing a separate firmware session policy.
   If a needed detail cannot be established safely, keep automation blocked.

## What can be reported

Read only what is already visible safely. Keep network recording and
Preserve log off. Do not open a view that would expose a cookie value,
request body or full header. Do not fetch source, reload, use the console,
copy scripts or export browser data. Stop on uncertainty, identity mismatch,
unexpected method, field, parameter, destination or redirect, denial,
session contention, a change prompt or signs of disruption.

| Surface | Local comparison | Limit |
|---|---|---|
| Empty form | Method, action, declared encoding, ordered control names and an independently visible public submit value | A button caption need not be its value. Declaration order and encoding cannot establish transmitted bytes. |
| Login and session | Independently visible method, path, status, media type, redirect presence and static indicators. If values are hidden, compare cookie count, name, scope category, path, Secure, HttpOnly, SameSite, persistence and declared lifetime. | Never report a domain, redirect target, expiry timestamp or cookie contents. A single observation cannot prove renewal. |
| System Info | Count an automatic display as the initial view. Only use ordinary menu navigation once if the view has not loaded and is separately approved. Distinguish method, path, query presence, status, media type and charset from the loaded document. | Do not infer request metadata from a frame address or a decoded document. Do not recreate a missed request. |
| Loaded declarations | Check keyword, name, assignment, braces, key and string quoting, arrays, order, separators, trailing comma, semicolon, visible escaping and adjacent declarations. Compare only the two public literals exactly, including spaces, case and punctuation. | A single shape cannot establish optionality, an escape algorithm or the original byte encoding. Exclude private values and unrelated code. |
| Optional initial Port Setting | Only with separate scope and a remaining syntax question. Compare the count and object declaration boundaries and delimiters once. | No row data, statistics, changes, additional reads or repeated mapping exercise. |
| Spontaneous expiry | If it occurs, distinguish a returned form, status, redirect, static markers and observable cookie invalidation. End observation. | No forced timeout, failure, displacement, second sign-in or assumption about server expiry after cleanup. |

Use only reviewed summaries without private values. The M2.2 profile
accepts only its three documented metadata shapes. The separate
[M2.3b profiles](SESSION-EVIDENCE.md#evidence-handling) cover the empty
form order and the limited comparison of the public system identity.
Never supply a trace to a scrubber.
