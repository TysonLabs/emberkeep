from PIL import Image, ImageDraw
import math
OUT=(20,17,15,255)
def swing(col=(236,228,214,255), guard=(217,164,65,255)):
    im=Image.new('RGBA',(48,48),(0,0,0,0)); d=ImageDraw.Draw(im)
    # slash trail crescent, upper left
    d.arc([1,3,33,35],150,265,fill=OUT,width=8)
    d.arc([2,4,32,34],152,263,fill=(255,244,220,255),width=4)
    # sword: grip lower left, tip upper right
    d.line([(12,38),(36,12)],fill=OUT,width=8)
    d.line([(13,37),(35,13)],fill=col,width=4)
    d.polygon([(34,14),(39,9),(37,16)],fill=col)
    # crossguard perpendicular
    d.line([(9,30),(19,40)],fill=OUT,width=6); d.line([(10,31),(18,39)],fill=guard,width=3)
    d.line([(12,38),(8,43)],fill=OUT,width=5); d.line([(12,38),(8,43)],fill=guard,width=2)
    return im

def roll(col=(217,164,65,255)):
    im=Image.new('RGBA',(48,48),(0,0,0,0)); d=ImageDraw.Draw(im)
    cx,cy,r=24,24,12
    d.arc([cx-r-2,cy-r-2,cx+r+2,cy+r+2],200,480,fill=OUT,width=8)
    d.arc([cx-r,cy-r,cx+r,cy+r],200,480,fill=col,width=4)
    end=math.radians(120)
    tx,ty=cx+math.cos(end)*r,cy+math.sin(end)*r
    d.polygon([(tx+7,ty+3),(tx-5,ty+6),(tx-1,ty-7)],fill=OUT)
    d.polygon([(tx+5,ty+3),(tx-3,ty+5),(tx-0.5,ty-4)],fill=col)
    return im
def heart(col=(235,115,101,255)):
    im=Image.new('RGBA',(24,24),(0,0,0,0)); d=ImageDraw.Draw(im)
    d.polygon([(12,22),(1,11),(1,6),(5,2),(9,2),(12,6),(15,2),(19,2),(23,6),(23,11)],fill=OUT)
    d.polygon([(12,19),(3,10),(3,7),(6,4),(9,4),(12,8),(15,4),(18,4),(21,7),(21,10)],fill=col)
    return im
def lock():
    im=Image.new('RGBA',(24,24),(0,0,0,0)); d=ImageDraw.Draw(im)
    d.rounded_rectangle([7,2,17,14],radius=5,outline=(166,158,147,255),width=3)
    d.rounded_rectangle([4,10,20,22],radius=3,fill=(166,158,147,255))
    d.rectangle([11,14,13,18],fill=(20,17,15,255))
    return im
