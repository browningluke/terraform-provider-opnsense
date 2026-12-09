#!/usr/bin/env python3

import base64
import socket
import json
import os
import select
import sys
import time

QEMU_GA_SOCKET = os.environ.get("QEMU_GA_SOCKET", "/tmp/qemu-virtserialport.sock")

# How long to wait for opn-apikey to finish, and how often to ask the guest agent.
MAX_WAIT_S = 120
POLL_INTERVAL_S = 1


def fail(message):
    # stderr goes to $GITHUB_OUTPUT, so failures go to stdout (the job log). A
    # guest-exec-status reply holds the API key and secret: never echo a reply.
    print(f"ERROR: {message}", flush=True)
    sys.exit(1)


def send_qemu_command(command, socket_path, what, timeout=5):
    # Returns raw reply bytes. A socket error shows only the local exception.
    try:
        with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as client:
            client.settimeout(timeout)
            client.connect(socket_path)
            client.sendall((json.dumps(command) + "\n").encode("utf-8"))

            response = b""
            while True:
                ready, _, _ = select.select([client], [], [], timeout)
                if not ready:
                    raise TimeoutError(f"No response received within {timeout} seconds")

                chunk = client.recv(4096)
                if not chunk:
                    break
                response += chunk
                if b"\n" in chunk:
                    break
            return response
    except (socket.error, TimeoutError, ConnectionRefusedError) as e:
        fail(f"{what}: could not talk to the guest agent at {socket_path}: Error: {e}")


def is_int(value):
    return isinstance(value, int) and not isinstance(value, bool)


def agent_return(command, what):
    raw = send_qemu_command(command, QEMU_GA_SOCKET, what)
    size = f"{len(raw)} bytes, not shown"
    try:
        # Bytes in; invalid UTF-8 is a ValueError, deep nesting a RecursionError.
        reply = json.loads(raw)
    except (ValueError, RecursionError):
        fail(f"{what}: guest agent returned a reply that is not JSON ({size})")
    if not isinstance(reply, dict):
        fail(f"{what}: guest agent reply is not a JSON object ({size})")
    if "error" in reply:
        fail(f"{what}: guest agent returned an error ({size})")
    if not isinstance(reply.get("return"), dict):
        fail(f"{what}: guest agent reply has no 'return' object ({size})")
    return reply["return"]


command_create = {
    "execute": "guest-exec",
    "arguments": {
        "path": "/usr/local/bin/opn-apikey",
        "arg": ["-u", "root", "create"],
        "capture-output": True,
    },
}

# {"return": {"pid": 1234}}
pid = agent_return(command_create, "guest-exec").get("pid")
if not is_int(pid):
    fail("guest-exec reply has no integer 'pid'")

# Rebuilt from the checked pid, so it can never echo reply bytes.
print(f"Command output: '{json.dumps({'return': {'pid': pid}})}'")
print(f"Command executed with PID: {pid}")

command_status = {"execute": "guest-exec-status", "arguments": {"pid": pid}}
deadline = time.monotonic() + MAX_WAIT_S
while True:
    status = agent_return(command_status, "guest-exec-status")
    if status.get("exited"):
        break
    if time.monotonic() >= deadline:
        fail(f"opn-apikey (PID {pid}) did not exit within {MAX_WAIT_S} seconds")
    time.sleep(POLL_INTERVAL_S)

ec, sig = status.get("exitcode"), status.get("signal")
if ec != 0:
    ec, sig = (ec if is_int(ec) else "?"), (sig if is_int(sig) else "-")
    fail(f"opn-apikey failed (exit code {ec}, signal {sig}; err-data not shown)")

try:
    # Missing/non-string: TypeError. Bad base64 or UTF-8: ValueError.
    outdata = base64.b64decode(status.get("out-data"), validate=True)
    decoded_outdata = outdata.decode("utf-8").strip()
    if not decoded_outdata:
        raise ValueError("empty")
except (TypeError, ValueError):
    fail("'out-data' is missing, empty or not valid base64/UTF-8 (not shown)")

print(decoded_outdata, file=sys.stderr)
