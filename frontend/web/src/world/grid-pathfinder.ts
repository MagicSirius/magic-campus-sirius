export interface CollisionGrid {
  columns: number;
  rows: number;
  cellWidth: number;
  cellHeight: number;
  /** true means the cell is walkable; data must come from the authoritative map collision export. */
  isWalkable(column: number, row: number): boolean;
}
export interface GridPoint { x: number; y: number; }
interface Node { x:number; y:number; g:number; f:number; parent?:Node; }

/** Deterministic A* on an injected collision grid. Never assumes a map is walkable. */
export function findGridPath(grid: CollisionGrid, start: GridPoint, goal: GridPoint): GridPoint[] | undefined {
  if (![grid.columns,grid.rows,grid.cellWidth,grid.cellHeight].every(Number.isFinite) ||
      grid.columns<=0 || grid.rows<=0 || grid.cellWidth<=0 || grid.cellHeight<=0) {
    throw new Error("Invalid collision grid");
  }
  const cell=(p:GridPoint)=>({x:Math.floor(p.x/grid.cellWidth),y:Math.floor(p.y/grid.cellHeight)});
  const s=cell(start),g=cell(goal);
  const valid=(x:number,y:number)=>x>=0&&y>=0&&x<grid.columns&&y<grid.rows;
  if(!valid(s.x,s.y)||!valid(g.x,g.y)||!grid.isWalkable(s.x,s.y)||!grid.isWalkable(g.x,g.y)) return undefined;
  const key=(x:number,y:number)=>x+","+y;
  const heuristic=(x:number,y:number)=>Math.abs(g.x-x)+Math.abs(g.y-y);
  const open:Node[]=[{...s,g:0,f:heuristic(s.x,s.y)}], best=new Map<string,number>([[key(s.x,s.y),0]]), closed=new Set<string>();
  const dirs=[[0,-1],[-1,0],[1,0],[0,1]] as const;
  while(open.length){
    open.sort((a,b)=>a.f-b.f||a.g-b.g||a.y-b.y||a.x-b.x);
    const current=open.shift()!, k=key(current.x,current.y);
    if(closed.has(k)) continue;
    if(current.x===g.x&&current.y===g.y){
      const path:GridPoint[]=[];
      let n:Node|undefined=current;
      while(n){path.push({x:(n.x+.5)*grid.cellWidth,y:(n.y+.5)*grid.cellHeight});n=n.parent;}
      path.reverse();path[0]={...start};path[path.length-1]={...goal};return path;
    }
    closed.add(k);
    for(const [dx,dy] of dirs){
      const x=current.x+dx,y=current.y+dy,nk=key(x,y);
      if(!valid(x,y)||closed.has(nk)||!grid.isWalkable(x,y)) continue;
      const cost=current.g+1;
      if(cost>=(best.get(nk)??Infinity)) continue;
      best.set(nk,cost);open.push({x,y,g:cost,f:cost+heuristic(x,y),parent:current});
    }
  }
  return undefined;
}
