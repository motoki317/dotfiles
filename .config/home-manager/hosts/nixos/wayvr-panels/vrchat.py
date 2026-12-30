import os
import re
import time
import xml.etree.ElementTree as ET
from collections import deque
from datetime import datetime
from pathlib import Path

from panel import feed
from vrcx import Event, VRCX

LOGS = Path.home() / (
    '.local/share/Steam/steamapps/compatdata/438100/pfx/drive_c/users/'
    'steamuser/AppData/LocalLow/VRChat/VRChat'
)
ICONS = Path(__file__).resolve().parent / 'vrchat'
PREFIX = re.compile(r'(\d{4}\.\d\d\.\d\d \d\d:\d\d:\d\d) (?:Debug      |Log        )-  \[Behaviour\] (.*)')
EVENT_IDS = [e.attrib['id'] for e in ET.parse(ICONS / 'panel.xml').iter('Event')]
ROWS = {section: [key for key in EVENT_IDS if key.startswith(section)] for section in ('here', 'away')}


def duration(seconds):
    hours, minutes = divmod(max(0, int(seconds)) // 60, 60)
    if hours >= 24:
        return f'{hours // 24}日{hours % 24}時間'
    return (f'{hours}時間' if hours else '') + f'{minutes}分'


def rows(section, events, friends):
    values = {}
    newest = sorted(events, key=lambda e: e.time, reverse=True)
    for i, key in enumerate(ROWS[section]):
        e = newest[i] if i < len(newest) else Event()
        values[key + '_icon'] = ICONS / f'{e.icon}.svg' if e.icon else False
        values[key + '_time'] = time.strftime('%H:%M', time.localtime(e.time)) if e.time else ''
        values[key + '_friend'] = e.name if e.uid in friends else ''
        values[key + '_other'] = '' if e.uid in friends else e.name
        values[key + '_detail'] = e.detail
        if section == 'away':
            values[key + '_access'] = e.access
    return values


class Room:
    def __init__(self):
        self.world = self.local = None
        self.players = {}
        self.avatars = {}
        self.feed = deque(maxlen=len(ROWS['here']))

    def read(self, line):
        match = PREFIX.fullmatch(line.rstrip())
        if not match:
            return
        stamp, event = match.groups()
        if event == 'OnLeftRoom':
            self.world = self.local = None
            return
        if not event.startswith(('Entering Room: ', 'Initialized PlayerAPI ', 'OnPlayer', 'Switching ')):
            return
        try:
            when = datetime.fromisoformat(stamp.replace('.', '-')).timestamp()
        except ValueError:
            return
        if event.startswith('Entering Room: '):
            self.entered = when
            self.world = event.removeprefix('Entering Room: ')
            self.local = None
            self.players.clear()
            self.avatars.clear()
            self.feed.clear()
        elif self.world:
            if local := re.fullmatch(r'Initialized PlayerAPI "(.+)" is local', event):
                self.local = local[1]
            elif player := re.fullmatch(r'OnPlayer(Joined|Left) (.+?)(?: \((usr_[a-f0-9-]+)\))?', event):
                action, name, uid = player.groups()
                if action == 'Joined':
                    self.players[uid or name] = name
                    icon = 'join'
                else:
                    uid = uid or self.player_id(name)
                    self.players.pop(uid, None)
                    icon = 'leave'
                if self.local and name != self.local:
                    self.feed.appendleft(Event(when, icon, name, uid))
            elif switch := re.fullmatch(r'Switching (.+) to avatar (.+)', event):
                name, avatar = switch.groups()
                if self.local and name != self.local and self.avatars.get(name, avatar) != avatar:
                    self.feed.appendleft(Event(when, 'avatar', name, self.player_id(name), avatar))
                self.avatars[name] = avatar

    def player_id(self, name):
        return next((uid for uid, player in self.players.items() if player == name), name)

    def fields(self, vrcx):
        inside = self.local is not None
        friends, others, here = [], [], []
        if inside:
            for uid, name in self.players.items():
                if name != self.local:
                    (friends if uid in vrcx.friends else others).append(name)
            here = list(self.feed) + vrcx.here(self.entered)
            here = [e for e in here if e.name != self.local and (not e.uid or e.uid != vrcx.own)]
        return {
            'world': self.world if inside else 'インスタンスの外',
            'players': 1 + len(friends) + len(others) if inside else '',
            'friends': len(friends) if inside else '',
            'stay': duration(time.time() - self.entered) if inside else '',
            'friends_names': '、'.join(friends),
            'players_names': '、'.join(others),
            **rows('here', here, vrcx.friends),
            **rows('away', vrcx.away(), vrcx.friends),
        }


def running(comm):
    try:
        return comm.read_text(errors='replace') == 'VRChat.exe\n'
    except OSError:
        return False


def samples():
    comm = log = None
    room = Room()
    vrcx = VRCX()
    while True:
        if not comm or not running(comm):
            comm = next(filter(running, Path('/proc').glob('[0-9]*/comm')), None)
        uptime = time.clock_gettime(time.CLOCK_BOOTTIME)
        game = ''
        latest = None
        if comm:
            try:
                stat = comm.with_name('stat').read_text(errors='replace').rsplit(')', 1)[1].split()
                running_for = uptime - int(stat[19]) / os.sysconf('SC_CLK_TCK')
                game = duration(running_for)
                latest = max(LOGS.glob('output_log_*.txt'), default=None)
                # The log of this run appears some seconds after the start.
                if latest and latest.stat().st_mtime < time.time() - running_for:
                    latest = None
            except OSError:
                comm = None
        if latest != log:
            room = Room()
            log = latest
            offset = 0
        if log:
            with log.open('rb') as stream:
                stream.seek(offset)
                for line in stream:
                    if not line.endswith(b'\n'):
                        break
                    room.read(line.decode(errors='replace'))
                    offset += len(line)
        vrcx.refresh(room.local is not None)
        yield dict(room.fields(vrcx), pc=duration(uptime), game=game)
        time.sleep(2)


if __name__ == '__main__':
    feed('vrchat', samples())
