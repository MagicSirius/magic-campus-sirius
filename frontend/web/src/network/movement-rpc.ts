import type { SiriusGatewayClient } from "./gateway-client";

export type ScenePoint = readonly [number, number];
export interface MovementRoute {
  id: number;
  x: number;
  y: number;
  route: readonly ScenePoint[];
}

function point(x: number, y: number): void {
  if (!Number.isFinite(x) || !Number.isFinite(y)) throw new Error("Invalid scene coordinates");
}
function routePayload(move: MovementRoute) {
  point(move.x, move.y);
  if (!Number.isSafeInteger(move.id) || move.id <= 0) throw new Error("Invalid actor id");
  return { id: move.id, x: move.x, y: move.y, route: move.route.map(([x, y]) => {
    point(x, y);
    return [x, y];
  }) };
}

/** Legacy movement wire contract. Caller owns pathfinding, scene readiness,
 * rate scheduling and reconciliation; this adapter never changes local position.
 * Reference: docs/client/object/Player.as and scene/movement.go.
 */
export class MovementRPC {
  constructor(private readonly gateway: Pick<SiriusGatewayClient, "rpc">) {}

  async run(move: MovementRoute): Promise<void> {
    if (!move.route.length) throw new Error("Movement route is empty");
    await this.send("udcr", [routePayload(move)]);
  }

  async stop(x: number, y: number, centerX: number, centerY: number,
    direction: number, previousRoute: MovementRoute | null = null): Promise<void> {
    point(x, y);
    point(centerX, centerY);
    if (!Number.isInteger(direction) || direction < 0 || direction > 7) throw new Error("Invalid direction");
    await this.send("udcp", [x, y, centerX, centerY, direction,
      previousRoute ? routePayload(previousRoute) : null]);
  }

  async checkEncounter(x: number, y: number): Promise<unknown> {
    point(x, y);
    return this.gateway.rpc("scene", "cbom", [x, y]);
  }

  private async send(method: string, args: unknown[]): Promise<void> {
    const result = await this.gateway.rpc<unknown>("scene", method, args);
    if (result && typeof result === "object" && "success" in result && result.success === false) {
      throw new Error("Movement rejected by server");
    }
  }
}
