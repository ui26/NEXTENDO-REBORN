from pathlib import Path
import http.client, json, socket, subprocess, sys, time, webbrowser
from concurrent.futures import ThreadPoolExecutor

local = Path(__file__).resolve().parent
root = local.parent
ui = root / 'Ryujinx-local' / 'Ryujinx.exe'
ports = [443, 18080, 18090, *range(18100,18110), *range(18440,18450), *range(60003,60013)]

def listening(port):
    with socket.socket() as sock:
        sock.settimeout(.35)
        return sock.connect_ex(('127.0.0.1',port)) == 0

def check():
    with ThreadPoolExecutor(16) as pool:
        missing = [p for p, ok in zip(ports,pool.map(listening,ports)) if not ok]
    if missing:
        return str(missing)
    for port,path in [(18080,'/api/health'),(18090,'/healthz')]:
        c = http.client.HTTPConnection('127.0.0.1',port,timeout=2)
        try:
            c.request('GET',path)
            response = c.getresponse()
            data = response.read()
            if response.status != 200 or (port == 18080 and not json.loads(data)['ok']):
                return path
        except (OSError,ValueError,KeyError,http.client.HTTPException):
            return path
        finally:
            c.close()

if __name__ == '__main__':
    import cryptography
    if '--check' in sys.argv:
        compile((local/'start.py').read_bytes(),'start.py','exec')
        print('Service binaries:',len(list(local.glob('*/server.exe'))),'Ryujinx:',ui.exists())
        sys.exit(0)
    if not (local/'sni-router/server.exe').exists() or len(list(local.glob('*/server.exe'))) < 13:
        subprocess.run([sys.executable,local/'build.py'],check=True)
    subprocess.run([sys.executable,local/'start.py'],check=True)
    for _ in range(10):
        failure = check()
        if not failure:
            break
        time.sleep(1)
    else:
        sys.exit('Unavailable endpoints: '+failure)
    print('Nextendo ready: http://127.0.0.1:18080/  Dashboard: http://127.0.0.1:18090/')
    if '--services-only' not in sys.argv:
        webbrowser.open('http://127.0.0.1:18080/')
        if ui.exists():
            running = subprocess.check_output(['tasklist','/FI','IMAGENAME eq Ryujinx.exe','/NH'])
            if b'ryujinx.exe' not in running.lower():
                subprocess.Popen([ui],cwd=ui.parent,creationflags=subprocess.DETACHED_PROCESS)
        else:
            print('Build Ryujinx first: Ryujinx-Nextendo-main/build-local.ps1')
