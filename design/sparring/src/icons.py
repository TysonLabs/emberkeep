from PIL import Image, ImageDraw
OUT='#14110F'; RIM_D='#8E949C'; RIM='#C9CDD3'; RIM_L='#EEF1F4'
BLUE_D='#2E4A70'; BLUE='#3E5F8A'; BLUE_L='#5C82B0'
GOLD_D='#A8782A'; GOLD='#D9A441'; GOLD_L='#F6D98A'
EM_D='#D9661A'; EM='#FF8A24'; EM_L='#FFD27A'; WHITE='#FFF4DC'

def shield_slam():
    im=Image.new('RGBA',(48,48),(0,0,0,0)); d=ImageDraw.Draw(im)
    def poly(pts,c): d.polygon(pts,fill=c)
    # motion streaks behind the shield (thrust to the right)
    for (x0,x1,y,c) in [(1,8,16,RIM_D),(0,10,23,RIM),(1,8,30,RIM_D)]:
        d.rectangle([x0,y,x1,y+1],fill=c)
    # heater shield outline: flat top, straight sides, point at bottom
    def shield(inset,c):
        i=inset
        pts=[(10+i,6+i),(34-i,6+i),(34-i,24),(33-i,29),(30-i,33),(26-i,37),(22,41-i),(18+i,37),(14+i,33),(11+i,29),(10+i,24)]
        poly(pts,c)
    shield(0,OUT)
    shield(2,RIM)
    shield(4,BLUE)
    # rim highlight on top and left edges
    d.rectangle([13,8,31,8],fill=RIM_L); d.rectangle([12,9,12,23],fill=RIM_L)
    d.rectangle([31,9,31,23],fill=RIM_D)
    # face shading: darker lower half
    poly([(14,25),(30,25),(29,29),(26,33),(22,37),(18,33),(15,29)],BLUE_D)
    # gold cross
    d.rectangle([20,10,24,33],fill=GOLD_D); d.rectangle([20,10,23,32],fill=GOLD)
    d.rectangle([14,17,30,21],fill=GOLD_D); d.rectangle([14,17,30,20],fill=GOLD)
    d.rectangle([20,17,23,20],fill=GOLD_L)
    # impact burst in front (right): an 8-point star with outline
    import math
    def star(cx,cy,R,r,n=8,rot=-math.pi/2):
        pts=[]
        for i in range(n*2):
            a=rot+i*math.pi/n
            rr=R if i%2==0 else r
            pts.append((cx+rr*math.cos(a),cy+rr*math.sin(a)))
        return pts
    poly(star(40.5,25,8.6,3.6),OUT)
    poly(star(40.5,25,7.0,2.6),EM)
    poly(star(40.5,25,3.6,1.6),EM_L)
    d.rectangle([40,24,41,25],fill=WHITE)
    # sparks flying off
    for (x,y) in [(45,14),(46,15),(46,35),(45,36)]:
        d.rectangle([x-1,y-1,x+1,y+1],fill=OUT)
        d.rectangle([x,y,x,y],fill=EM_L)
    return im

if __name__=='__main__':
    im=shield_slam(); im.save('t.png'); im.resize((384,384),Image.NEAREST).save('t8.png')
    bg=Image.new('RGBA',(48,48),(42,36,30,255)); bg.alpha_composite(im); bg.resize((192,192),Image.NEAREST).save('t4.png')
