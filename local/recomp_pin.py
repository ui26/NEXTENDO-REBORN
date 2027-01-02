from pathlib import Path
import base64
import hashlib
import socket
import ssl
from cryptography import x509
from cryptography.hazmat.primitives import serialization

def pin(cert):
    public = cert.public_key().public_bytes(serialization.Encoding.DER, serialization.PublicFormat.SubjectPublicKeyInfo)
    return base64.b64encode(hashlib.sha256(public).digest()).decode('ascii')

if __name__ == '__main__':
    cert = Path(__file__).with_name('cert.pem')
    expected = pin(x509.load_pem_x509_certificate(cert.read_bytes()))
    context = ssl.create_default_context(cafile=str(cert))
    for port in (443, 60006):
        with socket.create_connection(('127.0.0.1', port), timeout=4) as connection:
            with context.wrap_socket(connection, server_hostname='localhost') as tls:
                if pin(x509.load_der_x509_certificate(tls.getpeercert(True))) != expected:
                    raise SystemExit('Local TLS public key mismatch')
    print(expected)
