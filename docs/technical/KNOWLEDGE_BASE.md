# Knowledge base — Osaio cloud, WS03 camera and the lab work

Everything BombeCam has learned about the Osaio/Nooie/Apeman cloud and the
WS03-class camera, in one place. Dates are when each fact was measured.
Facts are labelled by confidence:

- **Verified** — observed directly, repeatable.
- **Measured** — observed once in the lab; expected to be stable, not proven.
- **Unknown** — not established; do not rely on it.

No credentials, IP addresses, MAC addresses, account names or device serials
appear in this file. Examples use placeholders or documentation ranges.

See also: [FIRMWARE_OTA.md](FIRMWARE_OTA.md) (how a firmware update is
negotiated), [SDCARD_P2P_PLAN.md](SDCARD_P2P_PLAN.md) (what the camera answers
over the existing control channel), [TROUBLESHOOTING.md](TROUBLESHOOTING.md)
(cloud sign-in failures in a running BombeCam).

## 1. The moving parts

| Piece | Where it lives | Notes |
|---|---|---|
| Camera (WS03) | user site, LAN | Client-only device; see §2 |
| `app-eu.osaio.net` | vendor cloud (eu-central-1) | HTTPS API behind a vendor ALB; carries sign-in, device lists, settings |
| `mqtts-eu.osaio.net` | vendor cloud (eu-central-1) | MQTT-style control channel, TCP port 8883, TLS |
| `osaio-eu-16.s3.eu-central-003.backblazeb2.com` | Backblaze B2 | Firmware binaries; anonymous listing denied |
| `bombercam` gateway | user site | This project; speaks to these endpoints on the user's behalf |

**Measured 2026-12:** the camera resolves the control host to the Alibaba NLB
fronting `mqtts-eu.osaio.net`, and the API host to the Alibaba ALB fronting
`app-eu.osaio.net`. The 8883 endpoint presents a certificate issued by a
private CA (`O=Apeman, CN=ApemanCA`, validity ~100 years from 2023), covering
`*.osaio.net`, `*.nooie.com`, `*.nooie.cn`. The 443 endpoint presents a public
CA-issued (WoTrus) `*.osaio.net` certificate. The 8883 chain is therefore what
a fake "cloud" would have to impersonate.

## 2. The camera is a pure client

**Verified** (full TCP port scan 1–10000 plus spot checks above, 2026-12):

- No inbound TCP ports are open. There is no local API, no ONVIF, no RTSP, no
  HTTP, nothing to point at.
- It answers ICMP echo, associates over Wi-Fi only (USB carries power only),
  and holds a persistent outbound connection to the control channel on 8883.
- It queries DNS for the two hostnames above (via a public resolver) and for
  the firmware bucket.
- The control channel is TLS. Small records flow in both directions every
  ~15 s (keepalive); an application record is 26 bytes on the wire, i.e.
  ~9 bytes of plaintext (measured, 2026-12). It pings the gateway between
  those.

Practical consequence: there is no local path in. Anything BombeCam can do runs
**through** the cloud protocol, or not at all — unless the firmware is
modified, which is a hardware project (§6).

## 3. Why cloud sign-in fails, measured end to end

**Measured 2026-12**, by probing the vendor's sign-in endpoints directly:

- `1003` = a required header was missing (sent with an empty `Sign`, or with
  `appid`/`timestamp` absent). It names the missing piece.
- `1004` = `timestamp` outside a ±300 s window. Checked **before** the
  signature.
- `1005` = the generic refusal. It is returned for a wrong password, a wrong
  key, an unknown app ID, and a garbage signature alike. The server **does not
  verify the signature at all** — every sign-in we sent was "rejected" for
  content reasons, not cryptography.
- Endpoints that exist: `web/get-baseurl`, `web/login` (under `v2`). Wrong
  paths and wrong verbs return 404; the app's own call shape (`signType "2"`,
  `TokenHeader` style headers) is required.
