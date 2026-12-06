import {
  SiriusWebAssetResolver,
  type WebAssetKind,
} from "./asset-manifest";
import type {
  MapAssetResolver,
  MapChunkDefinition,
  WorldActor,
} from "../render/map-renderer";

/**
 * Adapts the approved web asset manifest to the map renderer.
 * A chunk/actor must reference a manifest ID; filenames and resource codes
 * are never converted into URLs implicitly.
 */
export class ManifestMapAssetResolver implements MapAssetResolver {
  constructor(private readonly assets: SiriusWebAssetResolver) {}

  mapChunk(_mapId: number, chunk: MapChunkDefinition): string {
    if (!chunk.assetId) {
      throw new Error(`Map chunk ${chunk.row}:${chunk.col} has no approved assetId.`);
    }
    return this.assets.url(chunk.assetId, "map-chunk");
  }

  actor(actor: WorldActor): string | undefined {
    if (!actor.assetId) return undefined;
    const kind: WebAssetKind = "actor-sprite";
    return this.assets.url(actor.assetId, kind);
  }
}
