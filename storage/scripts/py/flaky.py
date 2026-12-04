#!/usr/bin/env python3
"""Случайно падает с заданной вероятностью. Проверяет обработку FAILED в планировщике."""

import argparse
import random
import sys
import time


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--fail-rate",
        type=float,
        default=0.3,
        help="вероятность падения, 0..1 (по умолчанию 0.3)",
    )
    args = parser.parse_args()

    if not 0.0 <= args.fail_rate <= 1.0:
        print("fail-rate must be in [0, 1]", file=sys.stderr)
        return 2

    random.seed(time.time_ns())
    roll = random.random()
    if roll < args.fail_rate:
        print(
            f"boom: roll={roll:.3f} < fail-rate={args.fail_rate:.3f}, exiting with 1",
            file=sys.stderr,
        )
        return 1

    print(f"ok: roll={roll:.3f} >= fail-rate={args.fail_rate:.3f}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
