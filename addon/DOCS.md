# BombeCam

Local streaming and recording for Osaio cameras, with the Home Assistant integration included.

Supports aarch64 Architecture

Supports amd64 Architecture

Supports armv7 Architecture

## About

BombeCam brings cameras set up with the **Osaio** app — Yoton, GNCC, Wolfang, Surfola and similar brands — onto your own network. It signs in to your Osaio account, streams each camera to **RTSP, HLS and WebRTC**, and serves a local web page for live view and camera controls (pan/tilt, night vision, status light, spotlight, motion and sound detection, push-to-talk). Home Assistant, Frigate and VLC can all consume the streams directly. Nothing is re-encoded and no video is sent anywhere you did not put it.

The add-on also:

- **Records** each stream as fragmented MP4 on the add-on's `recordings` storage, with automatic retention.
- **Installs the Home Assistant integration** (`custom_components/bombecam`) on every start, so after a restart Home Assistant finds it — no terminal, no HACS required.
- Optionally **blocks cloud video**: an in-add-on firewall (`bombecam-net`) can stop the cameras from sending video to Osaio while keeping the app's controls working.

Video and audio are served straight from the camera onto your network; they never transit a third party.

## Requirements

- An **Osaio account** with at least one camera configured.
- The Osaio app login for that account (email + password).
- Wired or Wi-Fi access to the same network as the cameras.

## Installation

1. Go to **Settings → Add-ons → Add-on store → ⋮ → Repositories** and add `https://github.com/oxi-git/BombeCam`.
2. Install **BombeCam**.
3. Set **Admin name** and **Admin password** (used by the Home Assistant integration and the web page), then set **Email** / **Password** for your Osaio account.
4. Start the add-on.
5. Restart Home Assistant, then go to **Settings → Devices & services → Add integration → BombeCam** and follow the form (the API token is provisioned automatically).

## Configuration

All options can be changed after installation; the add-on re-reads them on start.

| Option | Description |
|---|---|
| Admin name / Admin password | Administrator for the BombeCam web UI and the integration. |
| Email / Password | Osaio account used to find and control the cameras. |
| Country calling code | The dialing code of the Osaio account's country (e.g. `39`, `44`, `1`) — **not** a region (`eu` is rejected). Leave empty to infer it from the host timezone. |
| Cameras to stream | Comma-separated camera IDs from the authenticated discovery. Leave empty to start no streams. |
| Listen address / port | Where the web UI and API listen. Keep `0.0.0.0:8654` so the integration can reach it. |
| Control transport | `cloud` (default, stable) or `mqtt` (experimental; needs a local Mosquitto). |
| Record streams locally | Keep every stream as fragmented MP4 under `recordings`. |
| Retention days | Delete recordings older than this. `0` keeps everything. |
| Block cloud video on this host | Run the camera firewall inside the add-on. See below. |
| Camera MACs | `NAME=MAC` pairs for the firewall, e.g. `front door=AA:BB:CC:DD:EE:FF`. |
| Osaio region (firewall) | Which Osaio servers the firewall lets through. Empty = default region. |
| Also block stream setup | Blocks Osaio's stream-setup server too; most cameras then cannot start even local streams. Leave off. |
| Route the camera network to the LAN | For a Home Assistant OS box that is the router for a separate camera Wi-Fi: the camera network reaches the LAN and its own internet connections stay masqueraded, while everything else to the internet stays blocked. Needs **Camera subnet** set; the interface facing the camera network is detected from it. |
| Address for other devices | LAN address of this host (e.g. `192.168.1.12`) used in stream URLs handed to other devices. Empty = `127.0.0.1`. |
| Extra hostnames | Comma-separated extra names the gateway answers to (e.g. `bombecam.home.arpa`). |
| Install the Home Assistant integration | Copy the integration into `custom_components` on every start. Leave on unless you manage it via HACS. |

## Blocking cloud video

