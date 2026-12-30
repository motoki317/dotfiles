import fcntl
import json
import re
import sqlite3
import struct
import time
from contextlib import closing
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path

DB = Path.home() / '.config/VRCX/VRCX.sqlite3'
AWAY = ('feed_gps', 'feed_online_offline', 'feed_status', 'notifications',
        'notifications_v2', 'friend_log_history')
HERE = ('gamelog_video_play', 'gamelog_event')


@dataclass
class Event:
    time: float = 0
    icon: str = ''
    name: str = ''
    uid: str = ''
    detail: str = ''
    access: str = ''


def running():
    # SQLite holds a shared lock on byte 128 even between reads. A crash leaves the file, not the lock.
    try:
        with open(f'{DB}-shm', 'rb') as shm:
            probe = struct.pack('hhqqi4x', fcntl.F_WRLCK, 0, 128, 1, 0)
            lock = fcntl.fcntl(shm, fcntl.F_GETLK, probe)
            return struct.unpack_from('h', lock)[0] != fcntl.F_UNLCK
    except FileNotFoundError:
        return False


def access(location):
    world, _, instance = location.partition('&shortName=')[0].partition(':')
    if not instance or world in ('offline', 'private', 'traveling') or world.startswith('local'):
        return ''
    tags = instance.split('~')[1:]
    if 'groupAccessType(public)' in tags:
        return 'group public'
    if 'groupAccessType(plus)' in tags:
        return 'group+'
    keys = {tag.partition('(')[0] for tag in tags}
    if 'private' in keys:
        return 'invite+' if 'canRequestInvite' in keys else 'invite'
    if 'friends' in keys:
        return 'friends'
    if 'hidden' in keys:
        return 'friends+'
    return 'group' if 'group' in keys else 'public'


def group_name(row):
    for key in ('data', 'details'):
        try:
            data = json.loads(row.get(key) or '{}')
        except (ValueError, RecursionError):
            continue
        if isinstance(data, dict) and isinstance(data.get('groupName'), str):
            return data['groupName']
    return ''


def event(table, row, own):
    uid = row.get('user_id') or row.get('sender_user_id') or ''
    if uid == own:
        return
    try:
        date = datetime.fromisoformat(row['created_at'] or '')
    except ValueError:
        return
    stamp = (date if date.tzinfo else date.replace(tzinfo=timezone.utc)).timestamp()
    name = row.get('display_name') or row.get('sender_username') or ''
    kind = row.get('type') or ''
    icon, detail, badge = 'bell', '', ''
    if table == 'gamelog_video_play':
        icon, detail = 'video', row['video_name'] or row['video_url']
    elif table == 'gamelog_event':
        icon, name = 'error', row['data']
    elif table in ('feed_gps', 'feed_online_offline'):
        location = row['location'] or ''
        if table == 'feed_gps':
            if location in ('private', 'private:private'):
                return Event(stamp, 'private', name, uid)
            icon = 'move'
        else:
            icon = {'Online': 'online', 'Offline': 'offline'}.get(kind, 'bell')
        detail, badge = row['world_name'], access(location)
    elif table == 'feed_status':
        icon = {'join me': 'joinme', 'active': 'active', 'ask me': 'askme',
                'busy': 'busy'}.get(row['status'], 'bell')
        detail = row['status_description']
    elif table == 'friend_log_history':
        if kind == 'DisplayName':
            icon, name, detail = 'pencil', row['previous_display_name'], name
        elif kind == 'TrustLevel':
            icon, detail = 'trust', row['trust_level']
        else:
            icon = {'Friend': 'friend', 'Unfriend': 'unfriend'}.get(kind, 'bell')
    else:
        detail = row['message'] or row.get('title')
        if kind.startswith(('group.', 'instance.')):
            icon, name, uid = 'group', group_name(row), ''
        elif kind in ('invite', 'requestInvite', 'inviteResponse', 'requestInviteResponse'):
            icon = 'invite'
            detail = (row.get('world_name') or row.get('invite_message') or row.get('request_message')
                      or row.get('response_message') or detail)
        elif not name and not uid:
            return
    return Event(stamp, icon, name or '', uid, detail or '', badge)


class VRCX:
    def __init__(self):
        self.own = None
        self.friends = set()
        self.rows = {}
        self.online = False

    def refresh(self, inside):
        try:
            self.online = running()
            # A regular read-only connection would create WAL files while VRCX is closed.
            uri = DB.as_uri() + '?mode=ro' + ('' if self.online else '&immutable=1')
            with closing(sqlite3.connect(uri, uri=True, autocommit=True, timeout=0)) as db:
                self.read(db, inside)
        except (OSError, sqlite3.Error):
            pass

    def read(self, db, inside):
        row = db.execute("SELECT value FROM configs WHERE key='config:lastuserloggedin' LIMIT 1").fetchone()
        if not row or not re.fullmatch('usr_[a-f0-9-]+', row[0] or ''):
            return
        if row[0] != self.own:
            self.own = row[0]
            self.rows.clear()
            self.friends.clear()
        prefix = self.own.replace('_', '').replace('-', '') + '_'
        self.friends = {uid for uid, in db.execute(
            f'SELECT user_id FROM {prefix}friend_log_current ORDER BY user_id LIMIT 10000')}
        if not self.online:
            return
        db.row_factory = sqlite3.Row
        for table in AWAY + (HERE if inside else ()):
            source = table if table in HERE else prefix + table
            # Notification ids are UUIDs. The rowid is the insertion order for all eight tables.
            try:
                rows = db.execute(f'SELECT * FROM {source} ORDER BY rowid DESC LIMIT 50').fetchall()
            except sqlite3.Error:
                continue
            self.rows[table] = [e for row in rows if (e := event(table, dict(row), self.own))]

    def away(self):
        if not self.online:
            return [Event(icon='unplug', name='VRCX')]
        # Only the time of day is shown.
        recent = time.time() - 12 * 3600
        return [e for table in AWAY for e in self.rows.get(table, ()) if e.time > recent]

    def here(self, entered):
        if not self.online:
            return []
        return [e for table in HERE for e in self.rows.get(table, ()) if e.time >= entered]
