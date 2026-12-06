export interface FlashCollisionMask {
  width: number;
  height: number;
  /** Decompressed Flash HitTestContainer ByteArray; row-major, 1 bit per pixel, LSB first. */
  bytes: Uint8Array;
}
export interface WorldPoint { x: number; y: number; }
export interface FlashPathOptions {
  stepLength?: number;
  maxVisited?: number;
  /** Mirrors SingleAstarRoute target acceptance (< STEP_LENGTH on each axis). */
  targetTolerance?: number;
}
export function isFlashWalkable(mask: FlashCollisionMask, x: number, y: number): boolean {
  if (!Number.isSafeInteger(mask.width) || !Number.isSafeInteger(mask.height) ||
      mask.width <= 0 || mask.height <= 0 || !Number.isFinite(x) || !Number.isFinite(y)) return false;
  const px = Math.trunc(x), py = Math.trunc(y);
  if (px < 0 || px > mask.width || py < 0 || py > mask.height) return false;
  const index = py * mask.width + px;
  const byteIndex = Math.floor(index / 8);
  if (byteIndex < 0 || byteIndex >= mask.bytes.length) return false;
  return (mask.bytes[byteIndex] & (1 << (index % 8))) !== 0;
}
interface Node { x:number; y:number; g:number; f:number; parent?:Node; }
const key=(x:number,y:number)=>x+","+y;

/** Flash-compatible point-grid A*: 20px steps, 10/14 costs, eight neighbors,
 * diagonal moves only when both adjacent orthogonal samples are walkable,
 * 8,000-node default limit and 20px per-axis destination tolerance.
 */
export function findFlashCompatiblePath(mask: FlashCollisionMask, start: WorldPoint,
  goal: WorldPoint, options: FlashPathOptions = {}): WorldPoint[] | undefined {
  const step=options.stepLength ?? 20, max=options.maxVisited ?? 8000, tolerance=options.targetTolerance ?? step;
  if (![start.x,start.y,goal.x,goal.y,step,max,tolerance].every(Number.isFinite) ||
      step<=0 || max<=0 || tolerance<=0) throw new Error("Invalid Flash pathfinding arguments");
  if (!isFlashWalkable(mask,start.x,start.y) || !isFlashWalkable(mask,goal.x,goal.y)) return undefined;
  const dirs=[ [step,0,10],[0,step,10],[-step,0,10],[0,-step,10],
    [step,step,14],[-step,step,14],[-step,-step,14],[step,-step,14] ] as const;
  const h=(x:number,y:number)=>Math.abs(goal.x-x)+Math.abs(goal.y-y);
  const open:Node[]=[{x:start.x,y:start.y,g:0,f:h(start.x,start.y)}];
  const best=new Map<string,number>([[key(start.x,start.y),0]]), closed=new Set<string>();
  let visited=0;
  while(open.length && visited<max){
    open.sort((a,b)=>a.f-b.f||a.g-b.g||a.y-b.y||a.x-b.x);
    const current=open.shift()!, k=key(current.x,current.y);
    if(closed.has(k)) continue;
    closed.add(k); visited++;
    if(Math.abs(current.x-goal.x)<tolerance && Math.abs(current.y-goal.y)<tolerance){
      const path:WorldPoint[]=[];let n:Node|undefined=current;
      while(n){path.push({x:n.x,y:n.y});n=n.parent;}
      return path.reverse();
    }
    for(const [dx,dy,cost] of dirs){
      const x=current.x+dx,y=current.y+dy,nk=key(x,y);
      if(closed.has(nk)||!isFlashWalkable(mask,x,y)) continue;
      if(dx!==0&&dy!==0&&(!isFlashWalkable(mask,current.x+dx,current.y)||!isFlashWalkable(mask,current.x,current.y+dy))) continue;
      const g=current.g+cost;
      if(g>=(best.get(nk)??Infinity)) continue;
      best.set(nk,g);open.push({x,y,g,f:g+h(x,y),parent:current});
    }
  }
  return undefined;
}
