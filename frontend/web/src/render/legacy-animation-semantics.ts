export const LEGACY_DIRECTIONS = {
  0: "down",
  1: "left",
  2: "down-left",
  3: "up-left",
  4: "up",
  5: "up-right",
  6: "right",
  7: "down-right",
} as const;

export type LegacyDirectionCode = keyof typeof LEGACY_DIRECTIONS;

export const LEGACY_BEHAVIORS = {
  0: { key: "breath", aliases: ["BH_BREATH_SLOW", "BH_BREATH_FAST"], confidence: "documented" },
  1: { key: "run-fast", aliases: ["BH_RUN_FAST"], confidence: "documented" },
  2: { key: "run-normal", aliases: ["BH_RUN_NORMAL"], confidence: "documented" },
  3: { key: "attack", aliases: ["BH_ATTACK"], confidence: "documented" },
  4: { key: "sit-or-dead", aliases: ["BH_SIT", "BH_DEAD"], confidence: "ambiguous" },
  5: { key: "hurt", aliases: ["BH_HURT"], confidence: "documented" },
  6: { key: "defence", aliases: ["BH_DEFENCE"], confidence: "documented" },
  7: { key: "magic", aliases: ["BH_MAGIC"], confidence: "documented" },
} as const;

export type KnownBehaviorCode = keyof typeof LEGACY_BEHAVIORS;

export interface LegacyTimelineLabel {
  direction: number;
  behavior: number;
  label: string;
}

/**
 * Root timeline labels follow the original GameRes format "direction-behavior".
 * Alternative model behavior codes 8, 9 and 10 are intentionally preserved
 * as unknown values until visual inspection identifies their semantics.
 */
export function parseLegacyTimelineLabel(label: string): LegacyTimelineLabel | undefined {
  const match = /^(\\d+)-(\\d+)$/.exec(label);
  if (!match) return undefined;
  const direction = Number(match[1]);
  const behavior = Number(match[2]);
  if (!Number.isInteger(direction) || direction < 0 || direction > 7 ||
      !Number.isInteger(behavior) || behavior < 0 || behavior > 10) return undefined;
  return { direction, behavior, label };
}

export function getKnownBehavior(behavior: number) {
  return Object.prototype.hasOwnProperty.call(LEGACY_BEHAVIORS, behavior)
    ? LEGACY_BEHAVIORS[behavior as KnownBehaviorCode]
    : undefined;
}
