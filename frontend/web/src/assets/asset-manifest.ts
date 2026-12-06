export type WebAssetKind = "map-chunk" | "actor-sprite" | "portrait" | "effect";

export interface WebAssetRecord {
  id: string;
  kind: WebAssetKind;
  url: string;
  mimeType: "image/png" | "image/jpeg" | "image/webp";
  width: number;
  height: number;
  source: "original-authorized" | "converted-authorized" | "original-created";
  licenseRef: string;
  sha256?: string;
}

export interface WebAssetManifest {
  version: 1;
  assets: WebAssetRecord[];
}

export interface AssetResolverOptions {
  baseUrl: string;
  manifest: WebAssetManifest;
  allowedOrigins?: string[];
}

const ALLOWED_MIME = new Set(["image/png", "image/jpeg", "image/webp"]);

export class SiriusWebAssetResolver {
  private readonly records = new Map<string, WebAssetRecord>();
  private readonly base: URL;
  private readonly allowedOrigins: Set<string>;

  constructor(options: AssetResolverOptions) {
    this.base = new URL(options.baseUrl);
    if (this.base.protocol !== "https:" && this.base.hostname !== "localhost") {
      throw new Error("Web asset base URL must use HTTPS.");
    }
    this.allowedOrigins = new Set([this.base.origin, ...(options.allowedOrigins ?? [])]);
    if (options.manifest.version !== 1) throw new Error("Unsupported web asset manifest version.");

    for (const asset of options.manifest.assets) {
      if (!asset.id.trim() || this.records.has(asset.id)) throw new Error("Duplicate or empty web asset ID.");
      if (!ALLOWED_MIME.has(asset.mimeType)) throw new Error("Unsupported web asset MIME type.");
      if (!Number.isSafeInteger(asset.width) || asset.width <= 0 ||
          !Number.isSafeInteger(asset.height) || asset.height <= 0) {
        throw new Error("Invalid dimensions for web asset: " + asset.id);
      }
      if (!asset.licenseRef.trim()) throw new Error("Asset is missing its rights/authorization reference: " + asset.id);
      if (asset.source === "converted-authorized" && !asset.sha256) {
        throw new Error("Converted assets require a SHA-256 integrity value: " + asset.id);
      }
      const url = new URL(asset.url, this.base);
      if (!this.allowedOrigins.has(url.origin) || url.protocol !== "https:" && url.hostname !== "localhost") {
        throw new Error("Asset URL origin is not allowed: " + asset.id);
      }
      if (url.username || url.password) throw new Error("Credentials are forbidden in asset URLs.");
      this.records.set(asset.id, { ...asset, url: url.toString() });
    }
  }

  get(id: string): WebAssetRecord | undefined {
    const record = this.records.get(id);
    return record ? { ...record } : undefined;
  }

  url(id: string, expectedKind?: WebAssetKind): string {
    const record = this.records.get(id);
    if (!record) throw new Error("Asset is not present in the approved web manifest: " + id);
    if (expectedKind && record.kind !== expectedKind) {
      throw new Error("Asset kind mismatch for " + id + ": expected " + expectedKind);
    }
    return record.url;
  }

  list(kind?: WebAssetKind): WebAssetRecord[] {
    return [...this.records.values()]
      .filter((record) => !kind || record.kind === kind)
      .map((record) => ({ ...record }));
  }
}

/**
 * Deliberately empty until each browser-ready image has a verified rights
 * reference and an integrity-checked file. SWF resources are not web assets.
 */
export const SIRIUS_WEB_ASSET_MANIFEST: WebAssetManifest = {
  version: 1,
  assets: [],
};
