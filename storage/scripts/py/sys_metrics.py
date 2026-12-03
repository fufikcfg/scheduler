#!/usr/bin/env python3
"""Собирает метрики машины и пишет их в out/<task>/ss.mm.hh_dd.mm.yyyy.log.

По умолчанию работает в цикле с интервалом 30 минут (--interval);
--once — один сбор и выход (режим для запуска из планировщика).

Только stdlib, метрики читаются из /proc (Linux).
"""

import argparse
import os
import shutil
import socket
import sys
import time
from datetime import datetime


def read_loadavg() -> str:
    try:
        return "%.2f %.2f %.2f" % os.getloadavg()
    except OSError:
        return "n/a"


def read_uptime() -> float:
    try:
        with open("/proc/uptime") as f:
            return float(f.read().split()[0])
    except (OSError, ValueError, IndexError):
        return -1.0


def read_cpu_times() -> tuple:
    """(busy, total) в jiffies из первой строки /proc/stat."""
    with open("/proc/stat") as f:
        parts = f.readline().split()[1:]
    values = [int(p) for p in parts]
    idle = values[3] + values[4]  # idle + iowait
    return sum(values) - idle, sum(values)


def read_cpu_percent(sample_sec: float = 0.5) -> float:
    try:
        busy1, total1 = read_cpu_times()
        time.sleep(sample_sec)
        busy2, total2 = read_cpu_times()
        d_total = total2 - total1
        if d_total <= 0:
            return 0.0
        return round(100.0 * (busy2 - busy1) / d_total, 2)
    except (OSError, ValueError):
        return -1.0


def read_meminfo() -> dict:
    info = {}
    try:
        with open("/proc/meminfo") as f:
            for line in f:
                key, _, rest = line.partition(":")
                info[key] = int(rest.split()[0])  # kB
    except (OSError, ValueError, IndexError):
        pass
    return info


def read_net_counters() -> tuple:
    """Суммарные (rx_bytes, tx_bytes) по всем интерфейсам, кроме lo."""
    rx = tx = 0
    try:
        with open("/proc/net/dev") as f:
            for line in f.readlines()[2:]:
                iface, _, rest = line.partition(":")
                if iface.strip() == "lo":
                    continue
                fields = rest.split()
                rx += int(fields[0])
                tx += int(fields[8])
    except (OSError, ValueError, IndexError):
        pass
    return rx, tx


def count_processes() -> int:
    try:
        return sum(1 for e in os.listdir("/proc") if e.isdigit())
    except OSError:
        return -1


def collect() -> list:
    now = datetime.now()
    mem = read_meminfo()
    mem_total = mem.get("MemTotal", 0)
    mem_avail = mem.get("MemAvailable", 0)
    swap_total = mem.get("SwapTotal", 0)
    swap_free = mem.get("SwapFree", 0)
    disk = shutil.disk_usage("/")
    rx, tx = read_net_counters()

    lines = [
        f"ts: {now.isoformat(timespec='seconds')}",
        f"host: {socket.gethostname()}",
        f"uptime_sec: {read_uptime():.0f}",
        f"loadavg: {read_loadavg()}",
        f"cpu_percent: {read_cpu_percent()}",
        f"mem_total_mb: {mem_total // 1024}",
        f"mem_used_mb: {(mem_total - mem_avail) // 1024}",
        f"mem_available_mb: {mem_avail // 1024}",
        f"swap_used_mb: {(swap_total - swap_free) // 1024}",
        f"disk_total_gb: {disk.total / (1 << 30):.2f}",
        f"disk_used_gb: {disk.used / (1 << 30):.2f}",
        f"disk_free_gb: {disk.free / (1 << 30):.2f}",
        f"net_rx_mb: {rx / (1 << 20):.2f}",
        f"net_tx_mb: {tx / (1 << 20):.2f}",
        f"processes: {count_processes()}",
    ]
    return lines


def write_report(out_dir: str, task: str) -> str:
    target_dir = os.path.join(out_dir, task)
    os.makedirs(target_dir, exist_ok=True)
    name = datetime.now().strftime("%S.%M.%H_%d.%m.%Y") + ".log"
    path = os.path.join(target_dir, name)
    with open(path, "w", encoding="utf-8") as f:
        f.write("\n".join(collect()) + "\n")
    return path


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--task", default="sys-metrics",
                        help="имя задачи — подкаталог в out (по умолчанию sys-metrics)")
    parser.add_argument("--out", default="out",
                        help="базовый каталог для логов (по умолчанию out)")
    parser.add_argument("--interval", type=float, default=1800.0,
                        help="интервал сбора в секундах (по умолчанию 1800 = 30 мин)")
    parser.add_argument("--once", action="store_true",
                        help="один сбор и выход (для запуска из планировщика)")
    args = parser.parse_args()

    if args.interval <= 0:
        print("interval must be > 0", file=sys.stderr)
        return 2

    while True:
        path = write_report(args.out, args.task)
        print(f"metrics written: {path}", flush=True)
        if args.once:
            return 0
        time.sleep(args.interval)


if __name__ == "__main__":
    sys.exit(main())
