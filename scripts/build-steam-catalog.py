"""Build a deterministic normalized catalogue from a local Fronkon CSV ZIP.
Only factual fields and controlled tag labels are retained, not store prose.
Usage: python scripts/build-steam-catalog.py games.zip output.jsonl
"""
import csv, io, json, re, sys, unicodedata, zipfile
from pathlib import Path
from collections import Counter

csv.field_size_limit(16*1024*1024)
root = Path(__file__).resolve().parents[1]
pilot = [json.loads(line) for line in (root/'internal/gamemetadata/pilot.jsonl').read_text(encoding='utf-8').splitlines()]
by_steam = {i:r for r in pilot for i in r.get('steam', [])}
records = {r['id']:r for r in pilot}
counts = Counter()
mode_map = {'Single-player':'single','Multi-player':'multiplayer','Online PvP':'online-multiplayer','Shared/Split Screen PvP':'local-multiplayer','Online Co-op':'online-coop','Shared/Split Screen Co-op':'local-coop'}
genres = {'Action','Adventure','Casual','Simulation','Strategy','RPG','Sports','Racing','Massively Multiplayer'}
# Controlled descriptive tags, not free-form promotional copy.
features = {'2D','3D','Pixel Graphics','First-Person','Third Person','Top-Down','Side Scroller','Isometric','Open World','Story Rich','Turn-Based Combat','Real Time Tactics','Platformer','Precision Platformer','Puzzle','Exploration','Survival','Crafting','Building','Management','Stealth','Shooter','FPS','Twin Stick Shooter','Shoot Em Up','Beat em up','Hack and Slash','Action RPG','JRPG','CRPG','Visual Novel','Point & Click','Metroidvania','Roguelike','Roguelite','Deckbuilding','Card Game','Tower Defense','Rhythm','Fighting','Arcade','Horror','Psychological Horror','Space','Sci-fi','Fantasy','Historical','Cyberpunk','Post-apocalyptic','Zombies','Detective','Mystery','Driving','Football','Pinball','Sandbox','Physics','Tactical','Turn-Based Strategy','RTS','City Builder','Colony Sim','Bullet Hell'}
def clean(s,limit):
    s=' '.join(''.join(' ' if unicodedata.category(c) in ('Cc','Cf') else c for c in s).split())
    return s if len(s)<=limit else ''
def fields(s,limit,n):
    return list(dict.fromkeys(v for x in s.split(',') if (v:=clean(x,limit))))[:n]
with zipfile.ZipFile(sys.argv[1]) as z, io.TextIOWrapper(z.open('games.csv'),encoding='utf-8-sig',newline='') as f:
    for row in csv.DictReader(f):
        counts['input']+=1
        app=row['AppID']; title=clean(row['Name'],240)
        if not re.fullmatch(r'[1-9][0-9]{0,9}',app) or int(app)>4294967295 or not title or not any(row[k]=='True' for k in ('Windows','Linux','Mac')):
            counts['invalid_or_non_desktop']+=1; continue
        gs=fields(row['Genres'],80,30); gs=[g for g in gs if g in genres]
        if not gs or re.search(r'\b(playtest|demo|dedicated server|soundtrack)\s*$',title,re.I):
            counts['no_game_genre_or_test']+=1; continue
        rec={'id':'steam:'+app,'title':title,'steam':[app]}
        y=re.search(r'\b(19\d\d|20\d\d)\b',row['Release date'])
        if y and 1950<=int(y[0])<=2100: rec['year']=int(y[0])
        dev=fields(row['Developers'],120,8)
        if dev: rec['developers']=dev
        rec['genres']=gs[:4]
        modes=[v for k,v in mode_map.items() if k in row['Categories'].split(',')]
        if modes: rec['modes']=modes
        tags=[t for t in fields(row['Tags'],80,100) if t in features][:6]
        if tags: rec['description']='Gameplay and themes: '+', '.join(tags)+'.'
        if app in by_steam:
            old=by_steam[app]; rec.update(old)
            if modes: rec['modes']=modes
            if tags and 'description' not in old: rec['description']='Gameplay and themes: '+', '.join(tags)+'.'
        if rec['id'] in records and app not in by_steam: counts['duplicate']+=1; continue
        records[rec['id']]=rec
with open(sys.argv[2],'w',encoding='utf-8',newline='\n') as f:
    for key in sorted(records): f.write(json.dumps(records[key],ensure_ascii=False,separators=(',',':'))+'\n')
print(counts, 'records',len(records))
print({k:sum(bool(r.get(k)) for r in records.values()) for k in ('year','developers','genres','modes','description')})
