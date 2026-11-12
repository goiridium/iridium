# usage: note.py <id> <audit row text after "| ID | "> ---- <breaking change> ---- <migration>
import sys,re
ident=sys.argv[1]; row,brk,mig=[x.strip() for x in sys.stdin.read().split('\n----\n')]
p='AUDIT.md'; L=open(p).read().split('\n')
last=max(n for n,l in enumerate(L) if re.match(r'\| T\d+ \|',l) and n<400)
L.insert(last+1,'| %s | %s |'%(ident,row))
if brk:
    j=max(n for n,l in enumerate(L) if l.startswith('| ') and '(FM194)' in l)
    k=j
    while L[k+1].startswith('| '): k+=1
    L.insert(k+1,'| %s | %s |'%(brk,mig))
open(p,'w').write('\n'.join(L))
if brk:
    p='AUDIT_MIGRATION.md'; s=open(p).read()
    m=re.search(r'## Tables, filters and columns \((\d+)\)',s)
    s=s.replace(m.group(0),'## Tables, filters and columns (%d)'%(int(m.group(1))+1))
    a=s.index('## Rules and validation')
    s=s[:a].rstrip('\n')+'\n- [ ] %s **Migration:** %s (Owner request)\n\n'%(brk,mig)+s[a:]
    open(p,'w').write(s)
