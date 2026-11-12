import re,sys
names=['DefaultValueFn','DefaultValue','FormatStateUsing','MutateStateBeforeFill','MutateStateBeforeValidate','AfterStateUpdated']
fixed=0; seen=set()
for l in open(sys.argv[1]):
    m=re.match(r'(?:vet: )?([^\s:]+\.go):(\d+):(\d+): cannot use ',l)
    if not m: continue
    f,line,col=m.group(1),int(m.group(2)),int(m.group(3))
    if (f,line,col) in seen: continue
    seen.add((f,line,col))
    src=open(f).read().split('\n')
    # walk back from the argument to the call that takes it
    i=line-1; text=src[i][:col-1]
    while True:
        mm=None
        for n in names:
            if re.search(r'\b%s\(\s*$'%n, text): mm=n; break
        if mm or i==0 or text.strip(): break
        i-=1; text=src[i]
    if not mm: continue
    k=text.rstrip(); cut=len(k)-1
    src[i]=src[i][:cut-len(mm)]+mm+'As'+src[i][cut:] if i!=line-1 else src[i][:cut-len(mm)]+mm+'As'+src[i][cut:]
    open(f,'w').write('\n'.join(src)); fixed+=1
print('renamed',fixed)
