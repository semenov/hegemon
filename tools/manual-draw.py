#!/usr/bin/env python3
"""Draws the schemes of the docs for people, manual/en/img/*.svg (docs/manual.md). Run from the project: tools/manual-draw.py"""
import os
O='manual/en/img/'
M,V,P,B,T,U,R,L='#5CF2CF','#9D8CFF','#FF6BA8','#79B8FF','#ECECEE','#A3A3AC','#2C2C31','#4A4A52'
def tx(x,y,s,c=T,z=16,w=400,a='middle'):
    z=max(z,15.5) # on a phone it's drawn at 0.7 of this
    return f'<text x="{x}" y="{y}" fill="{c}" font-size="{z}" font-weight="{w}" text-anchor="{a}">{s}</text>'
def bx(x,y,w,h,c=None,f=R,r=14,d=''): return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{r}" fill="{f}"'+(f' stroke="{c}" stroke-width="1.5"' if c else '')+(f' stroke-dasharray="{d}"' if d else '')+'/>'
def ln(d,c=L,m=True,dash=''): return f'<path d="{d}" fill="none" stroke="{c}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"'+(f' stroke-dasharray="{dash}"' if dash else '')+'/>'
def hd(x,y,dr,c=L): # arrow head
    p={'r':f'M{x-7} {y-6}L{x} {y}L{x-7} {y+6}','l':f'M{x+7} {y-6}L{x} {y}L{x+7} {y+6}','d':f'M{x-6} {y-7}L{x} {y}L{x+6} {y-7}','u':f'M{x-6} {y+7}L{x} {y}L{x+6} {y+7}'}[dr]
    return ln(p,c)
def pill(x,y,s,c,w,h=34): return f'<rect x="{x-w/2}" y="{y-h/2}" width="{w}" height="{h}" rx="{h/2}" fill="{c}" fill-opacity=".18"/>'+tx(x,y+5.5,s,c,16,600)
def save(n,w,h,*b): open(O+n+'.svg','w').write(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" width="{w*7//8}" height="{h*7//8}" font-family="Exo 2, system-ui, sans-serif">\n'+'\n'.join(b)+'\n</svg>\n')
# parts
save('parts',480,330,
 bx(10,20,130,180,M), bx(24,40,102,34,f='#212125',r=9), tx(75,62,'Fix the form',T,13), bx(24,84,102,34,f='#212125',r=9), tx(75,106,'On it',M,13), bx(24,128,102,34,f='#212125',r=9), tx(75,150,'Done',M,13), tx(75,188,'Your phone',U,14),
 bx(300,20,170,180,V), tx(385,52,'Your computer',T,16,600), bx(316,68,138,34,f='#212125',r=9), tx(385,90,'Agents',V,14), bx(316,108,138,34,f='#212125',r=9), tx(385,130,'Projects',V,14), bx(316,148,138,34,f='#212125',r=9), tx(385,170,'Chats and tasks',V,14),
 ln('M150 90H290',M), hd(290,90,'r',M), hd(150,90,'l',M), tx(220,76,'at home',U,14), tx(220,114,'directly',U,14),
 ln('M75 200V262H165',V,dash='2 7'), ln('M315 262H385V200',V,dash='2 7'), hd(385,206,'u',V), hd(75,206,'u',V),
 bx(165,232,150,60,L), tx(240,258,'Our relay',T,16,600), tx(240,279,'can’t read it',U,13), tx(240,318,'away from home, encrypted from end to end',U,14))
# task path (vertical)
def st(y,n,c,a,b): return f'<circle cx="34" cy="{y}" r="17" fill="{c}" fill-opacity=".18"/>'+tx(34,y+6,str(n),c,17,700)+tx(68,y-3,a,T,17,600,'start')+tx(68,y+18,b,U,14,400,'start')
rows=[(B,'You say what you want','“Let customers pick a time”'),(B,'It gets a place in the queue','several requests, several tasks'),(M,'An agent works on it','you can close the app'),(M,'It checks itself and reports','what’s done, what changed')]
b=[]
for i,(c,a,d) in enumerate(rows):
    y=34+i*78; b.append(st(y,i+1,c,a,d))
    if i<3: b+= [ln(f'M34 {y+23}V{y+53}'),hd(34,y+54,'d')]
y=34+2*78
b+=[bx(330,y-38,140,76,P,f='#2C2C31'),tx(400,y-8,'Has a question?',P,15,600),tx(400,y+15,'It asks and waits',U,13),ln(f'M272 {y-4}H322',P,dash='2 7'),hd(323,y-4,'r',P)]
save('task-path',480,306,*b)
# states
save('states',480,330,
 pill(240,30,'Not started',B,130), ln('M240 50V96'),hd(240,97,'d'),tx(252,78,'its turn comes',U,14,400,'start'),
 pill(240,120,'In progress',M,130),
 ln('M172 112H96V166'),hd(96,167,'d'), ln('M126 190H190V142'),hd(190,141,'u'),
 pill(72,190,'Needs you',P,116), tx(72,228,'a question,',U,14),tx(72,246,'a permission',U,14), tx(158,212,'you answer',U,14,400,'start') if 0 else '',
 ln('M308 112H384V166'),hd(384,167,'d'), ln('M354 190H290V142'),hd(290,141,'u'),
 pill(408,190,'Waiting',V,106), tx(408,228,'a long build,',U,14),tx(408,246,'other work',U,14),
 ln('M240 140V270'),hd(240,271,'d'), tx(240,0,'') ,
 pill(240,296,'Done',M,90))
# copies
b=[bx(10,10,460,44,L),tx(26,38,'Your project, main branch',T,16,600,'start')]
for i,(n,c,s,w) in enumerate([('Pick-up time',M,'In progress',112),('Holiday hours',M,'In progress',112),('Prices',V,'Waits to merge',134)]):
    x=10+i*157; b+=[ln(f'M{x+73} 54V92'),hd(x+73,93,'d'),bx(x,98,146,98,c),tx(x+73,124,n,T,16,600),tx(x+73,145,f'copy {i+1}',U,13),pill(x+73,172,s,c,w,28).replace('font-size="16"','font-size="15.5"')]
    b+=[ln(f'M{x+73} 196V222H240V250' if i!=1 else f'M{x+73} 196V250',V)]
b+=[hd(240,251,'d',V),bx(90,258,300,44,V),tx(240,286,'Merged one at a time',V,16,600)]
save('copies',480,312,*b)
# limit
save('limit',480,214,
 tx(10,24,'The five-hour limit',T,16,600,'start'),
 '<rect x="10" y="42" width="460" height="26" rx="13" fill="#2C2C31"/>',
 '<path d="M23 42H437V68H23A13 13 0 0 1 23 42Z" fill="#5CF2CF" fill-opacity=".75"/>','<path d="M441 42H457A13 13 0 0 1 457 68H441Z" fill="#9D8CFF"/>',
 tx(210,60,'chats and tasks','#161618',14,600), ln('M439 34V76',P), tx(470,24,'95%',P,16,600,'end'),
 ln('M439 84V104',L), tx(470,122,'tasks pause here, the rest is for chats',U,14,400,'end'),
 bx(10,146,140,52,L),tx(80,177,'Tasks paused',V,15,600), ln('M156 172H176'),hd(177,172,'r'),
 bx(184,146,112,52,L),tx(240,177,'Reset',T,15,600), ln('M302 172H322'),hd(323,172,'r'),
 bx(330,146,140,52,L),tx(400,177,'Tasks go on',M,15,600))
