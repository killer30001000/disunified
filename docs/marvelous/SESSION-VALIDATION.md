# Local session validation proposal

**PRIVATE · HomeLab · M2.3 · No authorization to connect**

Both M2.2 windows expired. Keep the Go client on loopback. This checklist
is for a future owner-operated observation under the
[manual procedure](HARDWARE-VALIDATION.md) and [security controls](SECURITY.md).

1. Confirm the unit, origin, account, absence of competing sessions, exact
   views, time limit and stop conditions locally. Obtain fresh approval.
   Resolve TLS trust first. Stop on uncertainty. Never bypass verification
   or fall back automatically. HTTP exposure, native scripts and administrator
   access each require an explicit risk decision before use.
2. Use a disposable RAM profile without sync, password saving, persistent
   logs or remote debugging. Check the empty form once. Close developer
   tools during credential entry. Only the owner signs in once. Never
   capture the payload, headers, cookie values, HAR, screenshots or scripts.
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
   Review the gaps before designing a separate firmware session policy.
   If a needed detail cannot be established safely, keep automation blocked.

The M2.2 scrubber accepts only its three documented metadata shapes.
New session observations require separate review. Never feed it a trace.
