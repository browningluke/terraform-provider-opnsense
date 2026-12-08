#!/usr/bin/env python3
"""Upgrade the QEMU-booted OPNsense VM to the latest patch level of its series.

The bsd.ac qemu images ship the base release (26.1, 26.7). Patch releases fix
API bugs the tests hit (for example /api/firewall/d_nat/addRule returned 500 on
26.1 base), so apply them before tests.

Commands run through the QEMU guest agent. The workflow starts the VM and
waits a fixed time, but boot time varies between runners, so wait for the agent
to answer before sending anything.
"""

import base64
import json
import os
import select
import socket
import ssl
import sys
import time
import urllib.error
import urllib.request

QEMU_GA_SOCKET = os.environ.get("QEMU_GA_SOCKET", "/tmp/qemu-virtserialport.sock")


def send(command, timeout=10):
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as client:
        client.settimeout(timeout)
        client.connect(QEMU_GA_SOCKET)
        client.sendall((json.dumps(command) + "\n").encode())
        chunks = b""
        while True:
            ready, _, _ = select.select([client], [], [], timeout)
            if not ready:
                break
            chunk = client.recv(8192)
            if not chunk:
                break
            chunks += chunk
            if b"\n" in chunk:
                break
        return chunks.decode().strip()


def start_exec(path, args, attempts=10):
    """Start a command through the guest agent and return its PID.

    An agent that is still starting, or busy, can answer with nothing or with
    an error. Retry instead of failing on the first bad reply.
    """
    last = ""
    for attempt in range(attempts):
        try:
            last = send({
                "execute": "guest-exec",
                "arguments": {"path": path, "arg": args, "capture-output": True},
            })
            return json.loads(last)["return"]["pid"]
        except (json.JSONDecodeError, KeyError, socket.error, OSError) as exc:
            print(f"guest-exec {path}: no usable reply ({exc!r}, got {last!r}); retry {attempt + 1}/{attempts}",
                  file=sys.stderr, flush=True)
            time.sleep(6)
    sys.exit(f"guest agent never started {path}; last reply {last!r}")


def guest_exec(path, args, max_wait_s=900):
    pid = start_exec(path, args)
    deadline = time.monotonic() + max_wait_s
    data = {}
    while time.monotonic() < deadline:
        time.sleep(5)
        try:
            data = json.loads(send({
                "execute": "guest-exec-status",
                "arguments": {"pid": pid},
            })).get("return", {})
        except (json.JSONDecodeError, socket.error, OSError):
            continue
        if data.get("exited"):
            break
    out = base64.b64decode(data.get("out-data", "")).decode("utf-8", errors="replace")
    err = base64.b64decode(data.get("err-data", "")).decode("utf-8", errors="replace")
    code = data.get("exitcode", -1)
    return code, out, err


def ping():
    try:
        resp = send({"execute": "guest-ping"}, timeout=3)
        return resp == '{"return": {}}'
    except (socket.error, OSError):
        return False


def wait_for_agent(max_wait_s=180):
    deadline = time.monotonic() + max_wait_s
    while time.monotonic() < deadline:
        if ping():
            return True
        time.sleep(3)
    return False


def main():
    print("Waiting for the QEMU guest agent...", flush=True)
    if not wait_for_agent(max_wait_s=600):
        sys.exit("QEMU guest agent did not answer within 10 minutes; the VM probably failed to boot")

    print("Refreshing pkg repository...", flush=True)
    code, out, err = guest_exec("/usr/sbin/pkg", ["update", "-f"], max_wait_s=180)
    print(f"pkg update exit={code}")
    if out:
        print(out)
    if err:
        print(f"[stderr] {err}", file=sys.stderr)

    # Upgrade everything, until pkg has nothing left. When pkg hits a conflict
    # (26.7.11 replaced openssl35 with openssl) it re-solves and silently drops
    # part of the plan, php85 and openssl among them; that VM stops in
    # single-user mode on its next boot.
    for attempt in range(3):
        print(f"Upgrading all packages (pass {attempt + 1})...", flush=True)
        code, out, err = guest_exec("/usr/sbin/pkg", ["upgrade", "-y"], max_wait_s=900)
        print(f"pkg upgrade exit={code}")
        if out:
            print(out)
        if err:
            print(f"[stderr] {err}", file=sys.stderr)
        if code != 0:
            break
        # pkg upgrade -n exits 1 while upgrades are still pending
        pending, out, _ = guest_exec("/usr/sbin/pkg", ["upgrade", "-n"], max_wait_s=120)
        if pending == 0:
            break
        print(f"packages still pending:\n{out}", flush=True)
    else:
        sys.exit("packages still pending after 3 pkg upgrade passes")
    if code != 0:
        # Fall back to opnsense-update with no flags (default is firmware update)
        print("pkg upgrade failed; trying opnsense-update -p (firmware patch)...", flush=True)
        code, out, err = guest_exec("/usr/local/sbin/opnsense-update", ["-p"], max_wait_s=600)
        print(f"opnsense-update -p exit={code}")
        if out:
            print(out)
        if err:
            print(f"[stderr] {err}", file=sys.stderr)
        if code != 0:
            sys.exit(f"both pkg upgrade and opnsense-update failed; last exit={code}")

    print("Verifying new version...", flush=True)
    code, out, _ = guest_exec("/usr/local/sbin/opnsense-version", [], max_wait_s=20)
    print(f"opnsense-version exit={code} output={out.strip()}")

    target = os.environ.get("OPNSENSE_TARGET_PATCH")
    if target and target not in out:
        sys.exit(
            f"upgraded to {out.strip()!r} but expected {target}. "
            "OPNsense released a new patch: verify the test suite against it, "
            "then bump the target patch for this release in "
            ".github/workflows/build-opnsense-image.yml and the workflow that "
            "calls build-opnsense-image-reusable.yml."
        )

    # Boot the upgraded system once here, so a broken image fails this job
    # instead of every test shard, and first-boot work is done before caching.
    print("Rebooting the upgraded VM...", flush=True)
    start_exec("/sbin/shutdown", ["-r", "now"])
    deadline = time.monotonic() + 180
    while ping() and time.monotonic() < deadline:
        time.sleep(2)
    if not wait_for_agent(max_wait_s=600):
        sys.exit("guest agent did not answer within 10 minutes of the reboot; the upgraded image does not boot")
    print("Guest agent is back; waiting for the web UI...", flush=True)
    url = f"https://127.0.0.1:{os.environ.get('OPNSENSE_WEB_PORT', '8443')}/"
    ctx = ssl._create_unverified_context()  # the VM's self-signed cert
    deadline = time.monotonic() + 300
    while True:
        try:
            with urllib.request.urlopen(url, context=ctx, timeout=10) as resp:
                print(f"web UI answered HTTP {resp.status}", flush=True)
                break
        except (urllib.error.URLError, OSError) as exc:
            if time.monotonic() > deadline:
                sys.exit(f"web UI did not answer within 5 minutes of the reboot: {exc!r}")
            time.sleep(5)


if __name__ == "__main__":
    main()
