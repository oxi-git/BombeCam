#!/usr/bin/env bash
# BombeCam add-on entrypoint: starts MediaMTX, the BombeCam gateway and, when
# enabled, the local camera firewall in the host's network namespace, then
# keeps them alive until the add-on stops.
#
# Options come from /data/options.json, which the Supervisor writes on every
# start and every time the user saves the add-on configuration. It is a flat
# JSON object of strings, numbers and booleans; the base image has no jq and
# no python3, so the option is read out of the text with a pattern.

set -euo pipefail

OPTIONS=/data/options.json

# json_option NAME DEFAULT -> prints the top-level value of NAME, or DEFAULT
# when the key is missing or empty. An option never contains a quote, so the
# value is either quoted or runs to the next comma or closing brace.
#
# grep -o finds that one key-value pair instead of letting sed match from the
# first key to the last: with several options on one line a greedy pattern
# captures nothing and every option silently falls back to its default.
json_option() {
    local name="$1" fallback="$2" match value
    if [ -r "$OPTIONS" ]; then
        match="$(tr -d '\n' < "$OPTIONS" \
            | grep -o "\"${name}\"[[:space:]]*:[[:space:]]*\(\"[^\"]*\"\|[^,}]*\)" \
            | head -1 \
            | sed "s/^\"${name}\"[[:space:]]*:[[:space:]]*//")"
        value="${match#\"}"
        value="${value%\"}"
        value="$(printf '%s' "$value" | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')"
        if [ -n "$value" ]; then
            printf '%s\n' "$value"
            return
        fi
    fi
    printf '%s\n' "$fallback"
}

json_bool() {
    case "$(json_option "$1" "$2")" in
        true|True|TRUE|1|yes|on) echo 1 ;;
        *) echo 0 ;;
    esac
}

ADMIN_NAME="$(json_option admin_name admin)"
ADMIN_PASSWORD="$(json_option admin_password "")"
OSAIO_EMAIL="$(json_option osaio_email "")"
OSAIO_PASSWORD="$(json_option osaio_password "")"
OSAIO_COUNTRY="$(json_option osaio_country "")"
OSAIO_ENROLLED="$(json_option osaio_enrolled "")"
CAMERA_IP="$(json_option camera_ip "")"
CAMERA_SUBNET="$(json_option camera_subnet "")"
HTTP_BIND="$(json_option http_bind 0.0.0.0)"
HTTP_PORT="$(json_option http_port 8654)"
CONTROL_TRANSPORT="$(json_option control_transport cloud)"
MQTT_URL="$(json_option mqtt_url tcp://127.0.0.1:1883)"
STRICT_MANUAL="$(json_option strict_manual false)"
VIDEO_ONLY_DEVICES="$(json_option video_only_devices "")"
TIMEZONE="$(json_option timezone "")"
TIMEZONE_OFFSET="$(json_option timezone_offset "")"
RETENTION_DAYS="$(json_option recording_retention_days 0)"
LOCAL_FIREWALL="$(json_bool local_firewall false)"
CAMERA_MAC="$(json_option camera_mac "")"
OSAIO_REGION="$(json_option region "")"
BLOCK_STREAM_SETUP="$(json_bool block_stream_setup false)"
HOST_LAN_FORWARDING="$(json_bool host_lan_forwarding false)"
LAN_IP="$(json_option lan_ip "")"
ALLOWED_HOSTS="$(json_option allowed_hosts "")"
INSTALL_INTEGRATION="$(json_bool install_integration true)"

# The add-on image carries the Home Assistant integration under
# /opt/bombecam/custom_components. Sync it into the Home Assistant config so
# that installing the add-on is all that is needed; a copy the user installed
# themselves (HACS, manual, a packager) is left alone. The add-on has write
# access to /config because of the \`map: config:rw\` in config.yaml. Home
# Assistant loads the component only at start-up, so a fresh install needs a
# restart of Home Assistant itself before the entities appear.
if [ "$INSTALL_INTEGRATION" = "1" ]; then
    SRC=/opt/bombecam/custom_components/bombecam
    DST=/config/custom_components/bombecam
    MARKER=.bombecam-addon-managed
    if [ ! -d "$SRC" ]; then
        echo "[addon] integration files missing from the image; skipping install"
    elif [ -e "$DST" ] && [ ! -f "$DST/$MARKER" ]; then
        echo "[addon] $DST exists and was not installed by this add-on; leaving it alone"
    else
        rm -rf "$DST"
        mkdir -p /config/custom_components
        cp -a "$SRC" "$DST"
        : > "$DST/$MARKER"
        echo "[addon] BombeCam integration installed into Home Assistant's custom_components; restart Home Assistant to (re)load it"
    fi
