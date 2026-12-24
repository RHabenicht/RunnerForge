#!/usr/bin/env python3
"""Convert a user-owned NSRCG 2005 installation to typed, filtered JSON.
Original data is not fetched from third-party repositories.
The sr3data project informed the analysis of the original pipe/tree structures;
this implementation is independent and carries source metadata and exclusions.
"""
from __future__ import annotations
import argparse, json, re, collections, pathlib, hashlib

REMOVED = {'sr1','sr2','tss','cb1','cb2','cb3','cb4','cp','pw','n/sl','nagee','nagee7','nagee8','nagee9','adh','bjf','ray'}
# Only explicitly approved legacy source codes may enter the catalog.
# Original r3 records require individual verification against Revised. The
# verified subset below receives a separate r3r citation; r3 stays excluded.
APPROVED = {'sr3', 'src', 'cc', 'mits', 'mm', 'mat', 'sota', 'sta2', 'twl', 'yotc', 'r3r'}
# Keep legacy house skills and duplicate spellings available to saved
# characters without offering them as printed default skill choices.
CUSTOM_ONLY_SKILLS = {
    'AC:Mythos:Folklore', 'Artisan', 'Performance', 'Forgery',
    'MA:Juijitsu', 'MA:Kick Boxing',
}
TYPED_SKILL_GROUPS = {'Area Knowledge(AK)Knowledge skills'}
FILES = {'gear':'GEAR.DAT','cyberware':'cyber.dat','bioware':'bioware.dat','adept_powers':'adept.dat','spells':'SPELLS.DAT','vehicles':'vehicles.dat','cyberdecks':'DECK.dat','edges_flaws':'EDGE.DAT','magic_gear':'MAGEGEAR.DAT','contacts':'contacts.dat','skills':'SKILLS.DAT','totems':'TOTEMS.DAT'}
TYPE_LINE=re.compile(r'^0-(\d+)\|')
ITEM_LINE=re.compile(r'^(\d+)-\*\s*(.*?)\s+(\d+)$')
SOURCE_REF=re.compile(r'\b([a-z][a-z0-9/]+)\.(\d+|[x?]{2,3}|[a-z]\d+)\b',re.I)
REVISED_VEHICLES = pathlib.Path(__file__).parent / 'go/data/verified_rigger3_revised_vehicles.json'

def load_books(base):
    books=[]
    for l in (base/'books.dat').read_text(encoding='cp1252').splitlines():
        if not l.strip() or l.startswith('!') or ';' not in l:continue
        n,abbr=l.split(';',1)
        d=n.strip().startswith('*')
        name=n.strip().removeprefix('*').strip(); abbr=abbr.strip().lower()
        books.append(dict(name=name,code=abbr,default=d,allowed=abbr in APPROVED))
    return books

def refs(fields,known):
    alltext=' '.join(str(v) for v in fields)
    # Avoid treating numbers, measurements or snippets as sourcebook names.
    return sorted(set(x.lower() for x,n in SOURCE_REF.findall(alltext) ))

def valid(rec, allowed):
    rr=rec['sources']
    return bool(rr) and all(r in allowed for r in rr)


def verify_revised_vehicles(books, records):
    """Promote only vehicle rows checked against the user's Revised scan.

    The manifest pins names and printed pages to the original stable IDs.
    A changed source row must be reviewed before it can be promoted.
    """
    checked = json.loads(REVISED_VEHICLES.read_text(encoding='utf-8'))
    if len({row['id'] for row in checked}) != len(checked):
        raise ValueError('Duplicate verified vehicle ID')
    verified = {row['id']: row for row in checked}
    for record in records:
        row = verified.get(record['id'])
        if row is None:
            continue
        if record['kind'] != 'vehicles' or record['name'] not in (row['name'], row.get('rename')):
            raise ValueError(f'Vehicle {record["id"]} no longer matches the verified source row')
        if 'r3r' in record['sources']:
            if record['id'] == 5291:
                fields = record['fields']
                if (fields.get('Seating') not in ('2d+1x', '2+1b') or
                        fields.get('Entry') not in (None, '2d+1x')):
                    raise ValueError('GMC 4201 changed since Revised p. 169 seating verification')
                fields.update(row['corrections'])
            continue  # Rechecking an already curated catalog is idempotent.
        if 'r3' not in record['sources'] or not re.search(r'\br3\.\d+\b', record['fields'].get('Book.Page', '')):
            raise ValueError(f'Vehicle {record["id"]} lost its original Rigger 3 citation')
        digest = hashlib.sha256(json.dumps(record['fields'], sort_keys=True, ensure_ascii=False).encode('utf-8')).hexdigest()
        if digest != row['legacy_fields_sha256']:
            raise ValueError(f'Vehicle {record["id"]} changed since its Revised comparison')
        record['name'] = row.get('rename', row['name'])
        record['sources'] = ['r3r' if code == 'r3' else code for code in record['sources']]
        record['fields']['Book.Page'] = re.sub(
            r'\br3\.\d+\b', f'r3r.{row["page"]}', record['fields']['Book.Page']
        )
        record['fields'].update(row.get('corrections', {}))
    if not any(book['code'] == 'r3r' for book in books):
        books.append(dict(name='Rigger 3 Revised', code='r3r', default=True, allowed=True))

