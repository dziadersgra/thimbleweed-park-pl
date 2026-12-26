"""Rysuje miasteczko (wyglad/miasteczko.png), zmniejsza logo i robi ikonę. Użycie: python3 rysuj_grafiki.py <launcher> [logo.png]"""
import random, sys
from PIL import Image, ImageDraw
D=sys.argv[1]; random.seed(7)
K=(40,8,5,255); L=(255,219,147,255); W,H=215,56
im=Image.new('RGBA',(W,H)); d=ImageDraw.Draw(im); g=H-3
for x,w,h in ((3,17,11),(21,12,17),(34,16,9),(52,14,12),(66,12,20),(80,20,11),(98,13,16),(136,18,13),(155,12,24),(168,22,12),(192,14,17)):
    d.rectangle((x,g-h,x+w-1,H),fill=K)
    for wx in range(x+2,x+w-2,4):
        for wy in range(g-h+3,g-3,5):
            if random.random()<.55: d.rectangle((wx,wy,wx+1,wy+1),fill=L)
# wieża ciśnień
d.rectangle((115,23,129,33),fill=K); d.polygon([(114,22),(122,16),(130,22)],fill=K)
for a,b in (((116,31),(113,H)),((128,31),(131,H)),((122,31),(122,H)),((115,39),(129,48)),((129,39),(115,48))): d.line(a+b,fill=K)
# słupy i druty
P=(1,50,132,207)
for x in P: d.line((x,20,x,H),fill=K); d.line((x-4,24,x+4,24),fill=K)
for a,b in zip(P,P[1:]):
    for x in range(a,b):
        t=(x-a)/(b-a); im.putpixel((x,int(24+20*t*(1-t))),K)
d.rectangle((0,g,W,H),fill=K); im.save(D+'/wyglad/miasteczko.png')
if len(sys.argv)>2:
    l=Image.open(sys.argv[2]).convert('RGBA'); a=l.getchannel('A').point(lambda v:0 if v<24 else v); l.putalpha(a)
    b=a.point(lambda v:255 if v>128 else 0).getbbox(); l=l.crop(b); l.resize((round(l.width*560/l.height),560),Image.LANCZOS).save(D+'/wyglad/logo.png')
# ikona: dymek PL na paskach
I=Image.new('RGBA',(32,32)); q=ImageDraw.Draw(I)
q.rectangle((1,3,30,24),fill=K); q.rectangle((2,2,29,25),fill=K); q.polygon([(6,25),(14,25),(6,31)],fill=K)
for i,c in enumerate(('#8b031a','#b7051a','#ee0c1f','#ff540e','#fe9400')): q.rectangle((3,4+i*4,28,7+i*4),fill=c)
q.polygon([(8,23),(12,23),(8,28)],fill='#fe9400')
for ox,rows in ((7,("11110","11011","11011","11110","11000","11000","11000")),(19,("11000","11000","11000","11000","11000","11000","11111"))):
    for r,row in enumerate(rows):
        for c,v in enumerate(row):
            if v=='1': q.rectangle((ox+c,7+r*2,ox+c,8+r*2),fill='#fff3d6')
I.resize((256,256),0).save(D+'/winres/ikona.png')
