export interface SpriteAnimation {
  frameWidth: number;
  frameHeight: number;
  frameCount: number;
  frameRate: number;
  /** Optional per-frame durations from the audited legacy timeline, in ms. */
  frameDurationsMs?: number[];
  loop: boolean;
  columns: number;
  rows: number;
}

export interface SpriteSheetDefinition {
  src: string;
  animations: Record<string, SpriteAnimation>;
}

export interface SpriteFrame {
  x: number;
  y: number;
  width: number;
  height: number;
}

/**
 * Generic sprite-sheet player. Frame metadata must come from verified Sirius
 * assets; this class does not infer frame layouts from SWF resource codes.
 */
export class SpriteSheetPlayer {
  private image?: HTMLImageElement;
  private elapsed = 0;
  private frameIndex = 0;
  private animationName = "";
  private definition?: SpriteAnimation;
  private loaded = false;
  private failed = false;

  constructor(private readonly sheet: SpriteSheetDefinition) {}

  async load(): Promise<void> {
    if (this.loaded) return;
    if (this.failed) throw new Error("Sprite sheet failed to load.");
    const image = new Image();
    image.decoding = "async";
    this.image = image;
    await new Promise<void>((resolve, reject) => {
      image.onload = () => {
        this.loaded = true;
        resolve();
      };
      image.onerror = () => {
        this.failed = true;
        reject(new Error("Unable to load sprite sheet: " + this.sheet.src));
      };
      image.src = this.sheet.src;
    });
    for (const [name, animation] of Object.entries(this.sheet.animations)) {
      if (!Number.isInteger(animation.frameWidth) || animation.frameWidth <= 0 ||
          !Number.isInteger(animation.frameHeight) || animation.frameHeight <= 0 ||
          !Number.isInteger(animation.frameCount) || animation.frameCount <= 0 ||
          !Number.isInteger(animation.columns) || animation.columns <= 0 ||
          !Number.isInteger(animation.rows) || animation.rows <= 0 ||
          animation.frameCount > animation.columns * animation.rows ||
          animation.frameWidth * animation.columns > image.naturalWidth ||
          animation.frameHeight * animation.rows > image.naturalHeight ||
          !Number.isFinite(animation.frameRate) || animation.frameRate <= 0 ||
          (animation.frameDurationsMs !== undefined &&
            (animation.frameDurationsMs.length !== animation.frameCount ||
             animation.frameDurationsMs.some((duration) => !Number.isFinite(duration) || duration <= 0)))) {
        throw new Error("Invalid sprite animation metadata: " + name);
      }
    }
  }

  play(name: string, restart = false): void {
    const animation = this.sheet.animations[name];
    if (!animation) throw new Error("Unknown sprite animation: " + name);
    if (this.animationName === name && !restart) return;
    this.animationName = name;
    this.definition = animation;
    this.frameIndex = 0;
    this.elapsed = 0;
  }

  update(deltaMs: number): void {
    if (!this.definition || !Number.isFinite(deltaMs) || deltaMs <= 0) return;
    this.elapsed += Math.min(deltaMs, 250);
    const durationForCurrentFrame = () =>
      this.definition!.frameDurationsMs?.[this.frameIndex] ?? 1000 / this.definition!.frameRate;
    while (this.elapsed >= durationForCurrentFrame()) {
      this.elapsed -= durationForCurrentFrame();
      if (this.frameIndex + 1 < this.definition.frameCount) {
        this.frameIndex += 1;
      } else if (this.definition.loop) {
        this.frameIndex = 0;
      } else {
        this.elapsed = 0;
        break;
      }
    }
  }

  getFrame(): SpriteFrame | undefined {
    if (!this.loaded || !this.definition) return undefined;
    const column = this.frameIndex % this.definition.columns;
    const row = Math.floor(this.frameIndex / this.definition.columns);
    return {
      x: column * this.definition.frameWidth,
      y: row * this.definition.frameHeight,
      width: this.definition.frameWidth,
      height: this.definition.frameHeight,
    };
  }

  draw(context: CanvasRenderingContext2D, x: number, y: number, width: number, height: number, flipX = false): void {
    const frame = this.getFrame();
    if (!frame || !this.image) return;
    context.save();
    if (flipX) {
      context.translate(x + width, y);
      context.scale(-1, 1);
      context.drawImage(this.image, frame.x, frame.y, frame.width, frame.height, 0, 0, width, height);
    } else {
      context.drawImage(this.image, frame.x, frame.y, frame.width, frame.height, x, y, width, height);
    }
    context.restore();
  }

  get isLoaded(): boolean { return this.loaded; }
  get currentAnimation(): string { return this.animationName; }
  get currentFrame(): number { return this.frameIndex; }
}
