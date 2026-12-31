from pathlib import Path
import os,shutil,subprocess
r=Path(__file__).resolve().parent
os.chdir(r)
os.environ.update(GOPATH=str(r/'deps'),GOCACHE=str(r/'cache'),GOTOOLCHAIN='local')
go = r/'go/bin/go.exe' if (r/'go/bin/go.exe').exists() else 'go'
for p in Path('..').glob('*-main/go.mod'):
 d=Path(p.parent.name[:-5])
 shutil.copytree(p.parent,d,dirs_exist_ok=True)
 for f in d.glob('*.go'):
  s=f.read_text('utf8').replace('fmt.Sprintf(":%d", storagePort)', 'fmt.Sprintf("127.0.0.1:%d", storagePort)').replace('0.0.0.0:%d','127.0.0.1:%d').replace('":"+port','"127.0.0.1:"+port').replace('net.IPv4zero','net.IPv4(127,0,0,1)')
  f.write_text(s,'utf8')
 if 'require github.com/NextendoNetwork/nextendo-nex' in p.read_text():
  with (d/'go.mod').open('a') as f:f.write('\nreplace github.com/NextendoNetwork/nextendo-nex => ../nextendo-nex\n')
for d in ['sni-router','nextendo-account','nextendo-dashboard','nextendo-nncs','mario-kart-8-deluxe']+[p.parent.name for p in Path('.').glob('*/go.mod') if 'replace ' in p.read_text() and p.parent.name!='mario-kart-8-deluxe']:
 print(d,flush=True)
 subprocess.run([go,'build','-mod=mod','-o','server.exe','.'],cwd=d,check=True)
