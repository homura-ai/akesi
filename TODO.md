# akesi transfer fixes

Reproduced on Linux with candidate `a9dfaa38` unless a release is named.

- [ ] **Ship and verify croc relay selection.** The v0.0.1 Linux x64 receiver
  timed out with both an upstream croc 11.7.5 sender and the public web sender.
  For the same pending browser code, v0.0.1 chose `3.getcroc.com` and the
  candidate succeeded on `2.getcroc.com`. Verify both senders against the
  next packaged receiver using the croc code and compare file hashes.
- [ ] **Fix forced direct transfers.** `send --no-local --transport direct`
  timed out dialing Tailcat streams on one host and across a residential
  network and a VPS. The sender reported “refusing files” despite receiver
  acceptance. Verify a direct UDP transfer and an accurate error when direct
  connectivity is unavailable. Keep file data off relays in direct mode.
- [ ] **Fix forced DERP transfers.** With a private loopback relay and
  `send --no-local --transport derp`, the receiver timed out dialing Tailcat
  streams. Verify delivery over DERP independently of auto mode, which
  successfully fell back to the akesi relay.
- [ ] **Fix local discovery.** Start `akesi --local send FILE`. On the same
  Linux host, a `--local` receiver immediately reported “found no relay
  addresses” and a default receiver timed out on a public relay. Explicit
  `--ip` worked. Verify discovery on one host and between two LAN devices,
  including a custom sender port.
- [ ] **Handle Cloudflare challenges and disabled storage.** Public GET and
  HEAD requests to `https://akesi.meowc.at/` returned HTTP 403 with
  `cf-mitigated: challenge` while Chromium worked. The CLI printed challenge
  HTML during `akesi store`. Check access for supported CLI endpoints and
  provide actionable errors for challenges and disabled storage separately.
  The public origin has storage disabled. Verify uploads on an enabled origin.
- [ ] **Keep clipboard delays from blocking invitations.** On Linux with
  `wl-copy`, `akesi send --qr FILE` stalled before showing the code.
  `--disable-clipboard` printed it promptly. Verify the code, URL and QR
  appear promptly even when the clipboard helper hangs.
- [ ] **Preserve piped bytes in a shared working directory.** Pipe a file
  into `akesi send` and receive with `akesi --yes --stdout` in the same
  directory. The receiver reported “Already up to date” for the sender's
  temporary file and wrote zero bytes. Compare stdout with the input in
  both shared and separate directories.
