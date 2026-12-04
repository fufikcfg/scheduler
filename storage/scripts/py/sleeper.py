#!/usr/bin/env python3
"""Спит заданное число секунд, периодически печатая прогресс.

Проверяет длинные запуски и снятие по timeout_seconds планировщика.
"""

import argparse
import sys
import time


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--seconds", type=float, default=10.0, help="сколько спать")
    parser.add_argument(
        "--step", type=float, default=5.0, help="шаг печати прогресса, секунды"
    )
    args = parser.parse_args()

    if args.seconds < 0 or args.step <= 0:
        print("seconds must be >= 0 and step must be > 0", file=sys.stderr)
        return 2

    deadline = time.monotonic() + args.seconds
    done = 0.0
    while True:
        rest = deadline - time.monotonic()
        if rest <= 0:
            break
        time.sleep(min(args.step, rest))
        done = args.seconds - max(deadline - time.monotonic(), 0.0)
        print(f"slept {done:.0f}/{args.seconds:.0f}s", flush=True)

    print(f"done: slept {args.seconds:.0f}s")
    return 0


if __name__ == "__main__":
    sys.exit(main())