- `1004` / `1003` are detectable by construction: the client can always avoid
  them. `1005` carries no discrimination.

Where credentials live: the `appId`/`appSecret` are **not** in the APK; they
are passed in at SDK init. All 21 configuration blobs in the APK were
decrypted; one describes network configuration, none yields a usable pair.
**Unknown:** which `appId`/`appSecret` the vendor currently accepts. No pair
tried so far got past `1005`.

**Consequence:** BombeCam cannot sign in, therefore cameras stay
"Connecting…", therefore there is no control channel, no stream, and no OTA.

## 4. The firmware update path (when sign-in works)

See [FIRMWARE_OTA.md](FIRMWARE_OTA.md). Short version: the app asks the cloud
for `version/hard?model=WS03&uuid=…`, receives `{url | key, version_code, md5,
…}`, then sends `service.StartOTA` over the control channel; progress is
polled via `OTAStatus`. The firmware binary itself is fetched by the camera
itself (the URL/key comes from the cloud). **Status: documented, not
exercised — sign-in is blocked (§3).**

## 5. Lab notes: impersonating the cloud — final outcome (2026-12)

Goal: make the camera believe it is talking to the vendor, to learn the wire
protocol. Method, on a test LAN segment, with the camera and a lab router:

1. On the lab router, NAT the camera's traffic to 8883 to a fake server the
   operator controls, hosted on the router itself (same-LAN hairpin needs a
   source NAT otherwise, and a server behind it was unreliable).
2. The fake server presents a certificate from a self-issued CA. First with an
   arbitrary CA name, then with the exact `ApemanCA` Distinguished Name copied
   from the real certificate (C=CN, L=Shenzhen, O=Apeman, CN=ApemanCA).
3. Result, **measured**: with the arbitrary CA, the camera completed the TLS
   1.3 handshake (ClientHello, Finished, two NewSessionTickets) and then closed
   with an encrypted `close_notify` without sending application data. With the
   `ApemanCA` lookalike, the camera instead aborted **before** Finished with a
   fatal TLS alert `unknown_ca` (alert 48). Both consistent: the camera pins
   the certificate chain by **key**, not by subject name. Only possession of
   the vendor's `ApemanCA` private key (or camera firmware modification) would
   complete the handshake.

**Conclusion:** impersonating the cloud is not feasible on the network path.
The channel is real TLS (confirmed against the real cloud: TLS records, 26
bytes on the wire, ~15 s keepalive), and the camera enforces chain validation.
The hardware path (§6) is the only remaining route to the control channel.

## 6. The hardware path

The only route that does not depend on the vendor answering correctly is
reading the camera itself: open the housing, find the serial (UART) pads or an
SPI flash, dump it, and read out the firmware — stack, keys, and possibly the
pinning list. Status: **not started; needs the tools and an explicit go-ahead.
Opening the case risks bricking the unit.**

## 7. Open questions (in priority order)

1. **Closed 2026-12:** the camera pins the `ApemanCA` chain by key, not by
   name — the fake cloud was rejected with alert 48 (`unknown_ca`) before
   Finished. Network impersonation is not viable.
2. **Closed 2026-12:** the control channel is TLS (confirmed by capture:
   `application_data` records, 26 bytes on the wire, ~15 s cadence, symmetric
   both ways).
3. What app-level protocol does the control channel carry after TLS (MQTT
   with a vendor topic scheme, per the app's `service.*` method map). Only
   answerable with the real channel decryptable (hardware) or via the vendor.
4. Whether the firmware bucket can ever be fetched without cloud credentials
   (assumed no; the listing is denied anonymously).

## 8. Ground rules for this file

- No credentials, tokens, app secrets, server keys — ever.
- No lab addresses, MAC addresses, serials or account names. Use `192.0.2.x`
  / `192.0.2.x`-style placeholders.
- Every claim carries a date and a confidence label; when a fact is replaced,
  edit it, don't append stale copies.
