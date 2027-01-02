from pathlib import Path
import sys,os,json,secrets,subprocess,datetime,ipaddress,socket
from cryptography import x509
from cryptography.hazmat.primitives import hashes,serialization
from cryptography.hazmat.primitives.asymmetric import rsa
r=Path(__file__).resolve().parent
os.chdir(r)
if not Path('cert.pem').exists():
 k=rsa.generate_private_key(public_exponent=65537,key_size=2048)
 n=x509.Name([x509.NameAttribute(x509.NameOID.COMMON_NAME,'localhost')])
 t=datetime.datetime.now(datetime.timezone.utc)
 c=x509.CertificateBuilder().subject_name(n).issuer_name(n).public_key(k.public_key()).serial_number(x509.random_serial_number()).not_valid_before(t-datetime.timedelta(days=1)).not_valid_after(t+datetime.timedelta(days=365)).add_extension(x509.SubjectAlternativeName([x509.DNSName('localhost'),x509.IPAddress(ipaddress.ip_address('127.0.0.1'))]),False).sign(k,hashes.SHA256())
 Path('key.pem').write_bytes(k.private_bytes(serialization.Encoding.PEM,serialization.PrivateFormat.PKCS8,serialization.NoEncryption()))
 Path('cert.pem').write_bytes(c.public_bytes(serialization.Encoding.PEM))
if not Path('keys.json').exists():Path('keys.json').write_text(json.dumps({x:secrets.token_hex(32) for x in ['NEXTENDO_SECRET','NEXTENDO_INTERNAL_KEY','NEXTENDO_SIGN_KEY','NEXTENDO_SECURE_PASSWORD','DASH_TOKEN']}))
base='http://127.0.0.1:18080'
env=dict(os.environ,**json.loads(Path('keys.json').read_text()))
env.update(NEXTENDO_LOCAL_RECOMP='1',NEXTENDO_STATIC=str(r.parent/'nextendo-site-main'),NEXTENDO_BASE_URL=base,NEXTENDO_ACCOUNT_URL=base,DASH_ACCOUNT_URL=base,NEXTENDO_HOST='127.0.0.1',NEXTENDO_REQUIRE_ACCOUNT='1',NEXTENDO_PROXY_PROTOCOL='0',CERT_FILE=str(r/'cert.pem'),KEY_FILE=str(r/'key.pem'),PORT='18080',NNCS_SERVER_IP='127.0.0.1',NNCS_NAT_FILE=str(r/'nat.json'),NNCS_TYPE_FILE=str(r/'types.json'))
games='mario-kart-8-deluxe splatoon-2 super-smash-bros-ultimate animal-crossing-new-horizons minecraft arms luigis-mansion-3 mario-strikers mario-tennis-aces super-mario-maker-2'.split()
for i,k in enumerate(['MK8','S2','SSBU','ACNH','MC']):env['DASH_'+k+'_URL']='http://127.0.0.1:'+str(18100+i)
for i,name in enumerate(games+['nextendo-account','nextendo-dashboard']):
 if '--account-only' in sys.argv and name!='nextendo-account':continue
 d=r/name
 if not (d/'server.exe').exists():continue
 port=18100+i if i<10 else [18080,18090,10025][i-10]
 if i<12:
  with socket.socket() as s:
   s.settimeout(.15)
   if s.connect_ex(('127.0.0.1',port))==0:continue
 elif (d/'pid').exists() and subprocess.run(['powershell.exe','-NoProfile','-Command','if(Get-Process -Id '+str(int((d/'pid').read_text()))+' -ErrorAction SilentlyContinue){exit 0}else{exit 1}']).returncode==0:continue
 with (d/'run.log').open('ab') as log:
  peer_file=r/'acnh-peer.local'
  peer=peer_file.read_text('ascii').strip() if name=='animal-crossing-new-horizons' and peer_file.exists() else ''
  p=subprocess.Popen([d/'server.exe'],cwd=d,env=dict(env,ACNH_LOCAL_PEER_IP=peer,DASH_PORT=str(port),AUTH_PORT=str(18440+i),SECURE_PORT=str(60003+i)),stdin=subprocess.DEVNULL,stdout=log,stderr=log,creationflags=subprocess.CREATE_NO_WINDOW)
  (d/'pid').write_text(str(p.pid))
  print(name,p.pid,port)
if '--account-only' in sys.argv:sys.exit(0)
d=r/'sni-router'
with socket.socket() as s:
 s.settimeout(.2)
 if s.connect_ex(('127.0.0.1',443))!=0:
  with (d/'run.log').open('ab') as log:
   p=subprocess.Popen([d/'server.exe'],cwd=d,env=dict(env,SNI_LISTEN='127.0.0.1:443',BACKEND_ACNH='127.0.0.1:18443',BACKEND_DEFAULT='127.0.0.1:18443',BACKEND_MK8='127.0.0.1:18440',BACKEND_SSBU='127.0.0.1:18442',BACKEND_ARMS='127.0.0.1:18445'),stdin=subprocess.DEVNULL,stdout=log,stderr=log,creationflags=subprocess.CREATE_NO_WINDOW)
   (d/'pid').write_text(str(p.pid))
