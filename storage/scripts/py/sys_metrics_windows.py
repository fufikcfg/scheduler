#!/usr/bin/env python3
"""Собирает метрики Windows-машины и пишет их в out/<task>/ss.mm.hh_dd.mm.yyyy.log.

По умолчанию работает в цикле с интервалом 30 минут (--interval);
--once — один сбор и выход (режим для запуска из планировщика).

Только stdlib, метрики читаются через Windows API (ctypes).
"""

import argparse
import ctypes
import os
import shutil
import socket
import sys
import time
from ctypes import wintypes
from datetime import datetime


kernel32 = ctypes.WinDLL("kernel32", use_last_error=True)
iphlpapi = ctypes.WinDLL("iphlpapi", use_last_error=True)


class FILETIME(ctypes.Structure):
    _fields_ = [
        ("dwLowDateTime", wintypes.DWORD),
        ("dwHighDateTime", wintypes.DWORD),
    ]


class MEMORYSTATUSEX(ctypes.Structure):
    _fields_ = [
        ("dwLength", wintypes.DWORD),
        ("dwMemoryLoad", wintypes.DWORD),
        ("ullTotalPhys", ctypes.c_ulonglong),
        ("ullAvailPhys", ctypes.c_ulonglong),
        ("ullTotalPageFile", ctypes.c_ulonglong),
        ("ullAvailPageFile", ctypes.c_ulonglong),
        ("ullTotalVirtual", ctypes.c_ulonglong),
        ("ullAvailVirtual", ctypes.c_ulonglong),
        ("ullAvailExtendedVirtual", ctypes.c_ulonglong),
    ]


MAX_ADAPTER_ADDRESS_LENGTH = 8
MAX_ADAPTER_DESCRIPTION_LENGTH = 128
MAX_ADAPTER_NAME_LENGTH = 256


class MIB_IFROW(ctypes.Structure):
    _fields_ = [
        ("wszName", wintypes.WCHAR * MAX_ADAPTER_NAME_LENGTH),
        ("dwIndex", wintypes.DWORD),
        ("dwType", wintypes.DWORD),
        ("dwMtu", wintypes.DWORD),
        ("dwSpeed", wintypes.DWORD),
        ("dwPhysAddrLen", wintypes.DWORD),
        ("bPhysAddr", ctypes.c_ubyte * MAX_ADAPTER_ADDRESS_LENGTH),
        ("dwAdminStatus", wintypes.DWORD),
        ("dwOperStatus", wintypes.DWORD),
        ("dwLastChange", wintypes.DWORD),
        ("dwInOctets", wintypes.DWORD),
        ("dwInUcastPkts", wintypes.DWORD),
        ("dwInNUcastPkts", wintypes.DWORD),
        ("dwInDiscards", wintypes.DWORD),
        ("dwInErrors", wintypes.DWORD),
        ("dwInUnknownProtos", wintypes.DWORD),
        ("dwOutOctets", wintypes.DWORD),
        ("dwOutUcastPkts", wintypes.DWORD),
        ("dwOutNUcastPkts", wintypes.DWORD),
        ("dwOutDiscards", wintypes.DWORD),
        ("dwOutErrors", ctypes.c_ulong),
        ("dwOutQLen", wintypes.DWORD),
        ("dwDescrLen", wintypes.DWORD),
        ("bDescr", ctypes.c_char * MAX_ADAPTER_DESCRIPTION_LENGTH),
    ]


class MIB_IFTABLE(ctypes.Structure):
    _fields_ = [
        ("dwNumEntries", wintypes.DWORD),
        ("table", MIB_IFROW * 1),
    ]


class PROCESSENTRY32W(ctypes.Structure):
    _fields_ = [
        ("dwSize", wintypes.DWORD),
        ("cntUsage", wintypes.DWORD),
        ("th32ProcessID", wintypes.DWORD),
        ("th32DefaultHeapID", ctypes.c_size_t),
        ("th32ModuleID", wintypes.DWORD),
        ("cntThreads", wintypes.DWORD),
        ("th32ParentProcessID", wintypes.DWORD),
        ("pcPriClassBase", wintypes.LONG),
        ("dwFlags", wintypes.DWORD),
        ("szExeFile", wintypes.WCHAR * 260),
    ]