fi

CONFIG=/opt/bombecam/mediamtx.yml
if [ "$(json_bool recording_enabled true)" = "1" ]; then
    CONFIG=/opt/bombecam/mediamtx.recording.yml
fi

# MediaMTX writes its recordings here; the gateway serves them from the same
# folder (BOMBECAM_RECORDINGS_DIR) as the per-camera latest recording. The
# profile, the operator tokens, any saved keys and the firewall's saved
# setting live under /data so they survive an add-on update.
mkdir -p /recordings /var/lib/bombecam /data/bombecam-net

# Children are tracked as "name:pid" so the supervisor can name the one that
# exited, and so a later start does not have to renumber the list.
CHILDREN=()

# spawn NAME COMMAND... -> starts the command and remembers its PID.
spawn() {
    local name="$1" pid
    shift
    "$@" &
    # $! must be read before anything else runs: the echo below would
    # otherwise leave a different (or empty) PID in the list.
    pid=$!
    CHILDREN+=("$name:$pid")
    echo "[addon] $name started (pid $pid)"
}

# stop sends SIGTERM to every child, then waits for them. bombecam-net leaves
# its nftables rules in the kernel on purpose, so a restart does not unblock
# the cameras even for a moment.
stop() {
    local entry pid
    trap - TERM INT
    # set -e is on for the start-up checks, but a child that already exited
    # makes kill and wait return non-zero; without this the function aborts
    # halfway and leaves the other children running as orphans.
    set +e
    for entry in "${CHILDREN[@]}"; do
        pid="${entry#*:}"
        kill -TERM "$pid" 2>/dev/null || true
    done
    for entry in "${CHILDREN[@]}"; do
        pid="${entry#*:}"
        wait "$pid" 2>/dev/null || true
    done
}

trap stop TERM INT

echo "[addon] MediaMTX starting with $(basename "$CONFIG")"
spawn mediamtx /usr/local/bin/mediamtx "$CONFIG"

# The gateway publishes into MediaMTX and calls its API; give it a moment so
# the first camera start does not race the RTSP listener.
sleep 1

# OSAIO_COUNTRY is the account's telephone calling code (39, 1, 44...), not
# the Osaio region in the `region` option. It is passed on as configured: the
# gateway treats a value that is not a calling code as unknown and infers the
# country from the host, so a region in the wrong box no longer blocks the
# sign-in, and filtering it here only hid the value it could report on.
export OSAIO_EMAIL OSAIO_PASSWORD OSAIO_COUNTRY OSAIO_ENROLLED
export CAMERA_IP CAMERA_SUBNET
export OSAIO_HTTP="${HTTP_BIND}:${HTTP_PORT}"
export BOMBECAM_ADMIN_NAME="$ADMIN_NAME"
export BOMBECAM_ADMIN_PASSWORD="$ADMIN_PASSWORD"
export BOMBECAM_HEADLESS=true
export BOMBECAM_NO_MEDIAMTX_SUPERVISOR=true
export BOMBECAM_MEDIAMTX_API=http://127.0.0.1:9997
export BOMBECAM_RTSP_PUBLISH_BASE=rtsp://127.0.0.1:8554
export CONTROL_TRANSPORT="$CONTROL_TRANSPORT"
export MOSQUITTO_URL="$MQTT_URL"
export STRICT_MANUAL="$STRICT_MANUAL"
export BOMBECAM_VIDEO_ONLY_DEVICES="$VIDEO_ONLY_DEVICES"
export OSAIO_TIMEZONE="$TIMEZONE"
export OSAIO_ZONE_OFFSET="$TIMEZONE_OFFSET"
export FFMPEG_PATH=/usr/bin/ffmpeg
export BOMBECAM_RECORDINGS_DIR=/recordings
export BOMBECAM_RECORDINGS_RETENTION_DAYS="$RETENTION_DAYS"
# Everything the gateway remembers between restarts, inside the add-on's
# persistent /data folder instead of the home directory.
export BOMBECAM_PROFILE_PATH=/data/bombecam/profile.enc
export BOMBECAM_PROFILE_KEY_FILE=/data/bombecam/profile.key

# The gateway rejects any Host header it does not recognise (a DNS-rebinding
# guard), and only knows the loopback names plus IP literals. Reaching it by
# name, for example http://bombecam.home.arpa/, needs the name listed here or
# every page answers forbidden_host.
if [ -n "$ALLOWED_HOSTS" ]; then
    export BOMBECAM_ALLOWED_HOSTS="$ALLOWED_HOSTS"
