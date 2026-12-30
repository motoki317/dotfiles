import os
import subprocess
import sys
from pathlib import Path

from panel import feed


def frames():
    path = Path(os.environ['XDG_RUNTIME_DIR']) / 'monado-frame-stats'
    values = dict(fps='–', fps_bar=False, hz='–', cpu='–', cpu_over='', gpu='–', gpu_over='')
    try:
        sample = path.read_text()
        path.unlink()
    except FileNotFoundError:
        return values
    try:
        fps, hz, cpu, gpu = map(float, sample.split())
    except ValueError:
        return values
    if hz <= 0:
        return values
    values.update(fps=f'{fps:.0f}', hz=f'{hz:.0f} Hz', fps_bar=True,
                  fps_bar_length='.' * round(215 * min(1, fps / hz)))
    values.update(cpu='', gpu='')
    for key, ms in [('cpu', cpu), ('gpu', gpu)]:
        values[key + ('_over' if ms * hz > 1000 else '')] = f'{ms:.1f} ms'
    return values


def cpu_times():
    with open('/proc/stat') as stat:
        times = list(map(int, stat.readline().split()[1:9]))
    return sum(times), times[3] + times[4]


def usage(key, percent):
    if percent is None:
        return {key + '_percent': '–', key + '_bar': False, key + '_full': False}
    full = percent >= 90
    return {
        key + '_percent': f'{percent}%',
        key + '_bar': not full,
        key + '_full': full,
        key + ('_full_length' if full else '_bar_length'): '.' * round(98 * percent / 100),
    }


def memory(key, used, capacity):
    if not capacity:
        return {**usage(key, None), key: '–'}
    return {
        **usage(key, round(100 * used / capacity)),
        key: f'{used:.1f} / {capacity:.0f} GB',
    }


def nvidia():
    query = ['--query-gpu=utilization.gpu,memory.used,memory.total', '--format=csv,noheader,nounits', '--loop=1']
    with subprocess.Popen([sys.argv[3], *query], stdout=subprocess.PIPE, text=True) as smi:
        yield from smi.stdout


def samples():
    total, idle = cpu_times()
    for line in nvidia():
        try:
            gpu, vram, capacity = map(int, line.split(','))
        except ValueError:
            gpu, vram, capacity = None, 0, 0
        before, idle_before = total, idle
        total, idle = cpu_times()
        if total == before:
            continue
        cpu = round(100 * (1 - (idle - idle_before) / (total - before)))
        with open('/proc/meminfo') as mem:
            sizes = {key: int(value) for key, value, *_ in map(str.split, mem)}
        ram = sizes['MemTotal:'] - sizes['MemAvailable:']
        yield {
            **frames(),
            **usage('cpu', cpu),
            **usage('gpu', gpu),
            **memory('ram', ram / 1024**2, sizes['MemTotal:'] / 1024**2),
            **memory('vram', vram / 1024, capacity / 1024),
        }


if __name__ == '__main__':
    feed('status', samples())
