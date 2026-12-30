import io
import json
import os
import re
import secrets
import signal
import socket
import subprocess as sp
import sys
from pathlib import Path
from select import select
from time import monotonic, sleep

runtime = Path(os.environ['XDG_RUNTIME_DIR'])
directory = runtime / 'desktop-control'
address = str(directory / 'socket')
status = runtime / 'desktop-control-ended'
request_errors = (ValueError, KeyError, TypeError, AttributeError, IndexError, OSError)


def end(reason):
    status.write_text(reason)
    raise SystemExit


def password_field(pid):
    import gi
    gi.require_version('Atspi', '2.0')
    from gi.repository import Atspi

    def children(node):
        return (node.get_child_at_index(i) for i in range(node.get_child_count()))

    stack = [app for app in children(Atspi.get_desktop(0)) if app.get_process_id() == pid]
    while stack:
        node = stack.pop()
        if node.get_role() == Atspi.Role.PASSWORD_TEXT and node.get_state_set().contains(Atspi.StateType.FOCUSED):
            return True
        stack.extend(children(node))
    return False


class Desktop:
    reason = last = owner = None
    idle = pointing = False

    def __init__(self, display):
        from protocols.ext_idle_notify_v1 import ExtIdleNotifierV1
        from protocols.wayland import WlOutput, WlSeat
        from protocols.wlr_virtual_pointer_unstable_v1 import (
            ZwlrVirtualPointerManagerV1 as Manager,
        )

        self.display = display
        self.signals, write = os.pipe2(os.O_NONBLOCK)
        signal.set_wakeup_fd(write)
        self.bars, self.pictures, self.outputs = {}, {}, {}
        self.registry = display.get_registry()
        devices = {}

        def bind(registry, number, name, version):
            for interface in (WlSeat, WlOutput, ExtIdleNotifierV1, Manager):
                if name != interface.name:
                    continue
                device = registry.bind(number, interface, min(version, interface.version))
                devices[number if interface == WlOutput else interface] = device
                if interface == WlOutput:
                    device.dispatcher['name'] = self.output

        self.registry.dispatcher['global'] = bind
        display.roundtrip()
        self.seat, self.manager = devices[WlSeat], devices[Manager]
        self.watch = devices[ExtIdleNotifierV1].get_input_idle_notification(150, self.seat)
        self.watch.dispatcher['idled'] = lambda _: setattr(self, 'idle', monotonic())
        self.watch.dispatcher['resumed'] = self.resumed
        display.roundtrip()
        self.registry.dispatcher['global_remove'] = lambda *_: self.stop('device removed')

    def output(self, output, name):
        if self.bars:
            self.stop('output changed')
        self.outputs[name] = output

    def stop(self, reason):
        self.reason = self.reason or reason

    def resumed(self, _):
        self.idle = False
        if not self.pointing:
            self.stop('toki took over')

    def wait(self, seconds, fd=None):
        deadline = monotonic() + seconds
        wayland = self.display.get_fd()
        watch = [wayland, self.signals, *self.bars]
        if fd is not None:
            watch.append(fd)
        while not self.reason:
            ready, _, _ = select(watch, [], [], max(0, deadline - monotonic()))
            if self.bars.keys() & set(ready):
                self.stop('Stop (swaynag ended)')
            if wayland in ready:
                self.display.dispatch(block=True)
            if not self.reason and (fd in ready or monotonic() >= deadline):
                return fd in ready
        end(self.reason)

    def run(self, *args, timeout=3):
        self.wait(0)
        with os.fdopen(os.memfd_create('result'), 'w+b') as out, sp.Popen(args, stdout=out) as child:
            fd = os.pidfd_open(child.pid)
            try:
                if not self.wait(timeout, fd) or child.wait():
                    raise ValueError(f'{args[0]} failed or timed out')
                out.seek(0)
                return out.read()
            finally:
                os.close(fd)
                if child.poll() is None:
                    child.terminate()
                    try:
                        child.wait(timeout=.5)
                    except sp.TimeoutExpired:
                        child.kill()

    def msg(self, command):
        return json.loads(self.run('niri', 'msg', '-j', command))

    def guard(self):
        if self.run('loginctl', 'show-session', 'auto', '-p', 'LockedHint', '--value').strip() != b'no':
            end('screen locked')
        layers = self.msg('layers')
        if {s['output'] for s in layers if s['namespace'] == 'swaynag'} != self.outputs.keys():
            end('Stop (missing bar)')
        if any(layer['keyboard_interactivity'] == 'Exclusive' for layer in layers):
            raise ValueError('exclusive keyboard layer')
        window = self.msg('focused-window')
        if window and re.search('1password|polkit|gcr-prompter|pinentry', window['app_id'] or '', re.IGNORECASE):
            raise ValueError('secret prompt')
        return window

    def look(self, output=None, region=None):
        from PIL import Image
        name = output or self.msg('focused-output')['name']
        layout = self.msg('outputs')[name]['logical']
        if layout['transform'] not in ('Normal', 'Flipped180'):
            raise ValueError('rotated output')
        self.guard()
        image = Image.open(io.BytesIO(self.run('grim', '-o', name, '-t', 'ppm', '-')))
        size = image.size
        bounds = (0, 0, *size)
        if region is not None:
            x, y, w, h = map(int, region.split(','))
            if min(w, h) < 1:
                raise ValueError('empty region')
            bounds = (*self.position(name, layout, x, y), *self.position(name, layout, x + w, y + h, edge=True))
            image = image.crop(bounds)
        elif image.width > 1280:
            image = image.resize((1280, round(image.height * 1280 / image.width)))
        path = directory / f'{secrets.token_hex(6)}.png'
        image.save(path, compress_level=1)
        self.pictures[name] = layout, size, image.size, bounds
        self.last = name
        return str(path)

    def position(self, name, layout, x, y, edge=False):
        if name not in self.pictures or layout != self.pictures[name][0]:
            raise ValueError('look again first')
        _, _, (w, h), (left, top, right, bottom) = self.pictures[name]
        if not (0 <= x < w + edge and 0 <= y < h + edge):
            raise ValueError('outside picture')
        return left + x * (right - left) // w, top + y * (bottom - top) // h

    def point(self, action, x, y, notches=0):
        name = self.last
        if not all(type(v) is int for v in (x, y, notches)) or abs(notches) > 1000:
            raise ValueError('invalid coordinates or scroll')
        if not name:
            raise ValueError('look again first')
        layout = self.msg('outputs')[name]['logical']
        x, y = self.position(name, layout, x, y)
        w, h = self.pictures[name][1]
        if layout['transform'] == 'Flipped180':
            y = h - 1 - y
        pointer = self.manager.create_virtual_pointer_with_output(self.seat, self.outputs[name])
        self.display.roundtrip()
        self.wait(0)
        self.pointing, self.idle = True, False
        t = int(monotonic() * 1000) % 2**32
        pointer.motion_absolute(t, 2 * x + 1, 2 * y + 1, 2 * w, 2 * h)
        if action == 'scroll':
            pointer.axis_source(0)
            pointer.axis_discrete(t, 0, 15 * notches, notches)
        elif action != 'move':
            button = 273 if action == 'right_click' else 272
            for _ in range(2 if action == 'double_click' else 1):
                pointer.button(t, button, 1)
                pointer.button(t, button, 0)
        pointer.frame()
        pointer.destroy()
        self.display.roundtrip()
        self.pointing = False
        deadline = monotonic() + .2
        self.wait(.2)
        if not self.idle or self.idle > deadline:
            end('toki took over')

    def step(self, step):
        (action, value), = step.items()
        window = self.guard()
        if action in ('click', 'double_click', 'right_click', 'move', 'scroll'):
            if not isinstance(value, list) or len(value) != (3 if action == 'scroll' else 2):
                raise ValueError('expected [x,y] or [x,y,notches]')
            self.point(action, *value)
        elif action in ('key', 'type'):
            if not window or self.run(sys.executable, __file__, 'password', str(window['pid'])).strip() != b'False':
                raise ValueError('no window or password field')
            if self.guard()['id'] != window['id']:
                raise ValueError('focus changed')
            # An X11 app looks up a key in the key map of the moment, so it can read one of wtype as another.
            if 'xwayland-satellite' in os.readlink(f'/proc/{window["pid"]}/exe'):
                raise ValueError('X11 window: only the pointer works, so paste the text with its menu')
            args = ['--', value]
            if action == 'key':
                *mods, key = value.split('+')
                args = ['-k', key]
                if len(mods) > 6:
                    raise ValueError('too many modifiers')
                for mod in mods:
                    args = ['-M', mod, *args, '-m', mod]
            self.run('wtype', *args, timeout=60)
        elif action == 'wait':
            if type(value) is not int or not 0 <= value <= 900000:
                raise ValueError('invalid wait')
            self.wait(value / 1000)
        else:
            match action:
                case 'focus_window': args = ['focus-window', '--id', str(value)]
                case 'focus_workspace': args = ['focus-workspace', '--', str(value)]
                case 'move_window': args = ['move-window-to-workspace', '--window-id', str(value[0]), '--', str(value[1])]
                case _: raise ValueError('unknown step')
            self.pictures.clear()
            self.last = None
            self.run('niri', 'msg', 'action', *args)

    def request(self, client, command, *args):
        if client == 'start' and not self.bars:
            if not command.strip():
                end('missing reason')
            for output in self.outputs:
                bar = sp.Popen(['swaynag', '-o', output, '-y', 'overlay', '-e', 'top', '-s', 'Stop', '-m', f'Claude: {command}'])
                self.bars[os.pidfd_open(bar.pid)] = bar
            self.wait(.5)
            if not self.idle or not self.bars:
                end('desktop not idle or no output')
            self.guard()
            self.owner = secrets.token_hex(12)
            return self.owner
        if not self.owner or client != self.owner:
            raise ValueError('not the owner')
        if command == 'stop':
            self.stop('Stop')
            return self.reason
        if command == 'windows':
            self.guard()
            return {key: self.msg(key) for key in ('outputs', 'workspaces', 'windows')}
        if command == 'look':
            options = dict(zip(args[::2], args[1::2], strict=True))
            if options.keys() - {'--region', '--output'}:
                raise ValueError('expected --output or --region')
            return self.look(options.get('--output'), options.get('--region'))
        if command == 'act':
            results = []
            for step in json.loads(args[0]):
                try:
                    self.step(step)
                    results.append('ok')
                except request_errors as error:
                    results.append(str(error))
                    break
            return {'steps': results, 'picture': self.look()}
        raise ValueError('unknown command')


