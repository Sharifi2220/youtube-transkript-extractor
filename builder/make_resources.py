"""Build a minimal AMD64 COFF resource object from original ICO and manifest."""
import struct as s, zipfile, pathlib
root=pathlib.Path(__file__).parent
with zipfile.ZipFile(root/'payload.zip') as z: ico=z.read('transcriptflow.ico')
_,kind,count=s.unpack_from('<HHH',ico); assert kind==1
resources={3:{},14:{},24:{}}
group=bytearray(s.pack('<HHH',0,1,count))
for i in range(count):
    w,h,c,r,p,b,n,o=s.unpack_from('<BBBBHHII',ico,6+i*16)
    assert o+n<=len(ico)
    resources[3][i+1]={1033:ico[o:o+n]}
    group+=s.pack('<BBBBHHIH',w,h,c,r,p,b,n,i+1)
resources[14][1]={1033:bytes(group)}
resources[24][1]={1033:b'''<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
<assemblyIdentity version="0.4.5.0" processorArchitecture="amd64" name="TranscriptFlow.Setup" type="win32"/>
<description>TranscriptFlow development preview setup</description>
<dependency><dependentAssembly><assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/></dependentAssembly></dependency>
<trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo>
<compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1"><application><supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/></application></compatibility>
</assembly>'''}
buf=bytearray(); leaves=[];relocs=[]
def directory(mapping):
    pos=len(buf);buf.extend(s.pack('<IIHHHH',0,0,0,0,0,len(mapping)));buf.extend(bytes(8*len(mapping)))
    for i,(ident,val) in enumerate(sorted(mapping.items())):
        entry=pos+16+i*8
        if isinstance(val,dict): off=directory(val)|0x80000000
        else: off=len(buf);buf.extend(bytes(16));leaves.append((off,val))
        s.pack_into('<II',buf,entry,ident,off)
    return pos
assert directory(resources)==0
for off,data in leaves:
    while len(buf)%4:buf.append(0)
    start=len(buf);buf.extend(data);s.pack_into('<IIII',buf,off,start,len(data),0,0);relocs.append(s.pack('<IIH',off,0,3))
while len(buf)%4:buf.append(0)
raw=60; rp=raw+len(buf);sp=rp+10*len(relocs)
header=s.pack('<HHIIIHH',0x8664,1,0,sp,1,0,0)
section=s.pack('<8sIIIIIIHHI',b'.rsrc\0\0\0',0,0,len(buf),raw,rp,0,len(relocs),0,0x40300040)
symbol=s.pack('<8sIhHBB',b'.rsrc\0\0\0',0,1,0,3,0)
(root/'resources_windows_amd64.syso').write_bytes(header+section+buf+b''.join(relocs)+symbol+s.pack('<I',4))