kernel32.GetSystemTimes.argtypes = [
    ctypes.POINTER(FILETIME),
    ctypes.POINTER(FILETIME),
    ctypes.POINTER(FILETIME),
]
kernel32.GetSystemTimes.restype = wintypes.BOOL
kernel32.GetTickCount64.argtypes = []
kernel32.GetTickCount64.restype = ctypes.c_ulonglong
kernel32.GlobalMemoryStatusEx.argtypes = [ctypes.POINTER(MEMORYSTATUSEX)]
kernel32.GlobalMemoryStatusEx.restype = wintypes.BOOL
kernel32.CreateToolhelp32Snapshot.argtypes = [wintypes.DWORD, wintypes.DWORD]
kernel32.CreateToolhelp32Snapshot.restype = wintypes.HANDLE
kernel32.Process32FirstW.argtypes = [wintypes.HANDLE, ctypes.POINTER(PROCESSENTRY32W)]
kernel32.Process32FirstW.restype = wintypes.BOOL
kernel32.Process32NextW.argtypes = [wintypes.HANDLE, ctypes.POINTER(PROCESSENTRY32W)]
kernel32.Process32NextW.restype = wintypes.BOOL
kernel32.CloseHandle.argtypes = [wintypes.HANDLE]
kernel32.CloseHandle.restype = wintypes.BOOL
iphlpapi.GetIfTable.argtypes = [
    ctypes.c_void_p,
    ctypes.POINTER(wintypes.ULONG),
    wintypes.BOOL,
]
iphlpapi.GetIfTable.restype = wintypes.DWORD


def read_loadavg() -> str:
    """В Windows нет прямого аналога Unix load average."""
    return "n/a"


def read_uptime() -> float:
    try:
        return kernel32.GetTickCount64() / 1000.0
    except OSError:
        return -1.0


def _filetime_value(value: FILETIME) -> int:
    return (value.dwHighDateTime << 32) | value.dwLowDateTime


def read_cpu_times() -> tuple:
    """(busy, total) в 100-нс интервалах по всем процессорам."""
    idle = FILETIME()
    kernel = FILETIME()
    user = FILETIME()
    if not kernel32.GetSystemTimes(
        ctypes.byref(idle), ctypes.byref(kernel), ctypes.byref(user)
    ):
        raise ctypes.WinError(ctypes.get_last_error())

    idle_ticks = _filetime_value(idle)
    kernel_ticks = _filetime_value(kernel)
    user_ticks = _filetime_value(user)
    return kernel_ticks + user_ticks - idle_ticks, kernel_ticks + user_ticks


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
    """Возвращает MemTotal/MemAvailable/SwapTotal/SwapFree в KiB."""
    try:
        status = MEMORYSTATUSEX()
        status.dwLength = ctypes.sizeof(status)
        if not kernel32.GlobalMemoryStatusEx(ctypes.byref(status)):
            raise ctypes.WinError(ctypes.get_last_error())
        return {
            "MemTotal": status.ullTotalPhys >> 10,
            "MemAvailable": status.ullAvailPhys >> 10,
            "SwapTotal": status.ullTotalPageFile >> 10,
            "SwapFree": status.ullAvailPageFile >> 10,
        }
    except OSError:
        return {}


def read_net_counters() -> tuple:
    """Суммарные (rx_bytes, tx_bytes) по интерфейсам, кроме loopback."""
    error_insufficient_buffer = 122
    error_no_data = 232
    if_type_software_loopback = 24

    try:
        size = wintypes.ULONG(0)
        result = iphlpapi.GetIfTable(None, ctypes.byref(size), False)
        if result == error_no_data:
            return 0, 0
        if result != error_insufficient_buffer:
            raise ctypes.WinError(result)

        buffer = ctypes.create_string_buffer(size.value)
        result = iphlpapi.GetIfTable(buffer, ctypes.byref(size), False)
        if result != 0:
            raise ctypes.WinError(result)

        table = ctypes.cast(buffer, ctypes.POINTER(MIB_IFTABLE)).contents
        rows = ctypes.cast(
            ctypes.addressof(table) + MIB_IFTABLE.table.offset,
            ctypes.POINTER(MIB_IFROW),
        )
        rx = tx = 0
        for index in range(table.dwNumEntries):
            row = rows[index]
            if row.dwType == if_type_software_loopback:
                continue
            rx += row.dwInOctets
            tx += row.dwOutOctets
        return rx, tx
    except OSError:
        return 0, 0


def count_processes() -> int:
    th32cs_snapprocess = 0x00000002
    invalid_handle_value = ctypes.c_void_p(-1).value
    handle = kernel32.CreateToolhelp32Snapshot(th32cs_snapprocess, 0)
    if handle == invalid_handle_value:
        return -1

    try:
        entry = PROCESSENTRY32W()
        entry.dwSize = ctypes.sizeof(entry)
        if not kernel32.Process32FirstW(handle, ctypes.byref(entry)):
            return -1

        count = 1
        while kernel32.Process32NextW(handle, ctypes.byref(entry)):
            count += 1
        return count
    finally:
        kernel32.CloseHandle(handle)


def collect() -> list:
    now = datetime.now()
    mem = read_meminfo()
    mem_total = mem.get("MemTotal", 0)
    mem_avail = mem.get("MemAvailable", 0)
    swap_total = mem.get("SwapTotal", 0)
    swap_free = mem.get("SwapFree", 0)
    disk = shutil.disk_usage(os.environ.get("SystemDrive", "C:") + os.sep)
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
