"""Offline migration. The Go executable needs neither Python nor SQLite."""
import base64
import json
import os
import sqlite3
import tempfile
from pathlib import Path


def encode(value):
    return base64.b64encode(value).decode("ascii") if value else None


def migrate():
    root = Path("data")
    dst = root / "frigate.json"
    if dst.exists():
        raise SystemExit("Existing state file left unchanged")
    db = sqlite3.connect("file:data/demo.db?mode=ro", uri=True)
    db.row_factory = sqlite3.Row
    db.execute("BEGIN")
    if db.execute("PRAGMA user_version").fetchone()[0] != 2:
        raise SystemExit("Expected FriGate v0.7")
    admin = db.execute("SELECT digest FROM operator WHERE id=1").fetchone()
    if not admin:
        raise SystemExit("Initialize the v0.7 administrator before migration")
    resources = [dict(r) for r in db.execute(
        "SELECT id ID, name Name, coalesce(ports,cast(port as text)) Ports FROM resources ORDER BY id")]
    passes = [dict(r) for r in db.execute(
        "SELECT id ID, owner Owner, rid RID, mins Minutes, status Status, until Until, digest Digest, pub Public FROM passes ORDER BY id DESC")]
    for p in passes:
        for key in ("Digest", "Public"):
            p[key] = encode(p[key])
    grants = [dict(g) for g in db.execute(
        """SELECT g.id ID,p.id PID,g.rid Resource,g.minutes Minutes,g.created Created,
           g.expires Expires,CASE WHEN g.status='pending' THEN 'cancelled' ELSE g.status END Status
           FROM grants g JOIN passes p ON p.owner=g.owner ORDER BY g.id DESC""")]
    events = [dict(e) for e in db.execute(
        """SELECT e.id ID, e.at At,e.actor Actor,e.action Action,r.name Name
           FROM events e JOIN resources r ON r.id=e.rid ORDER BY e.id DESC LIMIT 200""")]
    state = dict(Version=1, Admin=encode(admin[0]), Resources=resources,
                 Sequence=max([0]+[x["ID"] for x in events+grants]),
                 Passes=passes, Grants=grants, Events=events, Mode="sample")
    db.close()
    with tempfile.NamedTemporaryFile(mode="w", dir=root, delete=False) as f:
        json.dump(state, f, ensure_ascii=False)
        f.flush()
        os.fsync(f.fileno())
    try:
        os.link(f.name, dst)
    finally:
        os.unlink(f.name)
    print("Migrated", len(resources), "resources,", len(passes), "passes,", len(grants), "grants")


if __name__ == "__main__":
    migrate()
