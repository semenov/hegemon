# A copy of a state folder with N times the history, to measure on (docs/storage.md): python3 -I tools/grow-state.py <copy> <new> 10
# The copy has to be without pages: one made by `lunokod chats whole`, with LUNOKOD_STATE set to it.

import json,glob,os,uuid,shutil,sys
src,dst,N=sys.argv[1],sys.argv[2],int(sys.argv[3])
shutil.copytree(src,dst)
def save(p,c): open(p,'w').write(json.dumps(c,ensure_ascii=False,separators=(',',':')))
for f in glob.glob(src+"/chats/*.json"):
    c=json.load(open(f)); its=c["items"]; out=[]
    for k in range(N-1):
        for it in its:
            j=dict(it); j["id"]=f"g{k}-"+it["id"]
            for a in("tool_id","parent"):
                if a in j: j[a]=f"g{k}-"+j[a]
            out.append(j)
    c["items"]=out+its; save(dst+"/chats/"+os.path.basename(f),c)
for f in glob.glob(src+"/rooms/*.json"):
    c=json.load(open(f))
    for k in range(N-1):
        c["meta"]["id"]=str(uuid.uuid4()); save(dst+"/rooms/"+c["meta"]["id"]+".json",c)
al="23456789abcdefghjkmnpqrstuvwxyz"; n=0
for f in glob.glob(src+"/tasks/hgm-*.json")+glob.glob(src+"/tasks/t-*.json"):
    c=json.load(open(f))
    if c.get("status")!="done": continue
    for k in range(N-1):
        n+=1; x=n; s=""
        for _ in range(5): s+=al[x%31]; x//=31
        c["key"]="hgm-z"+s; c["id"]=str(uuid.uuid4()); save(dst+"/tasks/"+c["key"]+".json",c)