def verify_core_name_corrections(records):
    for record in records:
        skill_names = {
            8249: ('Pole Arms:Staffs', 'Pole Arms/Staffs', 'sr3.86'),
            8256: ('Unarmed Combat-SR3', 'Unarmed Combat', 'sr3.86'),
        }
        if record['id'] in skill_names:
            old, printed, reference = skill_names[record['id']]
            if (record['kind'] != 'skills' or record['name'] not in (old, printed)
                    or 'sr3' not in record['sources']
                    or record['fields'].get('page_reference') != reference):
                raise ValueError(f'SR3 skill ID {record["id"]} changed before name correction')
            record['name'] = printed
            continue
        if record['id'] != 2490:
            continue
        if (record['kind'] != 'gear' or record['name'] not in
                ('Sony CB500 Cybercam', 'Sony CB5000 Cybercam') or
                'sr3' not in record['sources'] or
                record['fields'].get('Book.Page') != 'sr3.292' or
                record['fields'].get('$Cost') != '2700'):
            raise ValueError('Sony Cybercam ID 2490 changed since SR3 p. 292 verification')
        record['name'] = 'Sony CB5000 Cybercam'

def parse_generic(path,kind,known):
    types={};branch=[];out=[];warnings=[]
    for lineno,line in enumerate(path.read_text(encoding='cp1252',errors='replace').splitlines(),1):
        line=line.strip('\ufeff\r\n')
        if not line or line.lstrip().startswith('!'):continue
        t=TYPE_LINE.match(line)
        if t:
            ss=[x.strip() for x in line.rstrip('|').split('|')]
            if len(ss)<3:continue
            ty=int(t.group(1));names=ss[3:]
            types[ty]=(ss[1],names)
            continue
        m=ITEM_LINE.match(line.split('|',1)[0])
        if m and '|' in line:
            depth=int(m.group(1));name=m.group(2).strip()
            ty=int(m.group(3));fields=[x.strip() for x in line.split('|')[1:]]
            if ty not in types:
                warnings.append(f'{kind}:{lineno}: unknown type {ty}');continue
            tn,fn=types[ty]
            attrs={key:fields[ix] if ix<len(fields) else '' for ix,key in enumerate(fn)}
            if len(fields)>len(fn):attrs['_extra_fields']=fields[len(fn):]
            category=' / '.join(branch[:depth-1])
            r=refs(attrs.values(),known)
            out.append(dict(name=name,kind=kind,group=tn,category=category,fields=attrs,sources=r,origin=f'{path.name}:{lineno}'))
            continue
        # Branch begins with N-; for book-specific data as well as nested weapon groups.
        h=re.match(r'^([1-9])-([^|]+)$',line)
        if h:
            depth=int(h.group(1))
            branch=branch[:depth-1]+[h.group(2).strip()]
            continue
        # Some files have e.g '* Item', handled via fallback for fewer cases.
        if not line.startswith(('!','#')):warnings.append(f'{kind}:{lineno}: unsupported line {line[:45]}')
    return out,warnings

def parse_skills(path,known):
    out=[]; cls='';current=None
    for lineno,line in enumerate(path.read_text(encoding='cp1252',errors='replace').splitlines(),1):
        if not line.strip() or line.startswith('!'):continue
        if line.startswith('#'):
            cls=line.lstrip('#').strip();continue
        if line.startswith(' '):
            if current and ('|' in line or line.strip().endswith('->')):
                current['fields'].setdefault('specializations',[]).append(line.strip())
            continue
        pts=line.split('|'); nm=pts[0].strip()
        if not nm or '(' not in nm:continue
        name,attrib=nm.rsplit('(',1);attrib=attrib.rstrip(')')
        source=pts[1].strip() if len(pts)>1 else ''
        rr=refs([source],known)
        current=dict(name=name,kind='skills',group=cls,category=attrib,fields={'attribute':attrib,'page_reference':source,'notes':pts[2] if len(pts)>2 else '', 'specializations':[]},sources=rr,origin=f'{path.name}:{lineno}')
        out.append(current)
    return out,[]

