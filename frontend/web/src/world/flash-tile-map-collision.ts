export interface TileCollisionCell { posX: number; posY: number; resCode: number | string; }
export interface TileMapCollision {
  mapWidth: number;
  mapHeight: number;
  cells: readonly TileCollisionCell[];
}

const TILE_WIDTH = 200;
const TILE_HEIGHT = 100;
const ROW_STEP = TILE_HEIGHT / 2;

/**
 * Mirrors StageMain.buildTile/createHitTest for MAP_TYPE_TILE.
 * The Flash client indexes cells as cellData[posX][posY]. Odd resCodes
 * suppress the corresponding walkable diamond; missing/even cells are drawn
 * as walkable diamonds. This is not the MAP_HIT_NEW bitmap format.
 */
export class FlashTileMapCollision {
  private readonly blocked = new Set<string>();

  constructor(private readonly map: TileMapCollision) {
    if (!Number.isFinite(map.mapWidth) || !Number.isFinite(map.mapHeight) ||
        map.mapWidth <= 0 || map.mapHeight <= 0) {
      throw new Error("Invalid tile map dimensions");
    }

    for (const cell of map.cells) {
      if (!Number.isInteger(cell.posX) || !Number.isInteger(cell.posY) ||
          !Number.isFinite(Number(cell.resCode))) {
        throw new Error("Invalid tile collision cell");
      }
      if (Math.abs(Number(cell.resCode) % 2) === 1) {
        this.blocked.add(this.key(cell.posX, cell.posY));
      }
    }
  }

  isWalkable(x: number, y: number): boolean {
    if (!Number.isFinite(x) || !Number.isFinite(y) ||
        x < 0 || y < 0 || x > this.map.mapWidth || y > this.map.mapHeight) {
      return false;
    }

    // createHitTest iterates cell Y in half-height increments. Check nearby
    // rows because adjacent diamonds meet at their vertices and edges.
    const approximateRow = Math.floor(y / ROW_STEP);
    for (let cellY = approximateRow - 1; cellY <= approximateRow + 1; cellY++) {
      const centerY = ROW_STEP * cellY + ROW_STEP;
      const verticalDistance = Math.abs(y - centerY);
      if (verticalDistance > TILE_HEIGHT / 2) continue;

      // Even rows are centered at x=200*cellX; odd rows at x=200*cellX+100.
      const offset = cellY % 2 === 0 ? 0 : TILE_WIDTH / 2;
      const approximateColumn = Math.round((x - offset) / TILE_WIDTH);
      for (let cellX = approximateColumn - 1; cellX <= approximateColumn + 1; cellX++) {
        if (this.blocked.has(this.key(cellX, cellY))) continue;

        const centerX = TILE_WIDTH * cellX + offset;
        const horizontalDistance = Math.abs(x - centerX);
        const normalizedDistance =
          horizontalDistance / (TILE_WIDTH / 2) +
          verticalDistance / (TILE_HEIGHT / 2);

        // Same four vertices as StageMain.createHitTest; shared borders count
        // as walkable if at least one adjacent walkable polygon contains point.
        if (normalizedDistance <= 1) return true;
      }
    }
    return false;
  }

  private key(x: number, y: number): string {
    return x + "," + y;
  }
}