def serve():
    from pywayland.client import Display
    name = os.getenv('WAYLAND_DISPLAY')
    if not name or f'.{name}.' not in Path(os.getenv('NIRI_SOCKET', '')).name or 'WAYLAND_SOCKET' in os.environ:
        sys.exit('mismatched niri sockets')
    with Display(name) as display, socket.socket(socket.AF_UNIX) as server:
        desktop = Desktop(display)
        started = monotonic()
        signal.signal(signal.SIGTERM, lambda *_: desktop.stop('time limit' if monotonic() - started >= 899 else 'Stop (SIGTERM)'))
        server.bind(address)
        server.listen()
        status.unlink(missing_ok=True)
        try:
            while desktop.wait(900, server):
                with server.accept()[0] as conn:
                    conn.settimeout(1)
                    try:
                        result = desktop.request(*json.loads(conn.makefile('rb').readline(131072)))
                        response = [True, result]
                    except request_errors as error:
                        if not desktop.owner:
                            end('start failed: ' + str(error))
                        response = [False, str(error)]
                    conn.sendall(json.dumps(response).encode())
            end('time limit')
        finally:
            for bar in desktop.bars.values():
                bar.kill()  # swaynag 1.12 also frees its resources in its SIGTERM handler.
                bar.wait()


def client(args):
    if len(args) < 2:
        sys.exit('desktop-control start REASON | ID windows|look|act|stop')
    if args[0] == 'start':
        sp.run(['systemctl', '--user', 'start', 'desktop-control'], check=True)
        for _ in range(100):
            if Path(address).exists():
                break
            sleep(.02)
    try:
        with socket.socket(socket.AF_UNIX) as conn:
            conn.connect(address)
            conn.sendall(json.dumps(args).encode() + b'\n')
            ok, result = json.load(conn.makefile('rb'))
    except (OSError, json.JSONDecodeError):
        reason = status.read_text() if status.exists() else 'service ended'
        sys.exit(f'{reason}. Only toki can ask for a new start.')
    if not ok:
        sys.exit(result)
    print(result if isinstance(result, str) else json.dumps(result, ensure_ascii=False))


if sys.argv[1:] == ['serve']:
    serve()
elif sys.argv[1:2] == ['password']:
    os.dup2(1, 2)  # AT-SPI can return an empty desktop and report a failed check only on stderr.
    print(password_field(int(sys.argv[2])))
else:
    client(sys.argv[1:])
