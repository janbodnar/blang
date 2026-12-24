from pathlib import Path
import re,json,hashlib,argparse

parser=argparse.ArgumentParser(description='Validate batch1 document structure and traceability; no compiler tests.')
parser.add_argument('root',nargs='?',type=Path,default=Path(__file__).resolve().parents[1])
parser.add_argument('--source-dir',type=Path,help='Optional directory containing the six retrieved source bodies, for digest verification.')
args=parser.parse_args();root=args.root
required=['CONFORMANCE.md','COMPATIBILITY.md','testdata/examples.md','docs/requirements.md','docs/sources/README.md','docs/sources/retrieval.json','docs/sources/example-manifest.json','blang-spec.md','batches.md','BATCH1-REVIEW.md']
for name in required: assert (root/name).is_file(),name
docs={str(p.relative_to(root)):p.read_text() for p in root.rglob('*.md')}
issues=[]
for name,text in docs.items():
    assert text.endswith('\n'),name
    fence=False;cols=None
    for n,line in enumerate(text.splitlines(),1):
        if line.startswith('```'):fence=not fence;cols=None;continue
        if fence:continue
        if line.startswith('|'):
            count=len(re.split(r'(?<!\\)\|',line))-2
            if cols is None:cols=count
            if count!=cols:issues.append(f'{name}:{n} table has{count} columns, expected{cols}')
        else:cols=None
    if fence:issues.append(f'{name}: unbalanced fenced block')
    linktext=re.sub(r'```.*?```|`[^`]*`','',text,flags=re.S)
    for target in re.findall(r'\[[^\]]+\]\(([^)]+)\)',linktext):
        if target.startswith(('https:','http:','#')):continue
        path=target.split('#',1)[0].split(':',1)[0]
        if path and not (root/name).parent.joinpath(path).exists():issues.append(f'{name}: missing link {target}')
assert not issues,'\n'.join(issues)

compat=docs['COMPATIBILITY.md'];conformance=docs['CONFORMANCE.md'];mapping=docs['docs/requirements.md']
decisions=set(re.findall(r'^## (D-[A-Z-]+) —',compat,re.M))
assert len(decisions)==53,len(decisions)
alltext='\n'.join(docs.values())
references=set(re.findall(r'\bD-[A-Z]+(?:-[A-Z]+)*\b',alltext))
assert references<=decisions,sorted(references-decisions)
features=re.findall(r'^\| (C\d\d) \|',conformance,re.M)
assert features==[f'C{i:02}' for i in range(1,31)],features
vs=re.findall(r'^\| (V\d\d) \|',compat,re.M)
assert vs==[f'V{i:02}' for i in range(1,15)],vs
reqs=set(re.findall(r'^\| (R-[A-Z]+) \|',docs['blang-spec.md'],re.M))
mapped=set(re.findall(r'^\| (R-[A-Z]+) \|',mapping,re.M))
assert len(reqs)==25 and reqs==mapped,(reqs,mapped)
catalog=set(re.findall(r'^\| ([A-Z]+(?:-[A-Z0-9]+)+) \| (?:both|thompson|johnson) \|',mapping,re.M))
assert len(catalog)==138,len(catalog)
for testline in re.findall(r'\*\*(?:Test groups|Verified tests):\*\*\s+([^.]+)\.',compat):
    assert set(testline.split())<=catalog,testline
for row in mapping.splitlines():
    if re.match(r'^\| R-[A-Z]+ \| \d',row):
        test_ids=re.split(r'(?<!\\)\|',row)[5].split()
        assert set(test_ids)<=catalog,test_ids
for row in conformance.splitlines():
    if re.match(r'^\| C\d\d \|',row):
        tests=re.split(r'(?<!\\)\|',row)[-2].strip().split()
        assert set(tests)<=catalog,tests

manifest=json.loads((root/'docs/sources/example-manifest.json').read_text())
assert manifest['counts']=={'T':36,'J':62,'K':87},manifest['counts']
assert len(manifest['rows'])==185
for key,count in manifest['counts'].items():
    ids=[r['id'] for r in manifest['rows'] if r['id'].startswith('EX-'+key+'-')]
    assert ids==[f'EX-{key}-{i:03}' for i in range(1,count+1)],ids
