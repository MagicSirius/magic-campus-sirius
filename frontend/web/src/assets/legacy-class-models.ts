export type ClassModelGender = "male" | "female";
export type ClassModelVariant = "primary" | "alternate";

export interface LegacyClassModelReference {
  classId: number;
  classNamePtBr: string;
  gender: ClassModelGender;
  variant: ClassModelVariant;
  resCode: string;
  logicalPath: string;
  cacheMd5: string;
}

/**
 * All 24 SWF model blobs were confirmed in frontend/s/res by the
 * class-visual-assets audit. These entries identify legacy source files;
 * they are not browser-ready sprites and must not be registered as PNG/WebP.
 */
export const LEGACY_CLASS_MODELS: readonly LegacyClassModelReference[] = [
  { classId: 1, classNamePtBr: "Soldado Engenheiro", gender: "male", variant: "primary", resCode: "2050070000001", logicalPath: "resource/creature/PC_MALE_200001.swf", cacheMd5: "b68e68f7e6ed33ca378b507e60664d2b" },
  { classId: 1, classNamePtBr: "Soldado Engenheiro", gender: "female", variant: "primary", resCode: "2050080000001", logicalPath: "resource/creature/PC_FEMALE_200001.swf", cacheMd5: "d0f31343c4877922fc9201747607b3b3" },
  { classId: 1, classNamePtBr: "Soldado Engenheiro", gender: "male", variant: "alternate", resCode: "2050070000011", logicalPath: "resource/creature/PC_MALE_200011.swf", cacheMd5: "05a8cd74b99040be44e03b52f6ff1adb" },
  { classId: 1, classNamePtBr: "Soldado Engenheiro", gender: "female", variant: "alternate", resCode: "2050080000011", logicalPath: "resource/creature/PC_FEMALE_200011.swf", cacheMd5: "81b9d7917029ee7808907bead69d1e7a" },
  { classId: 2, classNamePtBr: "Músico Espiritual", gender: "male", variant: "primary", resCode: "2050070000006", logicalPath: "resource/creature/PC_MALE_200006.swf", cacheMd5: "ff25826914665dc4620c39fb661f8224" },
  { classId: 2, classNamePtBr: "Músico Espiritual", gender: "female", variant: "primary", resCode: "2050080000006", logicalPath: "resource/creature/PC_FEMALE_200006.swf", cacheMd5: "ed3ae46d3adbc23ae204a920879fd8e4" },
  { classId: 2, classNamePtBr: "Músico Espiritual", gender: "male", variant: "alternate", resCode: "2050070000016", logicalPath: "resource/creature/PC_MALE_200016.swf", cacheMd5: "8aa882033919e917a52df47986a83a67" },
  { classId: 2, classNamePtBr: "Músico Espiritual", gender: "female", variant: "alternate", resCode: "2050080000016", logicalPath: "resource/creature/PC_FEMALE_200016.swf", cacheMd5: "cebf82b63135ea47dd2ab37d262c327d" },
  { classId: 3, classNamePtBr: "Médico da Felicidade", gender: "male", variant: "primary", resCode: "2050070000002", logicalPath: "resource/creature/PC_MALE_200002.swf", cacheMd5: "a0008db4b557457d3063cafd295ac9df" },
  { classId: 3, classNamePtBr: "Médico da Felicidade", gender: "female", variant: "primary", resCode: "2050080000002", logicalPath: "resource/creature/PC_FEMALE_200002.swf", cacheMd5: "25eae425871bb3907239c8de1ca1d7f4" },
  { classId: 3, classNamePtBr: "Médico da Felicidade", gender: "male", variant: "alternate", resCode: "2050070000012", logicalPath: "resource/creature/PC_MALE_200012.swf", cacheMd5: "f89e5f217bdea0169cc64bea0c875430" },
  { classId: 3, classNamePtBr: "Médico da Felicidade", gender: "female", variant: "alternate", resCode: "2050080000012", logicalPath: "resource/creature/PC_FEMALE_200012.swf", cacheMd5: "ea2e26e33410a2b5ff47129d3b52001d" },
  { classId: 4, classNamePtBr: "Atirador Mágico", gender: "male", variant: "primary", resCode: "2050070000005", logicalPath: "resource/creature/PC_MALE_200005.swf", cacheMd5: "5fd7d0051422b1a623fbf1af9c9c7683" },
  { classId: 4, classNamePtBr: "Atirador Mágico", gender: "female", variant: "primary", resCode: "2050080000005", logicalPath: "resource/creature/PC_FEMALE_200005.swf", cacheMd5: "49594e35d37179abd076b8834bd1a51d" },
  { classId: 4, classNamePtBr: "Atirador Mágico", gender: "male", variant: "alternate", resCode: "2050070000015", logicalPath: "resource/creature/PC_MALE_200015.swf", cacheMd5: "7ae83c8ad4f051d5abd3e2b95980866a" },
  { classId: 4, classNamePtBr: "Atirador Mágico", gender: "female", variant: "alternate", resCode: "2050080000015", logicalPath: "resource/creature/PC_FEMALE_200015.swf", cacheMd5: "3535b390f6fa7f5ed770a107705f176f" },
  { classId: 5, classNamePtBr: "Caçador do Sol", gender: "male", variant: "primary", resCode: "2050070000003", logicalPath: "resource/creature/PC_MALE_200003.swf", cacheMd5: "6fd901d68aecf577799ec3396c805f5c" },
  { classId: 5, classNamePtBr: "Caçador do Sol", gender: "female", variant: "primary", resCode: "2050080000003", logicalPath: "resource/creature/PC_FEMALE_200003.swf", cacheMd5: "530310cee6d8d9ddc9cbb523bb6f58e9" },
  { classId: 5, classNamePtBr: "Caçador do Sol", gender: "male", variant: "alternate", resCode: "2050070000013", logicalPath: "resource/creature/PC_MALE_200013.swf", cacheMd5: "95352bd8006672b8fb4e291a4ea069a2" },
  { classId: 5, classNamePtBr: "Caçador do Sol", gender: "female", variant: "alternate", resCode: "2050080000013", logicalPath: "resource/creature/PC_FEMALE_200013.swf", cacheMd5: "254a0a8cfc5350909fc23091f66d83e5" },
  { classId: 6, classNamePtBr: "Lutador Artista", gender: "male", variant: "primary", resCode: "2050070000004", logicalPath: "resource/creature/PC_MALE_200004.swf", cacheMd5: "13641a306a668b7847d0629381ab52bc" },
  { classId: 6, classNamePtBr: "Lutador Artista", gender: "female", variant: "primary", resCode: "2050080000004", logicalPath: "resource/creature/PC_FEMALE_200004.swf", cacheMd5: "4937e43ed8e4df22616d077511cc5b42" },
  { classId: 6, classNamePtBr: "Lutador Artista", gender: "male", variant: "alternate", resCode: "2050070000014", logicalPath: "resource/creature/PC_MALE_200014.swf", cacheMd5: "fcaa14b3bde8c5632bb0ebae19ee28bb" },
  { classId: 6, classNamePtBr: "Lutador Artista", gender: "female", variant: "alternate", resCode: "2050080000014", logicalPath: "resource/creature/PC_FEMALE_200014.swf", cacheMd5: "1172643827f112e92b9293781bb585d5" },
] as const;

export function findLegacyClassModel(
  classId: number,
  gender: ClassModelGender,
  variant: ClassModelVariant = "primary",
): LegacyClassModelReference | undefined {
  return LEGACY_CLASS_MODELS.find((model) =>
    model.classId === classId && model.gender === gender && model.variant === variant
  );
}
