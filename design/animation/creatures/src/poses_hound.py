def legs(fu,fl,hu,hl, fo=None, ho=None):
    d={}
    for side,sg in (('r',1),('l',-1)):
        d['fore_upper_'+side]={'Pitch':fu, **({'Tilt':fo*sg} if fo else {})}
        d['fore_lower_'+side]={'Pitch':fl}
        d['hind_upper_'+side]={'Pitch':hu, **({'Tilt':ho*sg} if ho else {})}
        d['hind_lower_'+side]={'Pitch':hl}
    return d
def P(name, bones, lift=None, **kw):
    f={'Name':name,'Bones':bones}
    if lift is not None: f['Lift']=lift
    f.update(kw); return f

def crouch(depth):
    # depth 0..1
    bp=22*depth
    b={'body':{'Pitch':bp},'head':{'Pitch':-bp+8*depth - 6*depth},'jaw':{'Pitch':-18*depth},'tail':{'Pitch':10*depth}, 'tail_tip':{'Pitch':5*depth}}
    b.update(legs(22*depth,-75*depth,-45*depth,80*depth))
    return b

stand={'body':{},}
