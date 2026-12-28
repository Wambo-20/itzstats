import json, os, re, subprocess, sys, tempfile, time
from pathlib import Path
with tempfile.TemporaryDirectory() as home:
    env=dict(os.environ, HOME=home, XDG_CONFIG_HOME=home)
    binary=sys.argv[1]
    class Core:
        def __enter__(self):
            self.p=subprocess.Popen([binary],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True,env=env)
            line=json.loads(self.p.stdout.readline())
            assert line['kind']=='html',line
            html=line['text']
            assert 'Dieser Mac' in html and 'Herausforderungen' in html and 'itzStats Android Hub' in html
            self.key=re.search(r"window\.native\('([a-f0-9]{48})'",html).group(1)
            self.n=0
            return self
        def call(self,op,data={}):
            self.n+=1
            self.p.stdin.write(json.dumps(dict(Key=self.key,ID=self.n,Op=op,Data=data))+'\n')
            self.p.stdin.flush()
            prefix=f'done({self.n},'
            for line in self.p.stdout:
                m=json.loads(line)
                if m.get('kind')=='js' and m['text'].startswith(prefix):
                    value,error=json.loads('['+m['text'][len(prefix):-1]+']')
                    assert not error,error
                    return value
            raise RuntimeError('No RPC reply')
        def __exit__(self,*args):
            self.p.stdin.close()
            try:self.p.wait(timeout=10)
            except subprocess.TimeoutExpired:self.p.kill();self.p.wait()
            assert self.p.returncode==0
    with Core() as c:
        assert c.call('sourceInfo')['Mode']==''
        assert c.call('sourceSave',{'Name':'local'})
    with Core() as c:
        assert c.call('sourceInfo')['Mode']=='local'
        assert c.call('status')['version']=='0.6.19'
        assert c.call('achievements')
    config=Path(home)/'Library'/'Application Support' if sys.platform=='darwin' else Path(home)
    assert (config/'itzStats'/'statistik.db').exists()
    print('Local core, source selection and achievements smoke test passed')
