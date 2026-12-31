"""Keeps the graphics card at about 80 % by pausing the agent's card programs for a part of each 100 ms.

NVIDIA has no share or priority per program. A program with ALONE=1 in its environment is measuring and is not paused.
"""

import os
import signal
import subprocess
import sys
import threading
import time

TARGET = 80
CYCLE = 0.1
UNIT = "/noctiluca.service"

usage = float(TARGET)
pids: list[int] = []


def query(what: str):
    command = ["nvidia-smi", f"--query-{what}", "--format=csv,noheader,nounits"]
    return subprocess.run(command, capture_output=True, text=True, check=True).stdout.split()


def pausable(pid: int) -> bool:
    try:
        with open(f"/proc/{pid}/cgroup") as cgroup, open(f"/proc/{pid}/environ", "rb") as environ:
            return cgroup.read().strip().endswith(UNIT) and b"ALONE=1" not in environ.read().split(b"\0")
    except OSError:
        return False


def watch():
    global usage, pids
    try:
        while True:
            pids = [pid for pid in map(int, query("compute-apps=pid")) if pausable(pid)]
            # One reading covers only a fraction of a second and jumps between 40 and 100.
            usage += (int(query("gpu=utilization.gpu")[0]) - usage) * 0.2
            time.sleep(0.3)
    finally:
        # Without fresh numbers nothing may stay paused; systemd starts the limit again.
        os.kill(os.getpid(), signal.SIGTERM)


def send(targets: list[int], number: int):
    for pid in targets:
        try:
            os.kill(pid, number)
        except ProcessLookupError:
            pass


def main():
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(1))
    threading.Thread(target=watch, daemon=True).start()
    share = 1.0
    paused: list[int] = []
    try:
        while True:
            share = min(1.0, max(0.1, share + (TARGET - usage) / 100 * CYCLE * 0.5))
            if pids and share < 1:
                paused = list(pids)
                send(paused, signal.SIGSTOP)
                time.sleep(CYCLE * (1 - share))
                send(paused, signal.SIGCONT)
                paused = []
            time.sleep(CYCLE * share)
    finally:
        send(paused, signal.SIGCONT)


main()
