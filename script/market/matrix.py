from package import *
target=os.environ['TARGET']
assert target in TARGETS
tag=os.environ['GITHUB_REF_NAME']
paths=[m for m in (BASE/'plugins').glob('*/*/manifest.json') if m.parent.name+'-v'+json.loads(m.read_bytes())['version']==tag]
if len(paths)!=1:raise ValueError('expected exactly one plugin with this tag')
p=paths[0].parent
pkg=p.parent.name+'_'+ALIASES.get(p.name,p.name)
goos,arch=target.split('_')
out=ROOT/'build'/target/pkg
out.parent.mkdir(exist_ok=True,parents=True)
subprocess.run(['go','build','-buildvcs=false','-trimpath','-ldflags=-s -w','-o',out,'./plugin-demo/pluginv1/'+pkg],env=dict(os.environ,CGO_ENABLED='0',GOOS=goos,GOARCH=arch),check=True)
