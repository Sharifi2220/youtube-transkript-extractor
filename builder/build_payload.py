"""Deterministically embed only installer allowlisted files; no development ZIP distribution."""
from pathlib import Path
import hashlib, re, zipfile
root=Path(__file__).resolve().parent
main=root/'main.go'; s=main.read_text();line=re.search(r'var files = \[\]string\{([^}]+)\}',s).group(1)
names=re.findall(r'"([^"]+)"',line); assert len(names)==len(set(names))
with zipfile.ZipFile(root/'payload.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
    for name in sorted(names):
        data=(root.parent/'app'/name).read_bytes(); zi=zipfile.ZipInfo(name,(1980,1,1,0,0,0)); zi.compress_type=zipfile.ZIP_DEFLATED;zi.external_attr=0o100644<<16;z.writestr(zi,data,compresslevel=9)
hash_=hashlib.sha256((root/'payload.zip').read_bytes()).hexdigest()
main.write_text(re.sub(r'const payloadHash = "[0-9a-f]+"',f'const payloadHash = "{hash_}"',s))
print(len(names),'payload files',hash_)
