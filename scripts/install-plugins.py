#!/usr/bin/env python3
"""Install the plugins listed in opnsense-plugins.txt on the QEMU-booted VM.

Runs the same script as System > Firmware > Plugins, which also registers the
plugin in config.xml. It refuses to install plugins on an outdated core, so
run upgrade-opnsense.py first.
"""

import importlib
import pathlib
import sys

# import_module because of the hyphen in the file name
guest_exec = importlib.import_module("upgrade-opnsense").guest_exec

PLUGINS_FILE = pathlib.Path(__file__).parent / "opnsense-plugins.txt"


def main():
    plugins = [
        line.strip()
        for line in PLUGINS_FILE.read_text().splitlines()
        if line.strip() and not line.startswith("#")
    ]
    failed = []
    for plugin in plugins:
        print(f"Installing {plugin}...", flush=True)
        _, out, err = guest_exec("/usr/local/opnsense/scripts/firmware/install.sh", [plugin], max_wait_s=600)
        print(out)
        if err:
            print(f"[stderr] {err}", file=sys.stderr)
        # install.sh exits 0 even when it refuses, so check the package itself.
        code, _, _ = guest_exec("/usr/sbin/pkg", ["info", "-e", plugin], max_wait_s=30)
        if code != 0:
            failed.append(plugin)
    if failed:
        sys.exit(f"plugins not installed: {', '.join(failed)}")


if __name__ == "__main__":
    main()
