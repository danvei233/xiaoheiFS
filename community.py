"""Discussion snapshots are public, read-only and never signed as a trust root."""
import re,os,json,subprocess,sys
from pathlib import Path
import yaml

def gh(*args):
    return json.loads(subprocess.check_output(['gh','api',*args]))
def discussion(repo,number):
    owner,name=repo.split('/')
    query="""query($owner:String!,$name:String!,$number:Int!,$cursor:String){
      repository(owner:$owner,name:$name){discussion(number:$number){comments(first:50,after:$cursor){
      pageInfo{hasNextPage endCursor}
      nodes{id url body createdAt updatedAt isMinimized author{__typename login ... on User{databaseId}}
        replies(first:100){nodes{author{login} body isMinimized}}}
    }}}}"""
    cursor=None
    while True:
        args=['graphql','-f','query='+query,'-f','owner='+owner,'-f','name='+name,'-F','number='+str(number)]
        if cursor:args+=['-f','cursor='+cursor]
        result=gh(*args)['data']['repository']['discussion']['comments']
        yield from result['nodes']
        if not result['pageInfo']['hasNextPage']:break
        cursor=result['pageInfo']['endCursor']

def aggregate(comments,owner,ledger):
    active={}
    ordinary=[]
    for c in comments:
        user=c.get('author') or {}
        uid=str(user.get('databaseId') or '')
        if not uid or user.get('__typename')!='User':continue
        lines=c['body'].strip().splitlines()
        label=lines[0] if lines else ''
        score=re.fullmatch(r'/rate ([1-5])',label)
        ver=re.fullmatch(r'version: v?([0-9]+[.][0-9]+[.][0-9]+(?:-beta[.][0-9]+)?)',lines[1]) if len(lines)>1 else None
        rec=dict(user=user['login'],url=c['url'],stars=0,version='',body=c['body'][:3500],time=c['updatedAt'],replies=[])
        for r in c.get('replies',{}).get('nodes',[]):
            if r.get('author') and not r.get('isMinimized'):
                rec['replies'].append(dict(user=r['author']['login'],body=r['body'][:1200]))
        if not score or uid==str(owner):
            if not c.get('isMinimized') and not label.startswith('/rate'):ordinary.append(rec)
            continue
        key=[c['updatedAt'],c['id']]
        if key<ledger.get(uid,[]):continue
        ledger[uid]=key
        active.pop(uid,None)
        if c.get('isMinimized'):continue
        rec.update(stars=int(score[1]),version=ver[1] if ver else '',body='\n'.join(lines[2 if ver else 1:])[:3500])
        active[uid]=rec
    return sorted([*ordinary,*active.values()],key=lambda r:r['time'],reverse=True)

def sync():
    ledger=Path('review-watermarks.json')
    last=json.loads(ledger.read_text()) if ledger.exists() else {}
    results={}
    owners=yaml.safe_load(Path('publishers.yaml').read_text())
    for path in Path('plugins').glob('*.yaml'):
        p=yaml.safe_load(path.read_text());number=p.get('discussion')
        if not number:continue
        rows=aggregate(discussion(os.environ['GITHUB_REPOSITORY'],int(number)),owners[p['publisher']]['owner_id'],last.setdefault(p['id'],{}))
        results[p['id']]=rows
        dest=Path('v1/reviews')/p['id'];dest.mkdir(exist_ok=True,parents=True)
        for old in dest.glob('*.json'):old.unlink()
        for i in range(0,len(rows),20):
            (dest/(str(i//20+1)+'.json')).write_text(json.dumps(rows[i:i+20],ensure_ascii=False))
    raw=json.dumps(results,ensure_ascii=False).encode()
    if len(raw)>4<<20:raise ValueError('review archive too large')
    Path('v1/reviews.json').write_bytes(raw)
    ledger.write_text(json.dumps(last,sort_keys=True))

def discover():
    known={v['repo_id'] for v in yaml.safe_load(Path('publishers.yaml').read_text()).values()}
    denied=set(yaml.safe_load(Path('denied.yaml').read_text()))
    for page in range(1,11):
        rows=gh('search/repositories?q=topic:xiaoheifs-plugin+archived:false+fork:false&per_page=100&page='+str(page))['items']
        for r in rows:
            if r['id'] in known|denied or r['archived'] or r['fork'] or r['disabled'] or not r.get('license') or 'xiaohei' in r['owner']['login'].lower():continue
            known.add(r['id'])
            print(r['id'],r['html_url'])
        if len(rows)<100:break

if __name__=='__main__':
    {'reviews':sync,'discover':discover}[sys.argv[1]]()
