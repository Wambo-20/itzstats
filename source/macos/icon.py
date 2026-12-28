import struct, pathlib, sys, zlib, binascii
p=pathlib.Path(sys.argv[1]).read_bytes()
count=struct.unpack_from('<H',p,4)[0]
entries=[]
for i in range(count):
    w,h,_,_,planes,bits,size,off=struct.unpack_from('<BBBBHHII',p,6+i*16)
    data=p[off:off+size]
    entries.append(((w or 256)*(h or 256),data))
d=max(entries,key=lambda t:t[0])[1]
if d.startswith(b'\x89PNG\r\n\x1a\n'):
    out=d
else:
    header,w,h,planes,bits,compression=struct.unpack_from('<IiiHHI',d)
    if bits!=32 or compression!=0 or w<=0 or h==0: raise SystemExit('Unsupported icon')
    height=abs(h)//2
    pixels=d[header:header+w*height*4]
    if len(pixels)!=w*height*4: raise SystemExit('Truncated icon')
    rows=[]
    for y in range(height):
        i=(height-1-y if h>0 else y)*w*4
        src=pixels[i:i+w*4]
        row=bytearray()
        for x in range(0,len(src),4):
            b,g,r,a=src[x:x+4];row.extend((r,g,b,a))
        rows.append(b'\0'+row)
    def chunk(t,v):return struct.pack('>I',len(v))+t+v+struct.pack('>I',binascii.crc32(t+v)&0xffffffff)
    out=b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',w,height,8,6,0,0,0))+chunk(b'IDAT',zlib.compress(b''.join(rows)))+chunk(b'IEND',b'')
pathlib.Path(sys.argv[2]).write_bytes(out)
