import { MovementRPC, type MovementRoute } from "../network/movement-rpc";
import type { SiriusMapRenderer, WorldActor } from "../render/map-renderer";
import type { ClassAnimationResolver } from "../assets/class-animation-resolver";

export interface MovementActor extends WorldActor {
  kind: "player";
  model: string;
  direction: number;
}
export interface MovementControllerOptions {
  characterId: number;
  renderer: SiriusMapRenderer;
  rpc: MovementRPC;
  animations: ClassAnimationResolver;
  getActor: () => MovementActor;
  getCenter: () => readonly [number, number];
  onError?: (error: Error) => void;
}

/** Coordinates user-issued routes with authoritative server movement RPCs.
 * Pathfinding remains an injected responsibility; this controller never
 * fabricates a route or commits a final position before the server callback.
 */
export class BrowserMovementController {
  private moving = false;
  private requestSequence = 0;
  private lastRoute: MovementRoute | null = null;
  constructor(private readonly options: MovementControllerOptions) {}

  async start(route: MovementRoute): Promise<void> {
    if (this.moving) await this.stop();
    const actor = this.options.getActor();
    if (route.id !== this.options.characterId || route.x !== actor.x || route.y !== actor.y || route.route.length === 0) {
      throw new Error("Route does not match the current character position.");
    }
    const sequence = ++this.requestSequence;
    try {
      await this.options.rpc.run(route);
      if (sequence !== this.requestSequence) return;
      this.moving = true;
      this.lastRoute = route;
      await this.setAnimation(actor, 2, true);
    } catch (error) {
      this.options.onError?.(error instanceof Error ? error : new Error("Movement request failed"));
      throw error;
    }
  }

  async stop(): Promise<void> {
    if (!this.moving) return;
    const actor = this.options.getActor();
    const [centerX, centerY] = this.options.getCenter();
    const route = this.lastRoute;
    ++this.requestSequence;
    this.moving = false;
    this.lastRoute = null;
    try {
      await this.options.rpc.stop(actor.x, actor.y, centerX, centerY, actor.direction, route);
      await this.setAnimation(actor, 0, true);
    } catch (error) {
      this.options.onError?.(error instanceof Error ? error : new Error("Movement stop failed"));
      throw error;
    }
  }

  /** Feed scene onCR callbacks here. Only the authenticated own actor is used
   * to refresh local position; other actors remain owned by scene population.
   */
  async onSceneMovement(payload: unknown): Promise<void> {
    if (!payload || typeof payload !== "object") return;
    const data = payload as Record<string, unknown>;
    if (Number(data.id) !== this.options.characterId) return;
    const x = Number(data.x), y = Number(data.y);
    if (!Number.isFinite(x) || !Number.isFinite(y)) return;
    const actor = this.options.getActor();
    const direction = Number.isInteger(data.direction) && Number(data.direction) >= 0 && Number(data.direction) <= 7
      ? Number(data.direction) : actor.direction;
    const next = { ...actor, x, y, direction };
    this.options.renderer.upsertActor(next);
    if (Array.isArray(data.route) && data.route.length <= 256) {
      this.moving = data.route.length > 1;
      await this.setAnimation(next, this.moving ? 2 : 0, true);
    }
  }

  async setDirection(direction: number): Promise<void> {
    if (!Number.isInteger(direction) || direction < 0 || direction > 7) throw new Error("Invalid direction");
    const actor = this.options.getActor();
    const next = { ...actor, direction };
    this.options.renderer.upsertActor(next);
    await this.setAnimation(next, this.moving ? 2 : 0, true);
  }

  private async setAnimation(actor: MovementActor, behavior: number, loop: boolean): Promise<void> {
    const player = await this.options.animations.createPlayer(actor.model, actor.direction, behavior, loop);
    if (player) this.options.renderer.setActorAnimation(actor.id, player);
  }
}
