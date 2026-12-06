import type { SpriteSheetPlayer } from "./sprite-sheet-player";

export interface WorldMapDefinition {
  id: number;
  name: string;
  width: number;
  height: number;
  resCode: number | string;
  type: number;
}

export interface MapChunkDefinition {
  row: number;
  col: number;
  filename: string;
  assetId?: string;
  width?: number;
  height?: number;
}

export interface WorldActor {
  id: string | number;
  kind: "player" | "npc" | "creature" | "scene-item";
  x: number;
  y: number;
  width: number;
  height: number;
  assetId?: string;
  label?: string;
  direction?: number;
}

export interface MapAssetResolver {
  mapChunk(mapId: number, chunk: MapChunkDefinition): string;
  actor?(actor: WorldActor): string | undefined;
}

export interface RendererOptions {
  canvas: HTMLCanvasElement;
  resolver: MapAssetResolver;
  onActorClick?: (actor: WorldActor) => void;
  backgroundColor?: string;
}

interface LoadedChunk {
  definition: MapChunkDefinition;
  image: HTMLImageElement;
  state: "loading" | "loaded" | "failed";
}

/**
 * Canvas 2D renderer foundation for the browser client.
 * Coordinates are authoritative world pixels; actor sorting is by foot-point Y.
 * Asset URL mapping is injected because the legacy resource server/CDN layout
 * must be configured from the deployed environment, not guessed here.
 */
export class SiriusMapRenderer {
  private readonly canvas: HTMLCanvasElement;
  private readonly context: CanvasRenderingContext2D;
  private readonly resolver: MapAssetResolver;
  private readonly chunks = new Map<string, LoadedChunk>();
  private readonly actors = new Map<string, WorldActor>();
  private map?: WorldMapDefinition;
  private scale = 1;
  private cameraX = 0;
  private cameraY = 0;
  private frame = 0;
  private lastAnimationTime?: number;
  private readonly animatedActors = new Map<string, SpriteSheetPlayer>();
  private destroyed = false;
  private dragging = false;
  private lastPointer?: { x: number; y: number };
  private pointerMoved = false;
  private readonly backgroundColor: string;
  private readonly onActorClick?: (actor: WorldActor) => void;

  constructor(options: RendererOptions) {
    this.canvas = options.canvas;
    const context = this.canvas.getContext("2d", { alpha: false });
    if (!context) throw new Error("Canvas 2D context is unavailable.");
    this.context = context;
    this.resolver = options.resolver;
    this.backgroundColor = options.backgroundColor ?? "#18202b";
    this.onActorClick = options.onActorClick;
    this.canvas.addEventListener("pointerdown", this.handlePointerDown);
    this.canvas.addEventListener("pointermove", this.handlePointerMove);
    this.canvas.addEventListener("pointerup", this.handlePointerUp);
    this.canvas.addEventListener("pointercancel", this.handlePointerUp);
    this.canvas.addEventListener("wheel", this.handleWheel, { passive: false });
  }

  async loadMap(map: WorldMapDefinition, chunks: MapChunkDefinition[]): Promise<void> {
    this.assertAlive();
    if (!Number.isSafeInteger(map.id) || map.id <= 0 || map.width <= 0 || map.height <= 0) {
      throw new Error("Invalid map definition.");
    }
    this.map = map;
    this.clearChunks();
    const jobs = chunks.map((chunk) => this.loadChunk(map.id, chunk));
    await Promise.all(jobs);
    this.centerCamera();
    this.render();
  }

  setActors(actors: WorldActor[]): void {
    this.assertAlive();
    this.actors.clear();
    for (const actor of actors) {
      if (!Number.isFinite(actor.x) || !Number.isFinite(actor.y) ||
          !Number.isFinite(actor.width) || !Number.isFinite(actor.height) ||
          actor.width <= 0 || actor.height <= 0) continue;
      this.actors.set(String(actor.id), { ...actor });
    }
    for (const id of this.animatedActors.keys()) {
      if (!this.actors.has(id)) this.animatedActors.delete(id);
    }
    this.render();
  }

  upsertActor(actor: WorldActor): void {
    this.assertAlive();
    if (!Number.isFinite(actor.x) || !Number.isFinite(actor.y)) return;
    this.actors.set(String(actor.id), { ...actor });
    this.render();
  }

