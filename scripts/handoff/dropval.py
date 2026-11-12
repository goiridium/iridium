import re,sys,subprocess,os
names='Input|Select|Radio|TextArea|Switch|Color|Time|Range|FileUpload'
pat=re.compile(r'(?<![A-Za-z])((?:New|clone)?(?:%s)Resolvable)\['%names)
def split_top(s):
    out=[];depth=0;cur=''
    for ch in s:
        if ch in '[({': depth+=1
        if ch in '])}': depth-=1
        if ch==',' and depth==0: out.append(cur);cur=''
        else: cur+=ch
    out.append(cur); return out
def rewrite(text):
    res=[];i=0;n=0
    while True:
        m=pat.search(text,i)
        if not m: res.append(text[i:]);break
        res.append(text[i:m.end()])
        j=m.end();depth=1
        while j<len(text) and depth>0:
            if text[j]=='[': depth+=1
            elif text[j]==']': depth-=1
            j+=1
        inner=text[m.end():j-1]
        args=split_top(inner)
        if len(args)>=2 and '\n' not in inner:
            res.append(args[0].strip()+']'); n+=1
        else:
            res.append(inner+']')
        i=j
    return ''.join(res),n
files=subprocess.check_output(['git','ls-files','*.go','AGENTS.md','README.md','docs/*.md']).decode().split()
tot=0
for f in files:
    s=open(f).read(); t,n=rewrite(s)
    if f.startswith('core/field/components/') or f.startswith('tools/generate_builders/'):
        t2=re.sub(r', ?[Vv]al types\.Value\]',']',t)
        t2=re.sub(r'\[T, ?[Vv]al\]','[T]',t2)
        t2=re.sub(r'\[T core\.Model, From types\.Value, To types\.Value\]','[T core.Model]',t2)
        t2=re.sub(r'\[T core\.Model, From, To types\.Value\]','[T core.Model]',t2)
        t2=re.sub(r'\[T, Val, (Val|string|float64)\]','[T]',t2)
        if t2!=t: n+=1; t=t2
    if t!=s: open(f,'w').write(t); tot+=n
print('rewrites',tot)
