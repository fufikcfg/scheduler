#!/usr/bin/env python3
"""Печатает одну JSON-строку с псевдометриками. Имитирует сборщик метрик."""

import argparse
import json
import random
import sys
import time


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--series", default="soak", help="имя серии метрик")
    parser.add_argument(
        "--min-value", type=float, default=0.0, help="нижняя граница значения"
    )
    parser.add_argument(
        "--max-value", type=float, default=100.0, help="верхняя граница значения"
    )
    args = parser.parse_args()

    if args.min_value > args.max_value:
        print("min-value must be <= max-value", file=sys.stderr)
        return 2

    random.seed(time.time_ns())
    payload = {
        "series": args.series,
        "ts": int(time.time()),
        "cpu": round(random.uniform(args.min_value, args.max_value), 2),
        "mem": round(random.uniform(args.min_value, args.max_value), 2),
        "disk": round(random.uniform(args.min_value, args.max_value), 2),
    }
    print(json.dumps(payload, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
