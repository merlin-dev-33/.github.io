"""Generate the Pearl Crimson label-printer app icon (Pillow required)."""
from PIL import Image, ImageDraw, ImageFilter
import math
from struct import pack
from io import BytesIO
from pathlib import Path
OUT=Path(__file__).resolve().parent
N=512; S=2; Z=N*S
im=Image.new('RGBA',(Z,Z))
def box(b):return tuple(round(x*S) for x in b)
def mask_round(b,r):
    m=Image.new('L',(Z,Z));ImageDraw.Draw(m).rounded_rectangle(box(b),radius=r*S,fill=255);return m
def grad(b,r,top,bottom,radial=0):
    a=Image.new('RGBA',(Z,Z));p=a.load()
    for y in range(max(0,int(b[1]*S)),min(Z,int(b[3]*S+1))):
        t=max(0,min(1,(y/S-b[1])/(b[3]-b[1])))
        for x in range(max(0,int(b[0]*S)),min(Z,int(b[2]*S+1))):
            light=radial*max(0,1-math.hypot((x/S-125)/400,(y/S-30)/300))
            p[x,y]=tuple(round(max(0,min(255,top[k]*(1-t)+bottom[k]*t+light))) for k in range(3))+(255,)
    im.alpha_composite(Image.composite(a,Image.new('RGBA',(Z,Z)),mask_round(b,r)))
def rr(b,r,fill=None,outline=None,w=1):
    ImageDraw.Draw(im).rounded_rectangle(box(b),radius=r*S,fill=fill,outline=outline,width=w*S)
def shadow(b,r,offset=(0,8),blur=9,alpha=160):
    bb=(b[0]+offset[0],b[1]+offset[1],b[2]+offset[0],b[3]+offset[1]);m=mask_round(bb,r).filter(ImageFilter.GaussianBlur(blur*S)).point(lambda x:x*alpha//255)
    layer=Image.new('RGBA',(Z,Z),(35,0,5,0));layer.putalpha(m);im.alpha_composite(layer)
def line(coords,fill,w=1):
    ImageDraw.Draw(im).line([(round(x*S),round(y*S)) for x,y in coords],fill=fill,width=w*S,joint='curve')
# lacquer tile with transparent corners and restrained dimensional edging
shadow((9,8,503,502),112,(0,3),4,110)
grad((7,5,505,503),111,(225,8,28),(109,0,10),radial=15)
rr((8,6,504,502),110,outline=(92,0,9,255),w=3)
rr((12,10,500,498),105,outline=(244,48,61,255),w=2)
line([(104,20),(153,12),(363,12),(409,20)],(255,116,124,220),2)
# Compact printer body, bevel and white output label
shadow((86,111,426,340),38,(2,12),13,180)
grad((82,101,430,341),37,(255,255,253),(163,169,172))
rr((83,102,429,340),37,outline=(111,118,120,255),w=2)
grad((96,112,416,313),28,(247,249,248),(201,207,211))
rr((96,112,416,313),28,outline=(255,255,255,255),w=2)
# top lid seam, power button and recessed output slot
line([(105,206),(405,206)],(140,145,149,255),3)
line([(105,210),(405,210)],(255,255,255,255),2)
grad((120,134,391,187),16,(219,225,228),(242,243,243))
rr((120,134,391,187),16,outline=(172,178,181,255),w=2)
rr((139,150,223,166),7,(152,158,161,255))
rr((351,145,374,168),10,(175,13,33,255),outline=(115,8,20,255),w=2)
rr((354,147,371,154),4,(245,84,96,255))
shadow((106,248,406,299),15,(0,3),3,100)
grad((105,242,407,303),15,(98,104,109),(208,214,218))
rr((112,251,400,293),10,(34,38,42,255),outline=(82,88,90,255),w=2)
# tag emerging from the slot with a soft contact shadow
shadow((138,274,374,422),11,(3,8),6,145)
grad((137,268,375,424),10,(247,248,246),(255,255,253))
rr((137,268,375,424),10,outline=(183,189,191,255),w=2)
line([(144,275),(368,275)],(255,255,255,255),3)
# legible miniature price and barcode, simplified for 16px scales
rr((155,288,227,300),4,(118,123,126,255))
rr((284,282,355,311),5,(149,18,34,255))
widths=[4,3,9,3,4,8,3,6,4,3,8,5,4,7,3,4,9,3,5,5,3]
x=157
for k,w in enumerate(widths):
    if k%2==0: ImageDraw.Draw(im).rectangle(box((x,323,x+w,389)),fill=(35,37,38,255))
    x+=w+3
rr((174,398,339,406),3,(125,131,134,255))
# crisp independent 512 PNG and standard Windows ICO sizes
im=im.resize((512,512),Image.Resampling.LANCZOS)
im.save(OUT/'bin-tag-icon.png',optimize=True)
# Explorer and older icon extraction paths expect standard 32-bit DIB
# frames at small sizes, with a 1-bit AND mask and correct planes metadata.
# The 256 px frame uses PNG, as supported by Windows Vista and later.
sizes=[16,24,32,48,64,128,256]
frames=[]
for n in sizes:
    pic=im.resize((n,n),Image.Resampling.LANCZOS).convert('RGBA')
    if n==256:
        buf=BytesIO();pic.save(buf,format='PNG',optimize=True);payload=buf.getvalue()
    else:
        # ICO DIB height is doubled for the XOR bitmap + AND mask.
        # Rows are bottom-up; XOR is BGRA with straight alpha.
        xor=bytearray();andmask=bytearray();stride=((n+31)//32)*4
        for y in range(n-1,-1,-1):
            mask=bytearray(stride)
            for x in range(n):
                r,g,b,a=pic.getpixel((x,y))
                xor.extend((b,g,r,a))
                if a==0:mask[x//8]|=0x80>>(x%8)
            andmask.extend(mask)
        header=pack('<IiiHHIIiiII',40,n,n*2,1,32,0,len(xor)+len(andmask),0,0,0,0)
        payload=header+xor+andmask
    frames.append(payload)
directory=bytearray(pack('<HHH',0,1,len(sizes)))
offset=6+16*len(sizes)
for n,frame in zip(sizes,frames):
    directory.extend(pack('<BBBBHHII',n%256,n%256,0,0,1,32,len(frame),offset));offset+=len(frame)
(OUT/'bin-tag.ico').write_bytes(directory+b''.join(frames))
