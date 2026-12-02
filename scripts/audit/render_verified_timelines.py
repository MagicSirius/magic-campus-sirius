import csv, re, struct, zlib
from pathlib import Path
from PIL import Image
def timeline(path):
    raw=path.read_bytes()
    if raw[:3]==b'CWS': data=zlib.decompress(raw[8:])
    elif raw[:3]==b'FWS': data=raw[8:]
    else: raise ValueError(f"Unsupported SWF signature: {path}")
    p=(5+4*(data[0]>>3)+7)//8
    rate,total=struct.unpack_from('<HH',data,p); p+=4
    frame=1; labels=[]; aliases={}
    while p<len(data):
        h=struct.unpack_from('<H',data,p)[0]; p+=2
        code,n=h>>6,h&63
        if n==63: n=struct.unpack_from('<I',data,p)[0]; p+=4
        payload=data[p:p+n]; p+=n
        if code==43:
            name=payload.split(b'\0',1)[0].decode('utf-8')
            if re.fullmatch(r'\d+-\d+',name): labels.append((frame,name))
            else: aliases.setdefault(frame,[]).append(name)
        elif code==1: frame+=1
        elif code==0: break
    assert frame-1==total and rate>0 and labels
    return rate/256,total,sorted(labels),aliases
out=Path('audit-report'); rows=[]
for line in Path('work/models-for-parser.tsv').read_text().splitlines():
    cls,variant,h=line.split()
    fps,total,labels,aliases=timeline(Path('frontend/s/res')/h)
    frames=sorted((Path('work/models')/cls/variant/'frames').glob('*.png'),key=lambda p:int(p.stem))
    assert len(frames)==total,(cls,variant,len(frames),total)
    assert [int(p.stem) for p in frames] in [list(range(1,total+1)),list(range(total))]
    assert len({n for _,n in labels})==len(labels)
    for i,(start,name) in enumerate(labels):
        end=labels[i+1][0]-1 if i+1<len(labels) else total
        assert end>=start
        target=out/'gifs'/cls/variant/(name+'.gif'); target.parent.mkdir(parents=True,exist_ok=True)
        images=[]
        for p in frames[start-1:end]:
            with Image.open(p) as im: images.append(im.convert('RGBA'))
        durations=[round((j+1)*100/fps)*10-round(j*100/fps)*10 for j in range(len(images))]
        images[0].save(target,save_all=True,append_images=images[1:],duration=durations,loop=0,disposal=2)
        rows.append([cls,variant,name,start,end,fps,';'.join(aliases.get(start,[])),str(target.relative_to(out))])
assert len(rows)==1824,len(rows)
with (out/'verified-index.csv').open('w',encoding='utf-8-sig',newline='') as f:
    w=csv.writer(f); w.writerow(['class','variant','label','start','end','fps','alias','gif']); w.writerows(rows)
print(f'Exported {len(rows)} root timeline previews; runtime semantics not verified.')
