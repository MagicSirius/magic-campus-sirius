export type CharacterGender = "male" | "female";

export interface LegacyPortraitReference {
  classId: number;
  classNamePtBr: string;
  gender: CharacterGender;
  imagePath: string;
  cacheMd5: string;
  /** Original TBL_CLASS largeImg field; not a web asset URL. */
  largeImageCode: number;
}

/**
 * References verified in docs/recovery/class-visual-assets.md.
 * These are legacy cache references only. They are intentionally not
 * registered in the browser asset manifest until a browser-ready copy,
 * redistribution rights, dimensions, MIME type and integrity are verified.
 */
export const LEGACY_CLASS_PORTRAITS: readonly LegacyPortraitReference[] = [
  { classId: 1, classNamePtBr: "Soldado Engenheiro", gender: "male", imagePath: "icon/creature/PC_MALE_200001.png", cacheMd5: "16b660379c083d96e9bbb529f89d1e50", largeImageCode: 0 },
  { classId: 1, classNamePtBr: "Soldado Engenheiro", gender: "female", imagePath: "icon/creature/PC_FEMALE_200001.png", cacheMd5: "34e3e95de82dac415f4e96b4c1852b2e", largeImageCode: 0 },
  { classId: 2, classNamePtBr: "Músico Espiritual", gender: "male", imagePath: "icon/creature/PC_MALE_200002.png", cacheMd5: "fccfff414b2c0cde7e1789e0329d947e", largeImageCode: 0 },
  { classId: 2, classNamePtBr: "Músico Espiritual", gender: "female", imagePath: "icon/creature/PC_FEMALE_200002.png", cacheMd5: "814157f477c5dc6a9e9b7e22ee15a96a", largeImageCode: 0 },
  { classId: 3, classNamePtBr: "Médico da Felicidade", gender: "male", imagePath: "icon/creature/PC_MALE_200003.png", cacheMd5: "53ba6225a5b62807aedf5c78a059be06", largeImageCode: 0 },
  { classId: 3, classNamePtBr: "Médico da Felicidade", gender: "female", imagePath: "icon/creature/PC_FEMALE_200003.png", cacheMd5: "e903f26e04ce5e88a1680f6ab17d398d", largeImageCode: 0 },
  { classId: 4, classNamePtBr: "Atirador Mágico", gender: "male", imagePath: "icon/creature/PC_MALE_200004.png", cacheMd5: "32656098e09bc098edc97d8dacb9b8bb", largeImageCode: 0 },
  { classId: 4, classNamePtBr: "Atirador Mágico", gender: "female", imagePath: "icon/creature/PC_FEMALE_200004.png", cacheMd5: "03745c005f0f2d869b25209325a39928", largeImageCode: 0 },
  { classId: 5, classNamePtBr: "Caçador do Sol", gender: "male", imagePath: "icon/creature/PC_MALE_200005.png", cacheMd5: "dd3ae475a1dea6c8f88f5574045632f7", largeImageCode: 0 },
  { classId: 5, classNamePtBr: "Caçador do Sol", gender: "female", imagePath: "icon/creature/PC_FEMALE_200005.png", cacheMd5: "e65b883781153e7d716912e5ee19d3f1", largeImageCode: 0 },
  { classId: 6, classNamePtBr: "Lutador Artista", gender: "male", imagePath: "icon/creature/PC_MALE_200006.png", cacheMd5: "b8f0e41d10519df730c3122c28f68d93", largeImageCode: 0 },
  { classId: 6, classNamePtBr: "Lutador Artista", gender: "female", imagePath: "icon/creature/PC_FEMALE_200006.png", cacheMd5: "09a1d51be84205eed2270edf549d09fa", largeImageCode: 0 },
] as const;

export function findLegacyClassPortrait(
  classId: number,
  gender: CharacterGender,
): LegacyPortraitReference | undefined {
  return LEGACY_CLASS_PORTRAITS.find((portrait) =>
    portrait.classId === classId && portrait.gender === gender
  );
}
