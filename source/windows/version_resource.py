"""Generate Windows x64 COFF icon and version resource without external tooling."""
import pathlib, re, struct

root=pathlib.Path(__file__).resolve().parent
version=re.search(r'const desktopVersion = "([0-9.]+)"',(root/'release_check.go').read_text()).group(1)
major,minor,patch=map(int,version.split('.'))
pack=struct.pack
def align(b): return b + b'\0' * (-len(b)%4)
def w(s): return (s+'\0').encode('utf-16le')
def block(key,value=b'',children=(),kind=0):
    data=align(pack('<HHH',0,len(value)//2 if kind==1 else len(value),kind)+w(key))+value
    for child in children: data=align(data)+child
    return pack('<H',len(data))+data[2:]
strings={'CompanyName':'itzdruckt','FileDescription':'itzStats','FileVersion':version+'.0',
         'InternalName':'itzStats','OriginalFilename':'itzStats.exe','ProductName':'itzStats',
         'ProductVersion':version+'.0','LegalCopyright':'itzdruckt'}
table=block('040904b0',children=[block(k,w(v),kind=1) for k,v in strings.items()],kind=1)
fixed=pack('<13I',0xFEEF04BD,0x10000,(major<<16)|minor,patch<<16,(major<<16)|minor,patch<<16,0x3f,0,0x40004,1,0,0,0)
ver=block('VS_VERSION_INFO',fixed,[block('StringFileInfo',children=[table],kind=1),block('VarFileInfo',children=[block('Translation',pack('<HH',0x409,1200))],kind=1)])
ico=(root/'app.ico').read_bytes()
reserved,kind,count=struct.unpack_from('<HHH',ico)
assert reserved==0 and kind==1
icons={}
group=pack('<HHH',0,1,count)
for i in range(count):
    off=6+16*i
    entry=ico[off:off+16]
    size,pos=struct.unpack_from('<II',entry,8)
    icons[i+1]={0x409:ico[pos:pos+size]}
    group+=entry[:12]+pack('<H',i+1)
resources={3:icons,14:{1:{0x409:group}},16:{1:{0x409:ver}}}
section=bytearray(); leaves=[]
def alloc(n): offset=len(section);section.extend(b'\0'*n);return offset
def directory(items):
    off=alloc(16+8*len(items))
    struct.pack_into('<HH',section,off+12,0,len(items))
    for i,(ident,node) in enumerate(sorted(items.items())):
        if isinstance(node,dict): target=directory(node)|0x80000000
        else: target=alloc(16);leaves.append((target,node))
        struct.pack_into('<II',section,off+16+i*8,ident,target)
    return off
directory(resources)
for offset,data in leaves:
    location=alloc(len(align(data)));section[location:location+len(data)]=data
    struct.pack_into('<IIII',section,offset,location,len(data),0,0)
reloc=b''.join(pack('<IIH',offset,0,3) for offset,_ in leaves)
symbol=b'.rsrc\0\0\0'+pack('<IhHBB',0,1,0,3,0)
header=pack('<HHIIIHH',0x8664,1,0,60+len(section)+len(reloc),1,0,0x104)
sh=b'.rsrc\0\0\0'+pack('<IIIIIIHHI',0,0,len(section),60,60+len(section),0,len(leaves),0,0x40300040)
(root/'icon_windows_amd64.syso').write_bytes(header+sh+section+reloc+symbol+pack('<I',4))
