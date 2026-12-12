import re,sys
src=open('third_party/mufflon/original/mufflon3.h',encoding='latin1').read()
src=re.sub(r'//[^\n]*','',src)
src=re.sub(r'/\*.*?\*/','',src,flags=re.S)
out=['// Code generated from mufflon3.h (Mufflon 3.0) by tools/mufgen.py. DO NOT EDIT.','','package muf','']
def arr(name):
    m=re.search(r'\b'+name+r'\s*(\[[^\]]*\])+\s*=\s*\{',src)
    i=m.end(); d=1; j=i
    while d:
        if src[j]=='{': d+=1
        elif src[j]=='}': d-=1
        j+=1
    body=src[i:j-1]
    nums=[int(x,0) for x in re.findall(r'-?(?:0x[0-9a-fA-F]+|\d+)',body)]
    return nums
def ints(goname,name,typ='int'):
    n=arr(name)
    lines=[]
    for k in range(0,len(n),16):
        lines.append('\t'+', '.join(('0x%02x'%v if typ=='byte' else str(v)) for v in n[k:k+16])+',')
    out.append(f'var {goname} = []{typ}{{\n'+'\n'.join(lines)+'\n}\n')
for g,n,t in [('flibugHiresSpram','flibug_hires_spram','int'),('flibugMultiSpram','flibug_multi_spram','int'),
  ('nufliSpram','nuifli_spram','int'),('nufliScram','nuifli_scram','int'),('muifliSpram','muifli_spram','int'),('muifliScram','muifli_scram','int'),
  ('nufliSpritePointers','nuifli_sprite_pointers','byte'),('muifliSpritePointers','muifli_sprite_pointers','byte'),
  ('nufliDisplayer1','nuifli_displayer_code1','byte'),('nufliDisplayer2','nuifli_displayer_code2','byte'),('nufliDisplayer3','nuifli_displayer_code3','byte'),
  ('nufliDisplayer4','nuifli_displayer_code4','byte'),('nufliDisplayer5','nuifli_displayer_code5','byte'),('nufliDisplayer6','nuifli_displayer_code6','byte'),
  ('nufliDisplayer7','nuifli_displayer_code7','byte'),('muifliDisplayer1','muifli_displayer_code1','byte'),('muifliDisplayer2','muifli_displayer_code2','byte'),
  ('colorMixesFlat','color_mixes','int'),('paletteDeekay','palette_deekay','int'),('palettePepto','palette_pepto','int'),('palettePALette','palette_palette','int'),
  ('paletteColodore','palette_colodore','int'),('paletteCustom','palette_custom','int'),('headerFunpaint','header_funpaint','byte'),('headerGunpaint','header_gunpaint','byte'),
  ('spriteConf','sprite_conf','byte')]:
    ints(g,n,t)
# color lines
def clines(name,goname):
    m=re.search(r'colorline\s+'+name+r'\[\]\s*=\s*\{',src)
    i=m.end(); d=1; j=i
    while d:
        if src[j]=='{': d+=1
        elif src[j]=='}': d-=1
        j+=1
    body=src[i:j-1]
    ents=re.findall(r'\.solid\s*=\s*(\d+)\s*,\s*\.pal_size\s*=\s*(\d+)\s*,\s*\.colors\s*=\s*\{([^}]*)\}',body)
    s=f'var {goname} = []colorLine{{\n'
    for so,ps,cols in ents:
        c=[int(x,0) for x in re.findall(r'0x[0-9a-fA-F]+|\d+',cols)]
        s+=f'\t{{{so}, {ps}, []int{{{", ".join(map(str,c))}}}}},\n'
    out.append(s+'}\n')
clines('clines_s','clinesSolid'); clines('clines','clinesMixed')
open('internal/muf/tables.go','w').write('\n'.join(out))
