"""Build AMD64 COFF resources for the Go Windows linker; no external toolchain."""
from pathlib import Path
from struct import pack,unpack_from,pack_into
ROOT=Path(__file__).resolve().parent

def version_block(key, value=b'', kind=0, children=()):
    key=key.encode('utf-16le')+b'\0\0'
    head=pack('<HHH',0,len(value)//2 if kind==1 else len(value),kind)+key
    head+=b'\0'*((-len(head))%4)
    body=head+value
    for c in children:
        body+=b'\0'*((-len(body))%4)+c
    return pack('<H',len(body))+body[2:]

def t(key,value):return version_block(key,(value+'\0').encode('utf-16le'),1)
def version():
    ms=(1<<16)|9;ls=1<<16
    fixed=pack('<13I',0xFEEF04BD,0x10000,ms,ls,ms,ls,0x3f,0,0x40004,1,0,0,0)
    strings=version_block('040904B0',children=[t('CompanyName','Store Tools'),t('FileDescription','Bin Tag - Zebra Label Utility'),t('FileVersion','1.9.1'),t('InternalName','Bin_Tag'),t('OriginalFilename','Bin_Tag.exe'),t('ProductName','Store Tools - Bin Tag'),t('ProductVersion','1.9.1')],kind=1)
    s=version_block('StringFileInfo',kind=1,children=[strings])
    v=version_block('VarFileInfo',kind=1,children=[version_block('Translation',pack('<HH',0x409,1200))])
    return version_block('VS_VERSION_INFO',fixed,children=[s,v])

ico=(ROOT/'bin-tag.ico').read_bytes()
_,kind,count=unpack_from('<HHH',ico);assert kind==1
icons={};group=pack('<HHH',0,1,count)
for i in range(count):
    w,h,n,res,planes,bits,size,offset=unpack_from('<BBBBHHII',ico,6+16*i)
    assert planes==1 and bits==32, "ICO must declare 1 plane and 32 bits"
    icons[i+1]={1033:ico[offset:offset+size]}
    group+=pack('<BBBBHHIH',w,h,n,res,planes,bits,size,i+1)
tree={3:icons,14:{1:{1033:group}},16:{1:{1033:version()}}}
data=bytearray();relocs=[];leaves=[]
def alloc(n):
    at=len(data);data.extend(b'\0'*n);return at
def directory(node):
    at=alloc(16+8*len(node))
    pack_into('<IIHHHH',data,at,0,0,0,0,0,len(node))
    for i,(ident,value) in enumerate(sorted(node.items())):
        if isinstance(value,dict): offs=directory(value)|0x80000000
        else: offs=alloc(16);leaves.append((offs,value))
        pack_into('<II',data,at+16+i*8,ident,offs)
    return at
directory(tree)
for at,value in leaves:
    data.extend(b'\0'*((-len(data))%4))
    offs=len(data);data.extend(value);pack_into('<IIII',data,at,offs,len(value),0,0)
    relocs.append(pack('<IIH',at,0,3)) # IMAGE_REL_AMD64_ADDR32NB relative to .rsrc
data.extend(b'\0'*((-len(data))%4));rb=b''.join(relocs)
head=pack('<HHIIIHH',0x8664,1,0,60+len(data)+len(rb),1,0,0)
sec=pack('<8sIIIIIIHHI',b'.rsrc',0,0,len(data),60,60+len(data),0,len(relocs),0,0x40000040)
sym=pack('<8sIhHBB',b'.rsrc',0,1,0,3,0)
(ROOT.parent/'resource_windows_amd64.syso').write_bytes(head+sec+data+rb+sym+pack('<I',4))