fi

# Stream addresses handed to other devices must name the machine, not
# 127.0.0.1: an NVR or a Home Assistant pane cannot reach the add-on's
# loopback. lan_ip is optional, so a single-host install keeps working.
if [ -n "$LAN_IP" ]; then
    export OSAIO_HLS_BASE="http://${LAN_IP}:8888"
    export BOMBECAM_WEBRTC_BASE="http://${LAN_IP}:8889"
    export BOMBECAM_RTSP_CONSUMER_BASE="rtsp://${LAN_IP}:8554"
else
    export OSAIO_HLS_BASE=http://127.0.0.1:8888
    export BOMBECAM_WEBRTC_BASE=http://127.0.0.1:8889
fi

echo "[addon] gateway starting on ${OSAIO_HTTP}"
spawn gateway /usr/local/bin/bombecam-gateway

# The local firewall is optional: without it the cameras keep reaching Osaio
# for everything, and the gateway's Privacy tab reports no local backend.
if [ "$LOCAL_FIREWALL" = "1" ]; then
    # The Supervisor rewrites options.json on every save, so an empty
    # camera_mac does not always mean the user removed it. bombecam-net
    # persists the cameras it last applied in its state file; if one is
    # there we hand over to that instead of silently dropping the firewall.
    if [ -z "$CAMERA_MAC" ] && tr -d ' \n' < /data/bombecam-net/state.json 2>/dev/null | grep -qE '"cameras":\["[^"]*([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}'; then
        echo "[addon] camera_mac is empty; starting the firewall with the cameras saved in /data/bombecam-net"
    elif [ -z "$CAMERA_MAC" ]; then
        echo "[addon] local_firewall is on but camera_mac is empty and no saved camera list exists; not starting the firewall"
    fi
    if [ -n "$CAMERA_MAC" ] || tr -d ' \n' < /data/bombecam-net/state.json 2>/dev/null | grep -qE '"cameras":\["[^"]*([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}'; then
        export BOMBECAM_STATE_DIR=/data/bombecam-net
        [ -n "$CAMERA_MAC" ] && export CAMERA_MAC
        export BOMBECAM_NET_API_HOST=127.0.0.1
        export BOMBECAM_NET_API_PORT=8653
        if [ -n "$OSAIO_REGION" ]; then
            export BOMBECAM_REGION="$OSAIO_REGION"
        fi
        export BOMBECAM_BLOCK_STREAM_SETUP="$BLOCK_STREAM_SETUP"
        if [ "$HOST_LAN_FORWARDING" = "1" ]; then
            if [ -z "$CAMERA_SUBNET" ]; then
                echo "[addon] host_lan_forwarding is on but camera_subnet is empty; the firewall will block cloud video but the camera network will not be forwarded to the LAN"
            else
                # The camera network reaches the LAN and the return path is
                # masqueraded out the WAN interface; the camera -> internet
                # path stays filtered to the Osaio allowlist by bombecam-net.
                export BOMBECAM_HOST_LAN_FORWARDING=1
                export BOMBECAM_MASQUERADE=1
                echo "[addon] camera network will be forwarded to the LAN and masqueraded out the default route"
            fi
        fi
        if [ -n "$CAMERA_MAC" ]; then
            echo "[addon] camera firewall starting for ${CAMERA_MAC}"
        else
            echo "[addon] camera firewall starting from the saved camera list"
        fi
        spawn firewall /usr/local/bin/bombecam-net daemon
    fi
fi

# Wait for the first child to exit, then stop the others. The add-on stays up
# while all of them run, and the Supervisor sees the failure instead of a
# stack that is only half alive.
#
# `wait` returns the child's exit status, so a failing child would make
# set -e abort the script right there, before stop() runs: the other children
# would survive as orphans holding the ports. Hence the `|| STATUS=$?`, which
# both reads the status and keeps errexit quiet.
echo "[addon] supervising ${#CHILDREN[@]} process(es)"
while :; do
    for entry in "${CHILDREN[@]}"; do
        pid="${entry#*:}"
        if ! kill -0 "$pid" 2>/dev/null; then
            STATUS=0
            wait "$pid" 2>/dev/null || STATUS=$?
            echo "[addon] ${entry%%:*} exited (status ${STATUS}); stopping"
            stop
            exit "$STATUS"
        fi
    done
    sleep 2
done