inventory={}
for line in docs['testdata/examples.md'].splitlines():
    if line.startswith('| EX-'):
        fields=re.split(r'(?<!\\)\|',line)
        inventory[fields[1].strip()]=[field.strip() for field in fields[2:-1]]
for row in manifest['rows']:
    entry=inventory[row['id']]
    if row['status'].startswith('planned'):
        assert row['test']=='TEST-'+row['id'],row
        assert entry[2]==row['status'].removeprefix('planned '),row
        assert entry[-1]==row['test'],row
    else:
        assert entry[2].startswith('excluded') and entry[3],row

batch=docs['batches.md']
statuses = re.findall(r'^\| ([1-9]) \|.*\| (Yes|No) \| *$', batch, re.M)
assert [number for number, _ in statuses] == list('123456789'), statuses
finished = sum(status == 'Yes' for _, status in statuses)
assert 1 <= finished <= 9
assert [status for _, status in statuses] == ['Yes'] * finished + ['No'] * (9 - finished), statuses
if finished >= 2:
    assert all((root / p).is_file() for p in ['go.mod', 'b/lexer.go', 'b/lexer_test.go', 'cmd/blang/main.go'])
if finished >= 7:
    covered={row['id'] for row in manifest['rows'] if row['status'].startswith('planned')}
    covered.update({'EX-J-043A', 'EX-J-046A'})
    verified=set()
    fixture_count=0
    for profile, groups in [('thompson', 'T'), ('johnson', 'JK')]:
        for fixture in (root/'testdata'/profile).glob('EX-*.b'):
            match=re.fullmatch(r'EX-([TJK])-\d{3}[A-Z]?(?:-.*)?', fixture.stem)
            assert match and match[1] in groups,fixture
            example=re.match(r'EX-[TJK]-\d{3}[A-Z]?',fixture.stem)[0]
            assert example in inventory,fixture
            assert any(fixture.with_suffix(suffix).is_file() for suffix in ('.expected','.error.json')),fixture
            verified.add(example)
            fixture_count+=1
    assert verified==covered,(covered-verified,verified-covered)
    assert fixture_count==96,fixture_count
    print(f'PASS: {len(verified)} runnable or adapted entries map to {fixture_count} native fixtures with oracles.')
assert 'Approval date: **2026-12-24**' in conformance
assert 'Approval date: **2026-12-24**' in compat
assert 'Jan explicitly approved' in docs['blang-spec.md']
assert '[VERIFY]' not in docs['blang-spec.md']
assert 'masked stored character' not in docs['blang-spec.md']
assert 'full-c' in docs['blang-spec.md']
assert 'zero through ten data arguments' in docs['blang-spec.md']
assert 'capacity words' in docs['blang-spec.md']

retrieval=json.loads((root/'docs/sources/retrieval.json').read_text())
assert len(retrieval)==6
names={'kbman':'kbman.html','bref':'bref.html','btut':'btut.html','kbman-scan':'kbman.pdf','bref-pdf':'bref.pdf','btut-pdf':'btut.pdf'}
for item in retrieval:
    assert re.fullmatch('[0-9a-f]{64}',item['sha256']) and item['bytes']>0,item['id']
    if args.source_dir:
        assert hashlib.sha256((args.source_dir/names[item['id']]).read_bytes()).hexdigest()==item['sha256'],item['id']
assert not list((root/'docs/sources').glob('*.html'))
assert not list((root/'docs/sources').glob('*.pdf'))
print(f'PASS: {len(docs)} Markdown documents: balanced fences, consistent tables, valid local links.')
print(f'PASS: {len(reqs)} requirements, {len(decisions)} decisions, {len(features)} conformance rows, {len(vs)} verification topics, {len(catalog)} test groups.')
print('PASS: all185 displayed source blocks inventoried; no redistributed manuals.')
print('PASS: all6 source-body checksums verified.' if args.source_dir else 'PASS: provenance manifest format checked; source bodies not supplied for checksum re-verification.')
print(f'PASS: approval recorded 2026-12-24; batches 1 through {finished} marked finished; spec corrections synchronized.')
