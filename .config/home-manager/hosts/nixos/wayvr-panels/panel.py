import shlex
import subprocess
import sys
import time
from contextlib import suppress
from pathlib import Path


def command(panel, key, value):
    target = f'panel-modify {panel} {key}'
    if isinstance(value, Path):
        action = f'set-image {shlex.quote(str(value))}\n{target} set-visible 1'
    elif isinstance(value, bool):
        action = f'set-visible {int(value)}'
    else:
        text = ' '.join(str(value).split())[:1000]
        action = f'set-text -- {shlex.quote(text)}'
    return f'{target} {action}'


def feed(panel, samples):
    wayvr = Path('/proc') / sys.argv[1]
    while wayvr.exists():
        # wayvrctl neither waits for WayVR nor notices a lost connection. So it is started again and again.
        with suppress(BrokenPipeError), subprocess.Popen(
                [sys.argv[2], 'batch'], stdin=subprocess.PIPE, text=True, errors='replace') as batch:
            previous = {}
            refresh = time.monotonic() + 10
            for sample in samples:
                for key, value in sample.items():
                    if previous.get(key) != value:
                        print(command(panel, key, value), file=batch.stdin)
                batch.stdin.flush()
                previous = sample
                if batch.poll() is not None or time.monotonic() >= refresh or not wayvr.exists():
                    break
            else:
                return