  /** Attach an already loaded, approved sprite player to an existing actor. */
  setActorAnimation(id: string | number, player?: SpriteSheetPlayer): void {
    this.assertAlive();
    const key = String(id);
    if (!this.actors.has(key)) throw new Error("Unknown actor: " + key);
    if (player) {
      if (!player.isLoaded || !player.getFrame()) throw new Error("Sprite player must be loaded and playing.");
      this.animatedActors.set(key, player);
    } else {
      this.animatedActors.delete(key);
    }
    this.render();
  }

  removeActor(id: string | number): void {
    this.animatedActors.delete(String(id));
    this.actors.delete(String(id));
    this.render();
  }

  setCamera(x: number, y: number): void {
    if (!this.map) return;
    this.cameraX = Math.max(0, Math.min(x, Math.max(0, this.map.width - this.viewportWidth / this.scale)));
    this.cameraY = Math.max(0, Math.min(y, Math.max(0, this.map.height - this.viewportHeight / this.scale)));
    this.render();
  }

  setZoom(nextScale: number, anchorX = this.viewportWidth / 2, anchorY = this.viewportHeight / 2): void {
    const next = Math.max(0.25, Math.min(2.5, nextScale));
    const worldX = this.cameraX + anchorX / this.scale;
    const worldY = this.cameraY + anchorY / this.scale;
    this.scale = next;
    this.setCamera(worldX - anchorX / next, worldY - anchorY / next);
  }

  resize(width: number, height: number, pixelRatio = window.devicePixelRatio || 1): void {
    this.canvas.width = Math.max(1, Math.floor(width * pixelRatio));
    this.canvas.height = Math.max(1, Math.floor(height * pixelRatio));
    this.canvas.style.width = `${width}px`;
    this.canvas.style.height = `${height}px`;
    this.context.setTransform(pixelRatio, 0, 0, pixelRatio, 0, 0);
    this.render();
  }

  render(): void {
    if (this.destroyed) return;
    if (this.frame) return;
    this.frame = requestAnimationFrame((now) => {
      this.frame = 0;
      const delta = this.lastAnimationTime === undefined ? 0 : now - this.lastAnimationTime;
      this.lastAnimationTime = now;
      for (const player of new Set(this.animatedActors.values())) player.update(delta);
      this.draw();
      if (this.animatedActors.size && this.map) this.render();
      else this.lastAnimationTime = undefined;
    });
  }

  destroy(): void {
    this.destroyed = true;
    cancelAnimationFrame(this.frame);
    this.clearChunks();
    this.actors.clear();
    this.animatedActors.clear();
    this.canvas.removeEventListener("pointerdown", this.handlePointerDown);
    this.canvas.removeEventListener("pointermove", this.handlePointerMove);
    this.canvas.removeEventListener("pointerup", this.handlePointerUp);
    this.canvas.removeEventListener("pointercancel", this.handlePointerUp);
    this.canvas.removeEventListener("wheel", this.handleWheel);
  }

  private get viewportWidth(): number { return this.canvas.clientWidth || this.canvas.width; }
  private get viewportHeight(): number { return this.canvas.clientHeight || this.canvas.height; }

  private async loadChunk(mapId: number, definition: MapChunkDefinition): Promise<void> {
    const key = `${definition.row}:${definition.col}`;
    const image = new Image();
    image.decoding = "async";
    const entry: LoadedChunk = { definition, image, state: "loading" };
    this.chunks.set(key, entry);
    image.onload = () => { entry.state = "loaded"; this.render(); };
    image.onerror = () => { entry.state = "failed"; this.render(); };
    image.src = this.resolver.mapChunk(mapId, definition);
    await new Promise<void>((resolve) => {
      image.onload = () => { entry.state = "loaded"; this.render(); resolve(); };
      image.onerror = () => { entry.state = "failed"; this.render(); resolve(); };
    });
  }

  private draw(): void {
    const ctx = this.context;
    const width = this.viewportWidth;
    const height = this.viewportHeight;
    ctx.clearRect(0, 0, width, height);
    ctx.fillStyle = this.backgroundColor;
    ctx.fillRect(0, 0, width, height);
    if (!this.map) return;

    ctx.save();
    ctx.scale(this.scale, this.scale);
    ctx.translate(-this.cameraX, -this.cameraY);

    // Legacy MapContainer uses 100x100 world-pixel cells for normal maps.
    for (const chunk of this.chunks.values()) {
      if (chunk.state !== "loaded" || !chunk.image.naturalWidth) continue;
      const cellWidth = 100;
      const cellHeight = 100;
      const x = chunk.definition.col * cellWidth;
      const y = chunk.definition.row * cellHeight;
      ctx.drawImage(chunk.image, x, y, chunk.definition.width ?? cellWidth, chunk.definition.height ?? cellHeight);
    }

    const ordered = [...this.actors.values()].sort((a, b) => (a.y + a.height) - (b.y + b.height));
    for (const actor of ordered) this.drawActor(ctx, actor);
    ctx.restore();
  }