def parse_contacts(path,known):
    out=[];category=''
    for lineno,line in enumerate(path.read_text(encoding='cp1252',errors='replace').splitlines(),1):
        raw=line.strip()
        if not raw or raw.startswith(('!','0-')):continue
        h=re.match(r'^1-(.*)$',raw)
        if h:category=h.group(1).strip();continue
        item=re.match(r'^2-\*\s*(.*)$',raw)
        if item:
            name=item.group(1).strip()
            if name:
                out.append(dict(name=name,kind='contacts',group='Contacts',category=category,fields={},sources=[],origin=f'{path.name}:{lineno}'))
    return out,[]

def parse_totems(path,known):
    out=[];category='';current=None
    for lineno,line in enumerate(path.read_text(encoding='cp1252',errors='replace').splitlines(),1):
        t=line.strip()
        if not t or t.startswith('!'):continue
        if t.startswith('\\'):
            category=t[1:].strip();continue
        if t.startswith('*'):
            parts=t[1:].split('|');name=parts[0].strip();page=parts[1].strip() if len(parts)>1 else ''
            current=dict(name=name,kind='totems',group='Totems',category=category,fields={'page_reference':page,'type':parts[2].strip() if len(parts)>2 else '','description':''},sources=refs([page],known),origin=f'{path.name}:{lineno}')
            out.append(current)
        elif current:current['fields']['description']+=' '+t
    return out,[]

def verify_adept_attribute_corrections(records):
    """Correct the six SR3 p.169 legacy modifier tokens without changing IDs."""
    corrections = {
        4832: ('Imp. Phys. Attr.(BOD)*', '+1ROD', '+1BOD', '0.50'),
        4833: ('Imp. Phys. Attr.(BOD)>RACMOD*', '+1ROD', '+1BOD', '1.00'),
        4834: ('Imp. Physical Attr.(STR)*', '+1RTR', '+1STR', '0.50'),
        4835: ('Imp. Phys. Attr.(STR)>RACMOD*', '+1RTR', '+1STR', '1.00'),
        4836: ('Imp. Physical Attr.(QCK)*', '+1RCK', '+1QCK', '0.50'),
        4837: ('Imp. Phys. Attr.(QCK)>RACMOD*', '+1RCK', '+1QCK', '1.00'),
    }
    for record in records:
        if record['id'] not in corrections:
            continue
        name, old, correct, cost = corrections[record['id']]
        fields = record['fields']
        if (record['kind'] != 'adept_powers' or record['name'] != name
                or fields.get('Book.Page') != 'sr3.169'
                or fields.get('Mods') not in (old, correct)
                or fields.get('AdeptCost') != cost):
            raise ValueError(f'Adept power {record["id"]} changed before SR3 correction')
        fields['Mods'] = correct


def verify_cyberlimb_corrections(records):
    """SR3 pp.301–303; Man & Machine pp.28, 32–40, 45 and equipment table."""
    corrections = {
        4348: {'Book.Page': 'mm.39', 'Street Index': '1.50', 'Capacity': '1 ECU/point'},
        4345: {'Book.Page': 'mm.37'},
        4390: {'Book.Page': 'mm.37', 'Street Index': '2.00'},
        4416: {'LegalCode': '5P-N', 'Capacity': '4 ECU'},
        4417: {'LegalCode': '4P-R', 'Capacity': '4 ECU'},
        4428: {'LegalCode': 'Legal', 'Capacity': '2 ECU'},
        4429: {'LegalCode': 'Legal', 'Capacity': '4 ECU'},
        4430: {'LegalCode': '5P-Q', 'Capacity': '0.25 ECU'},
        4449: {'$Cost': '25000'},
        4525: {'Book.Page': 'sr3.303', 'Availability': '6/4 days', 'Street Index': '1.50', 'Capacity': '0.5 ECU'},
        4534: {'LegalCode': 'Legal', 'Capacity': '3 ECU'},
    }
    for id in range(4376, 4379):
        corrections[id] = {'Availability': '6/4 days'}
    for id in range(4391, 4416):
        corrections[id] = {'LegalCode': '4P-Q' if id <= 4395 else 'Legal',
                           'Capacity': f'{id-4390 if id <= 4395 else (id-(4395 if id<=4405 else 4405))*0.5:g} ECU'}
    for id, ecu in {4323:3,4324:1,4325:5,4326:10,4327:2,4328:4,4329:1,4331:1,
                    4333:7,4334:2,4335:10,4336:20,4337:4,4338:8,4339:2,4341:2,
                    4345:10,4447:3,4448:5,4449:5,4450:7,4451:7,4452:7}.items():
        corrections.setdefault(id, {})['Capacity'] = f'{ecu} ECU'
    for id in (4330,4332,4340,4342):
        corrections[id] = {'Capacity':'1 ECU'}
    for id in range(4349, 4379):
        if id <= 4372:
            level = ((id-4349) if id <= 4360 else (id-4361))//2+1
        else:
            level = id-(4369 if id<=4375 else 4372)
        ecu = max(0,level-3)
        corrections.setdefault(id,{})['Capacity'] = f'{ecu} ECU per limb'
    for record in records:
        fields = corrections.get(record['id'])
        if fields is None:
            continue
        if record['kind'] != 'cyberware':
            raise ValueError(f'Unexpected cyberlimb data ID {record["id"]}')
        record['fields'].update(fields)


