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
BAR = 'desktop-control'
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


def show_bar(reason):
    from ctypes import CDLL
    CDLL(os.environ['GTK4_LAYER_SHELL'])  # It works only if it is loaded before libwayland-client.
    import cairo
    import gi
    gi.require_versions({'Gdk': '4.0', 'Gtk': '4.0', 'Gtk4LayerShell': '1.0'})
    from gi.repository import Gdk, GLib, Gtk, Gtk4LayerShell as Layer, Pango

    Gtk.init()
    css = Gtk.CssProvider()
    css.load_from_string('''
        window { background: #a3161f; color: white; font: 500 20px "Noto Sans CJK JP"; }
        .bar { padding: 8px 32px; }
        .key { background: white; color: #1c1c1c; font-weight: 700; padding: 0 12px;
               border-radius: 6px; box-shadow: inset 0 -4px #c4c4c4; min-height: 36px; }
    ''')
    display = Gdk.Display.get_default()
    Gtk.StyleContext.add_provider_for_display(display, css, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
    hidden = set()

    def drawn(_, window):
        if window in hidden:
            hidden.remove(window)
            if not hidden:
                print('drawn', flush=True)

    for monitor in display.get_monitors():
        window = Gtk.Window()
        Layer.init_for_window(window)
        Layer.set_namespace(window, BAR)
        Layer.set_monitor(window, monitor)
        Layer.set_layer(window, Layer.Layer.OVERLAY)
        for edge in (Layer.Edge.TOP, Layer.Edge.LEFT, Layer.Edge.RIGHT):
            Layer.set_anchor(window, edge, True)
        Layer.auto_exclusive_zone_enable(window)
        keys = Gtk.Box(spacing=8)
        keys.append(Gtk.Label(label='停止'))
        for text in ('Ctrl', '+', 'Alt', '+', 'Esc'):
            keys.append(Gtk.Label(label=text, css_classes=[] if text == '+' else ['key']))
        bar = Gtk.Box(spacing=48, halign=Gtk.Align.CENTER, css_classes=['bar'])
        bar.append(Gtk.Label(label=f'Claude: {reason}', ellipsize=Pango.EllipsizeMode.END))
        bar.append(keys)
        window.set_child(bar)
        window.connect('map', lambda window: window.get_surface().set_input_region(cairo.Region()))
        window.present()
        hidden.add(window)
        window.get_frame_clock().connect('after-paint', drawn, window)
    GLib.MainLoop().run()


class Desktop:
    reason = last = owner = window = bar = None

    def __init__(self, display):
        from protocols.wayland import WlOutput, WlSeat
        from protocols.wlr_virtual_pointer_unstable_v1 import (
            ZwlrVirtualPointerManagerV1 as Manager,
        )

        self.display = display
        self.signals, write = os.pipe2(os.O_NONBLOCK)
        signal.set_wakeup_fd(write)
        self.pictures, self.outputs = {}, {}
        self.registry = display.get_registry()
        devices = {}

        def bind(registry, number, name, version):
            for interface in (WlSeat, WlOutput, Manager):
                if name != interface.name:
                    continue
                device = registry.bind(number, interface, min(version, interface.version))
                devices[number if interface == WlOutput else interface] = device
                if interface == WlOutput:
                    device.dispatcher['name'] = self.output

        self.registry.dispatcher['global'] = bind
        display.roundtrip()
        self.seat, self.manager = devices[WlSeat], devices[Manager]
        display.roundtrip()
        self.registry.dispatcher['global_remove'] = lambda *_: self.stop('device removed')

    def output(self, output, name):
        if self.bar:
            self.stop('output changed')
        self.outputs[name] = output

    def stop(self, reason):
        self.reason = self.reason or reason

    def wait(self, seconds, fd=None):
        deadline = monotonic() + seconds
        wayland = self.display.get_fd()
        watch = [f for f in (wayland, self.signals, self.bar, fd) if f is not None]
        while not self.reason:
            ready, _, _ = select(watch, [], [], max(0, deadline - monotonic()))
            if self.bar in ready:
                self.stop('bar ended')
            if wayland in ready:
                self.display.dispatch(block=True)
            if not self.reason and (fd in ready or monotonic() >= deadline):
                return fd in ready
        end(self.reason)

    def run(self, *args, timeout=3, check=None):
        self.wait(0)
        deadline = monotonic() + timeout
        with os.fdopen(os.memfd_create('result'), 'w+b') as out, sp.Popen(args, stdout=out) as child:
            fd = os.pidfd_open(child.pid)
            try:
                while not self.wait(.01 if check else timeout, fd):
                    if monotonic() >= deadline:
                        raise ValueError(f'{args[0]} timed out')
                    check()
                if child.wait():
                    raise ValueError(f'{args[0]} failed')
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
        if not self.outputs or {s['output'] for s in layers if s['namespace'] == BAR} != self.outputs.keys():
            end('missing bar')
        if any(layer['keyboard_interactivity'] == 'Exclusive' for layer in layers):
            raise ValueError('exclusive keyboard layer')
        window = self.msg('focused-window')
        if window and re.search('1password|polkit|gcr-prompter|pinentry', window['app_id'] or '', re.IGNORECASE):
            raise ValueError('secret prompt')
        return window

    def aim(self):
        window = self.msg('focused-window')
        if (window and window['id']) != self.window:
            raise ValueError('the focus moved, perhaps by toki: look at the new picture')
        return window

    def look(self, output=None, region=None):
        from PIL import Image
        focused = self.msg('focused-output')['name']
        name = output or focused
        layout = self.msg('outputs')[name]['logical']
        if layout['transform'] not in ('Normal', 'Flipped180'):
            raise ValueError('rotated output')
        window = self.guard()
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
        if name == focused:
            self.window = window and window['id']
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
        self.aim()
        pointer = self.manager.create_virtual_pointer_with_output(self.seat, self.outputs[name])
        self.display.roundtrip()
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

    def step(self, step):
        (action, value), = step.items()
        self.guard()
        if action in ('click', 'double_click', 'right_click', 'move', 'scroll'):
            if not isinstance(value, list) or len(value) != (3 if action == 'scroll' else 2):
                raise ValueError('expected [x,y] or [x,y,notches]')
            self.point(action, *value)
        elif action in ('key', 'type'):
            window = self.aim()
            if not window or self.run(sys.executable, __file__, 'password', str(window['pid'])).strip() != b'False':
                raise ValueError('no window or password field')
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
            self.aim()
            self.run('wtype', *args, timeout=60, check=self.aim)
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
        if action not in ('key', 'type', 'wait', 'move', 'scroll'):
            window = self.msg('focused-window')
            self.window = window and window['id']
            if action == 'focus_window' and self.window != value:
                raise ValueError('that window did not get the focus')

    def request(self, client, command, *args):
        if client == 'start' and not self.bar:
            if not command.strip():
                end('missing reason')
            bar = sp.Popen([sys.executable, __file__, 'bar', command], stdout=sp.PIPE)
            self.bar = os.pidfd_open(bar.pid)
            # niri lists a layer before it is drawn.
            if not self.wait(5, bar.stdout.fileno()):
                end('missing bar')
            self.guard()
            self.owner = secrets.token_hex(12)
            return self.owner
        if not self.owner or client != self.owner:
            raise ValueError('not the owner')
        if command == 'stop':
            self.stop('stopped by the agent')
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
            self.wait(.2)  # The app needs a moment to draw the result.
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
        signal.signal(signal.SIGTERM, lambda *_: desktop.stop('time limit' if monotonic() - started >= 899 else 'toki stopped it'))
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
            if desktop.bar:
                signal.pidfd_send_signal(desktop.bar, signal.SIGTERM)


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
        sys.exit(f'The control ended: {reason}')
    if not ok:
        sys.exit(result)
    print(result if isinstance(result, str) else json.dumps(result, ensure_ascii=False))


if sys.argv[1:] == ['serve']:
    serve()
elif sys.argv[1:2] == ['password']:
    os.dup2(1, 2)  # AT-SPI can return an empty desktop and report a failed check only on stderr.
    print(password_field(int(sys.argv[2])))
elif sys.argv[1:2] == ['bar']:
    show_bar(sys.argv[2])
else:
    client(sys.argv[1:])