  private drawActor(ctx: CanvasRenderingContext2D, actor: WorldActor): void {
    const player = this.animatedActors.get(String(actor.id));
    if (player?.getFrame()) {
      player.draw(ctx, actor.x, actor.y, actor.width, actor.height);
      return;
    }
    const url = this.resolver.actor?.(actor);
    if (url) {
      const image = this.getActorImage(url);
      if (image?.complete && image.naturalWidth) {
        ctx.drawImage(image, actor.x, actor.y, actor.width, actor.height);
        return;
      }
    }
    ctx.fillStyle = actor.kind === "player" ? "#4da3ff" : actor.kind === "npc" ? "#e4bd63" : "#d46b6b";
    ctx.fillRect(actor.x, actor.y, actor.width, actor.height);
    if (actor.label) {
      ctx.font = "12px sans-serif";
      ctx.textAlign = "center";
      ctx.fillStyle = "#fff";
      ctx.fillText(actor.label, actor.x + actor.width / 2, actor.y - 4);
    }
  }

  private actorImages = new Map<string, HTMLImageElement>();
  private getActorImage(url: string): HTMLImageElement | undefined {
    let image = this.actorImages.get(url);
    if (!image) {
      image = new Image();
      image.src = url;
      image.onload = () => this.render();
      this.actorImages.set(url, image);
    }
    return image;
  }

  private centerCamera(): void {
    if (!this.map) return;
    this.scale = Math.min(this.viewportWidth / this.map.width, this.viewportHeight / this.map.height, 1);
    this.cameraX = Math.max(0, (this.map.width - this.viewportWidth / this.scale) / 2);
    this.cameraY = Math.max(0, (this.map.height - this.viewportHeight / this.scale) / 2);
  }

  private clearChunks(): void {
    for (const chunk of this.chunks.values()) {
      chunk.image.onload = null;
      chunk.image.onerror = null;
      chunk.image.src = "";
    }
    this.chunks.clear();
    this.actorImages.clear();
  }

  private assertAlive(): void {
    if (this.destroyed) throw new Error("Renderer has been destroyed.");
  }

  private pointerPosition(event: PointerEvent): { x: number; y: number } {
    const rect = this.canvas.getBoundingClientRect();
    return { x: event.clientX - rect.left, y: event.clientY - rect.top };
  }

  private handlePointerDown = (event: PointerEvent): void => {
    this.dragging = true;
    this.lastPointer = this.pointerPosition(event);
    this.pointerMoved = false;
    this.canvas.setPointerCapture(event.pointerId);
  };

  private handlePointerMove = (event: PointerEvent): void => {
    if (!this.dragging || !this.lastPointer) return;
    const point = this.pointerPosition(event);
    if (Math.abs(point.x - this.lastPointer.x) + Math.abs(point.y - this.lastPointer.y) > 3) this.pointerMoved = true;
    this.setCamera(this.cameraX - (point.x - this.lastPointer.x) / this.scale,
      this.cameraY - (point.y - this.lastPointer.y) / this.scale);
    this.lastPointer = point;
  };

  private handlePointerUp = (event: PointerEvent): void => {
    if (this.dragging && !this.pointerMoved && this.onActorClick) {
      const point = this.pointerPosition(event);
      const worldX = this.cameraX + point.x / this.scale;
      const worldY = this.cameraY + point.y / this.scale;
      const hit = [...this.actors.values()].sort((a, b) => (b.y + b.height) - (a.y + a.height))
        .find((actor) => worldX >= actor.x && worldX <= actor.x + actor.width &&
          worldY >= actor.y && worldY <= actor.y + actor.height);
      if (hit) this.onActorClick(hit);
    }
    this.dragging = false;
    this.lastPointer = undefined;
  };

  private handleWheel = (event: WheelEvent): void => {
    event.preventDefault();
    const point = this.pointerPosition(event as unknown as PointerEvent);
    this.setZoom(this.scale * (event.deltaY < 0 ? 1.1 : 0.9), point.x, point.y);
  };
}
