"""One-time local author enrollment. Never print the private seed."""
import base64,os,sys
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
out=Path(sys.argv[1]).resolve()
if Path.cwd() in out.parents:raise ValueError('choose a path outside this repository')
pub=Path('internal/pkg/plugintrust/author.pub')
if pub.exists():raise ValueError('existing public key')
pub.parent.mkdir(parents=True,exist_ok=True)
seed=os.urandom(32)
with os.fdopen(os.open(out,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600),'wb') as f:f.write(base64.b64encode(seed)+b'\n')
pub.write_bytes(base64.b64encode(Ed25519PrivateKey.from_private_bytes(seed).public_key().public_bytes(Encoding.Raw,PublicFormat.Raw))+b'\n')