def write_catalog(books, records, warnings, outpath, quarantine_path):
    """Partition records without renumbering existing character references."""
    verify_revised_vehicles(books, records)
    verify_core_name_corrections(records)
    verify_adept_attribute_corrections(records)
    verify_cyberlimb_corrections(records)
    allowed = {book['code'] for book in books if book['code'] in APPROVED}
    for book in books:
        book['allowed'] = book['code'] in allowed
    ids = [record['id'] for record in records]
    if len(ids) != len(set(ids)) or any(value <= 0 for value in ids):
        raise ValueError('Catalog IDs must be unique positive integers')
    retained = []
    quarantine = []
    for record in sorted(records, key=lambda item: item['id']):
        # Inspect complete fields, including descriptions and specializations.
        citations = refs(record['fields'].values(), allowed)
        record['sources'] = sorted(set(record['sources']) | set(citations))
        if record['kind'] == 'skills' and (record.get('name') in CUSTOM_ONLY_SKILLS
                                          or record.get('group') in TYPED_SKILL_GROUPS):
            quarantine.append(record)
        elif valid(record, allowed):
            retained.append(record)
        else:
            quarantine.append(record)
    statistics = {
        kind: {
            'read': sum(record['kind'] == kind for record in records),
            'retained': sum(record['kind'] == kind for record in retained),
            'excluded': sum(record['kind'] == kind for record in quarantine),
        }
        for kind in FILES
    }
    payload = dict(
        schema='nsrcgii.catalog.v1',
        source='Local user-supplied NSRCG 2005 installer',
        edition='SR3', books=books, entries=retained,
        statistics=statistics, parser_warnings=warnings,
    )
    for path, content in [(outpath, payload), (quarantine_path, quarantine)]:
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(
            json.dumps(content, ensure_ascii=False, separators=(',', ':')),
            encoding='utf-8',
        )
    return payload


def build(base, outpath, quarantine_path):
    books = load_books(base)
    known = {book['code'] for book in books}
    entries = []
    warnings = []
    for kind, name in FILES.items():
        path = base / name
        if not path.exists():
            raise FileNotFoundError(path)
        parsers = {
            'skills': parse_skills,
            'contacts': parse_contacts,
            'totems': parse_totems,
        }
        if kind in parsers:
            records, issues = parsers[kind](path, known)
        else:
            records, issues = parse_generic(path, kind, known)
        entries.extend(records)
        warnings.extend(issues)
    for index, record in enumerate(entries, 1):
        record['id'] = index
    return write_catalog(books, entries, warnings, outpath, quarantine_path)


if __name__ == '__main__':
    root = pathlib.Path(__file__).parent
    parser = argparse.ArgumentParser()
    inputs = parser.add_mutually_exclusive_group(required=True)
    inputs.add_argument('--original', type=pathlib.Path)
    inputs.add_argument('--catalog', type=pathlib.Path,
                        help='Recheck an existing catalog together with --quarantine')
    parser.add_argument('--output', type=pathlib.Path,
                        default=root / 'go/srcapp/catalog.json')
    parser.add_argument('--quarantine', type=pathlib.Path,
                        default=root / 'go/data/quarantine.json')
    args = parser.parse_args()
    if args.catalog:
        existing = json.loads(args.catalog.read_text(encoding='utf-8'))
        excluded = json.loads(args.quarantine.read_text(encoding='utf-8'))
        obj = write_catalog(
            existing['books'], existing['entries'] + excluded,
            existing['parser_warnings'], args.output, args.quarantine,
        )
    else:
        obj = build(args.original, args.output, args.quarantine)
    print('Retained', len(obj['entries']))
    print('Quarantined', sum(row['excluded'] for row in obj['statistics'].values()))
