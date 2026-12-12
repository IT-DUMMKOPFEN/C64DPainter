import sys,re
def load(p):
    d={}
    for ln in open(p,encoding='utf-8'):
        if ln.startswith('#') or '\t' not in ln: continue
        i,s=ln.rstrip('\n').split('\t',1)
        d[int(i)]=s
    return d
en=load('internal/app/i18n/en.txt')
tr=load(sys.argv[1])
verb=re.compile(r'%(\[\d+\])?[-+# 0]*\d*(\.\d+)?[a-zA-Z%]')
missing=[i for i in en if i not in tr]
extra=[i for i in tr if i not in en]
bad=[]
for i,s in tr.items():
    if i not in en: continue
    a=sorted(m.group(0) for m in verb.finditer(en[i]) if m.group(0)!='%%')
    b=sorted(re.sub(r'\[\d+\]','',m.group(0)) for m in verb.finditer(s) if m.group(0)!='%%')
    if a!=b: bad.append((i,en[i],s))
    if en[i].endswith(' ')!=s.endswith(' ') or en[i].startswith(' ')!=s.startswith(' '):
        bad.append((i,'SPACE '+repr(en[i]),repr(s)))
print('missing',len(missing),missing[:80])
print('extra',extra)
for b in bad: print('BAD',b)
