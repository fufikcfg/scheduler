#!/usr/bin/env python3
"""Печатает «я жив»: время, хост, pid и load average. Всегда завершается с кодом 0."""

import argparse
import os
import platform
import socket
import sys
from datetime import datetime, timezone


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--label", default="heartbeat", help="метка в строке вывода")
    args = parser.parse_args()

    try:
        load = "%.2f %.2f %.2f" % os.getloadavg()
    except (OSError, AttributeError):
        load = "n/a"

    now = datetime.now(timezone.utc).isoformat(timespec="seconds")
    print(
        f"[{args.label}] {now} host={socket.gethostname()} "
        f"pid={os.getpid()} python={platform.python_version()} load={load}"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
