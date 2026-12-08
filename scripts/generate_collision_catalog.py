import sys, struct, json, math

from audit_collision_binary import inflate
from audit_collision_resources import ROOT
binary=json.load(open("report/binary.json"))
def pool(data):
    pos=4
    def var():
        nonlocal pos
        v=0
        for shift in range(0,35,7):
            b=data[pos]; pos+=1
            v|=(b&127)<<shift
            if b<128:return v
        raise ValueError("bad varint")
    ints=[0]+[var() for i in range(1,var())]
    for i in range(1,var()):var()
    n=var()
    doubles=[0]+list(struct.unpack_from("<"+"d"*max(0,n-1),data,pos))
    import re
    matches=list(re.finditer(rb'\x5e\x0d(?:\xf0\x01)?([\x2d\x2f])([\x01-\x7f])\x61\x0d\x21\x29\x5e\x0f([\x2d\x2f])([\x01-\x7f])\x61\x0f\x21\x29',data))
    if len(matches)!=1: raise ValueError("unexpected constructor signature")
    op1,i1,op2,i2=(x[0] for x in matches[0].groups())
    return [(ints if op==0x2d else doubles)[i] for op,i in ((op1,i1),(op2,i2))]
result={}
for digest,entry in binary.items():
    raw=(ROOT/"frontend/s/res"/digest).read_bytes()
    body=inflate(raw[8:]) if raw[:3]==b"CWS" else raw[8:]
    pos=(5+4*(body[0]>>3)+7)//8+4
    values=[]
    while pos+2<=len(body):
        tag=struct.unpack_from("<H",body,pos)[0];pos+=2
        n=tag&63
        if n==63:n=struct.unpack_from("<I",body,pos)[0];pos+=4
        if pos+n>len(body):raise ValueError("truncated tag")
        if tag>>6 in (72,82):
            data=body[pos:pos+n]
            if tag>>6==82:data=data[data.index(b"\x00",4)+1:]
            values.extend(pool(data))
        pos+=n
        if tag>>6==0:break
    size=next(c["decoded_bytes"] for c in entry["candidates"] if c["character_id"]==9999)
    candidates=[]
    if len(values)==2 and all(math.isfinite(v) and 0<v<100000 for v in values):
        w,h=map(int,values)
        for rows in (h,h+1):
            required=(w*rows+7)//8
            if required<=size and size-required<=1:candidates.append([w,rows])
    result[digest]={"constants":values,"bytes":size,"candidates":candidates,"maps":entry["maps"]}
json.dump(result,open("report/dimensions.json","w"),indent=2)
print("Map1:",result["4081417bc8ccedcb4dadcdacc73615f4"])
print("Size-compatible candidates:",sum(bool(v["candidates"]) for v in result.values()),"/",len(result))
assert len(result)==122
print("Map coverage:",sum(len(v["maps"]) for v in result.values() if v["candidates"]))
for digest,v in result.items():
    if not v["candidates"]:print("Mismatch:",digest,v)
assert all(len(v["candidates"])==1 for v in result.values())
assert result["4081417bc8ccedcb4dadcdacc73615f4"]["candidates"]==[[2031,1531]]
import hashlib
catalog=[]
for digest,v in sorted(result.items()):
    w,h=v["candidates"][0]
    raw=(ROOT/"frontend/s/res"/digest).read_bytes()
    for map_id in v["maps"]:
        catalog.append({"map_id":int(map_id),"width":w,"height":h,"flash_height":int(v["constants"][1]),"resource":digest,"character_id":9999,"sha256":hashlib.sha256(raw).hexdigest(),"decoded_bytes":v["bytes"]})
catalog.sort(key=lambda v:v["map_id"])
assert len(catalog)==len({v["map_id"] for v in catalog})==209
json.dump(catalog,open("report/catalog.json","w"),indent=2)
print("Catalog entries:",len(catalog))
