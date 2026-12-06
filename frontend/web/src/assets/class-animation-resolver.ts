import { SiriusWebAssetResolver } from "./asset-manifest";
import { SpriteSheetPlayer } from "../render/sprite-sheet-player";
import { parseLegacyTimelineLabel } from "../render/legacy-animation-semantics";

export interface ClassAnimationEntry {
  model: string;
  label: string;
  assetId: string;
  frameWidth: number;
  frameHeight: number;
  frameCount: number;
  frameDurationsMs: number[];
}

/** Only explicitly approved asset IDs can be loaded. No legacy URL guessing. */
export class ClassAnimationResolver {
  private readonly entries = new Map<string, ClassAnimationEntry>();
  constructor(private readonly assets: SiriusWebAssetResolver, entries: ClassAnimationEntry[]) {
    for (const entry of entries) {
      const parsed = parseLegacyTimelineLabel(entry.label);
      if (!parsed || entry.label !== `${parsed.direction}-${parsed.behavior}` || !entry.model.trim()) {
        throw new Error("Invalid class animation identity");
      }
      const asset = assets.get(entry.assetId);
      if (!asset || asset.kind !== "actor-sprite" || asset.mimeType !== "image/png" ||
          !Number.isSafeInteger(entry.frameWidth) || entry.frameWidth <= 0 ||
          !Number.isSafeInteger(entry.frameHeight) || entry.frameHeight <= 0 ||
          !Number.isSafeInteger(entry.frameCount) || entry.frameCount <= 0 ||
          asset.width !== entry.frameWidth * entry.frameCount || asset.height !== entry.frameHeight ||
          entry.frameDurationsMs.length !== entry.frameCount ||
          entry.frameDurationsMs.some(d => !Number.isFinite(d) || d <= 0)) {
        throw new Error("Invalid or unapproved class animation: " + entry.assetId);
      }
      const key = JSON.stringify([entry.model, entry.label]);
      if (this.entries.has(key)) throw new Error("Duplicate class animation: " + key);
      this.entries.set(key, { ...entry, frameDurationsMs: [...entry.frameDurationsMs] });
    }
  }

  async createPlayer(model: string, direction: number, behavior: number, loop: boolean): Promise<SpriteSheetPlayer | undefined> {
    const label = `${direction}-${behavior}`;
    const entry = this.entries.get(JSON.stringify([model, label]));
    if (!entry) return undefined;
    const player = new SpriteSheetPlayer({
      src: this.assets.url(entry.assetId, "actor-sprite"),
      animations: {
        [label]: {
          frameWidth: entry.frameWidth, frameHeight: entry.frameHeight,
          frameCount: entry.frameCount, columns: entry.frameCount, rows: 1,
          frameRate: 1000 / entry.frameDurationsMs[0],
          frameDurationsMs: [...entry.frameDurationsMs], loop,
        },
      },
    });
    await player.load();
    player.play(label);
    return player;
  }
}
