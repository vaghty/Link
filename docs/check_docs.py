"""Run from docs/. Validate contract, mocks, route map, evidence and local links."""
import csv,json,os,re,yaml
from pathlib import Path
from openapi_spec_validator import validate
from jsonschema import Draft202012Validator
api=yaml.safe_load(Path('contracts/openapi.yaml').read_text())
validate(api)
mocks=json.loads(Path('contracts/mocks.json').read_text())
seen=set()
for path,methods in api['paths'].items():
    for method,op in methods.items():
        key=op['operationId']
        assert key not in seen
        seen.add(key)
        for k,body in [('request',op.get('requestBody')),('response',op['responses']['200'])]:
            value=mocks[key][k]
            if not body:
                assert value is None
                continue
            schema=body['content']['application/json']['schema']
            Draft202012Validator(dict(schema,components=api['components'])).validate(value)
assert seen==set(mocks)
pages=json.loads(Path('design/pages.json').read_text())
ids={p['id'] for p in pages}
assert ids==set(range(1,33)) and len(pages)==32
for p in pages:
    assert set(p['links'])<=ids
    assert Path('design',p['art']+'.png').read_bytes()[:8]==b'\x89PNG\r\n\x1a\n'
    verb,endpoint=p['api'].split()
    assert verb.lower() in api['paths'][endpoint]
assert json.dumps(pages,ensure_ascii=False) in Path('design/atlas.html').read_text()
assert len(list(csv.DictReader(open('evidence.csv'))))>=len(pages)
def markdown_files():
    for root, dirs, files in os.walk(".."):
        dirs[:] = [d for d in dirs if d not in {".git", "node_modules", ".next", ".venv"}]
        for name in files:
            if name.endswith(".md"):
                yield Path(root, name)

for p in markdown_files():
    for link in re.findall(r'\]\(([^)]+)\)',p.read_text()):
        if not link.startswith(('https://','http://','#')):
            assert (p.parent/link.split('#')[0]).exists(),(p,link)
print(len(seen),'operations,',len(api['components']['schemas']),'schemas,',len(ids),'views. Contract, examples, routes and local links OK.')