The add-on can keep the cameras on your network and stop them sending video to Osaio, while the app's controls keep working.

1. Enable **Block cloud video on this host**.
2. In **Camera MACs** write `NAME=MAC`, for example `portoncino=A0:CA:4A:01:D2:75` (the camera's Wi-Fi MAC, not the Osaio ID).
3. Save. The log prints `camera firewall starting for ...`.

If **Camera MACs** is left empty the firewall does not start. If it was set once and is later cleared (for instance by a restore of the add-on options), the add-on falls back to the camera list saved in `/data/bombecam-net/state.json` instead of silently running without protection; the log says which cameras it used.

The firewall loads `nftables` rules into the host's network namespace — that is why the add-on asks for `NET_ADMIN` and `NET_RAW`. The rules stay in the kernel across restarts, so cameras are never briefly unblocked. Disabling the option or uninstalling the add-on removes them. The **Firewall** page of the web UI shows whether the rules are applied and on which backend.

### Home Assistant as the camera network's router

If the cameras live on their own Wi-Fi/VLAN and this Home Assistant OS machine routes it (for example a separate IoT access point whose gateway is Home Assistant), two extra things are needed and both are one option: **Route the camera network to the LAN** (`host_lan_forwarding`). Enable it together with **Camera subnet** (for example `192.168.99.0/24`); the interface facing the camera network is detected from the subnet. With it on, the add-on renders, alongside its usual rules:

- an allow rule set so the camera network reaches the home LAN (and is reached from it), and
- return-path NAT (masquerade) out the default-route interface, so the cameras can use the Osaio's allowlisted servers,

and forces IPv4 forwarding on in the kernel. Both survive add-on and host reboots; they are part of the same nftables transaction the firewall re-applies on every start.

Everything not allowlisted stays dropped: the camera network is not given a route to the internet, it only reaches the Osaio servers the firewall allows, and devices on it cannot reach anywhere else. Without this option the cameras cannot be reached from the LAN at all — that is the default, and it is wrong for a host that routes the camera subnet.

## Naming the add-on's web page

The gateway rejects requests whose `Host` it does not recognise (DNS-rebinding defence). It knows only `localhost`, `127.0.0.1` and IP literals by default: opening `http://bombecam.home.arpa/` without telling it answers

```json
{"error":"forbidden_host","message":"Host header rejected by local security boundary"}
```

Add the name under **Extra hostnames** (e.g. `bombecam.home.arpa`). IP addresses keep working either way.

## Ports used (host network)

| Port | Service |
|---|---|
| 8654 | BombeCam web page and API |
| 8653 | Local firewall API (loopback only) |
| 8554 | RTSP |
| 8888 | HLS |
| 8889 | WebRTC (TCP) |
| 8189 | WebRTC (UDP) |
| 9997 | MediaMTX API (loopback only) |

## Updating

Updates come from the Supervisor: **Settings → Add-ons → BombeCam → Update**. If a manual BombeCam stack is still running on the same machine (`bombecam-gateway`, `bombecam-mediamtx`…), stop it first: both use ports 8654/8554/8888/8889 and with host networking the second one cannot start.

## Troubleshooting

| Problem | What to check |
|---|---|
| Add-on won't start | Add-on log; make sure no other BombeCam instance is running (ports busy). |
| No camera found | Osaio email/password correct? Re-run discovery from the web page. |
| `invalid_auth` in Home Assistant | Admin name/password wrong; the integration re-authenticates with a new token. |
| Camera listed but no stream | Start the stream from the web page first, then refresh Home Assistant. |
| No recordings | `Record streams locally` enabled? `Retention days` not already deleting them? |

## Support

- Issues: <https://github.com/oxi-git/BombeCam/issues>
- Source and documentation: <https://github.com/oxi-git/BombeCam>

BombeCam is an independent project and is not affiliated with Osaio, Yoton, GNCC, Wolfang or Surfola. Use it with the cameras you own on your own network.
