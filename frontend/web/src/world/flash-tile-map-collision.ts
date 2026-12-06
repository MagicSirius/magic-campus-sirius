export interface TileCollisionCell { posX:number; posY:number; resCode:number|string; }
export interface TileMapCollision {
  mapWidth:number;
  mapHeight:number;
  cells: readonly TileCollisionCell[];
}
const TILE_WIDTH=200;
const TILE_HEIGHT=100;

/** Reproduces StageMain.createHitTest for MAP_TYPE_TILE.
 * Odd resource codes block the cell; missing/even codes are walkable.
 * Geometry is the alternating 200x100 diamond lattice used by the Flash client.
 */
export class FlashTileMapCollision {
  private readonly blocked=new Set<string>();
  constructor(private readonly map:TileMapCollision) {
    if(!Number.isFinite(map.mapWidth)||!Number.isFinite(map.mapHeight)||map.mapWidth<=0||map.mapHeight<=0) {
      throw new Error("Invalid tile map dimensions");
    }
    for(const cell of map.cells) {
      if(!Number.isInteger(cell.posX)||!Number.isInteger(cell.posY)||!Number.isFinite(Number(cell.resCode))) {
        throw new Error("Invalid tile collision cell");
      }
      if(Math.abs(Number(cell.resCode)%2)===1) this.blocked.add(cell.posX+","+cell.posY);
    }
  }

  isWalkable(x:number,y:number):boolean {
    if(!Number.isFinite(x)||!Number.isFinite(y)||x<0||y<0||x>this.map.mapWidth||y>this.map.mapHeight) return false;
    // Each row is 50px high; odd rows shift the diamond lattice by half a tile.
    const row=Math.floor(y/(TILE_HEIGHT/2));
    const offset=(row%2===0)?0:TILE_WIDTH/2;
    const column=Math.round((x-offset)/TILE_WIDTH);
    const centerX=offset+column*TILE_WIDTH;
    const centerY=row*(TILE_HEIGHT/2)+(TILE_HEIGHT/2);
    // Point-in-diamond test for the exact 200x100 polygon drawn by StageMain.
    const inside=(Math.abs(x-centerX)/(TILE_WIDTH/2))+
      (Math.abs(y-centerY)/(TILE_HEIGHT/2))<=1;
    if(!inside) return false;
    const cellY=row;
    return !this.blocked.has(column+","+cellY);
  }
}
