-- Repair base character attributes inflated by repeatedly applying equipment bonuses
-- directly to live cached Character objects. Preserve the original values for audit.
CREATE TABLE IF NOT EXISTS player.character_attribute_repair_audit (
    repair_id bigserial PRIMARY KEY,
    character_id bigint NOT NULL,
    before_strength integer NOT NULL,
    before_agility integer NOT NULL,
    before_stamina integer NOT NULL,
    before_intelligence integer NOT NULL,
    before_spirit integer NOT NULL,
    after_strength integer NOT NULL,
    after_agility integer NOT NULL,
    after_stamina integer NOT NULL,
    after_intelligence integer NOT NULL,
    after_spirit integer NOT NULL,
    repaired_at timestamptz NOT NULL DEFAULT now()
);

WITH expected AS (
    SELECT
        a.character_id,
        a.strength AS before_strength,
        a.agility AS before_agility,
        a.stamina AS before_stamina,
        a.intelligence AS before_intelligence,
        a.spirit AS before_spirit,
        (cl.att_strength::integer + p.level - 1) AS expected_strength,
        (cl.att_agility::integer + p.level - 1) AS expected_agility,
        (cl.att_stamina::integer + p.level - 1) AS expected_stamina,
        (cl.att_intelligence::integer + p.level - 1) AS expected_intelligence,
        (cl.att_energy::integer + p.level - 1) AS expected_spirit
    FROM player.character_attributes AS a
    JOIN player.characters AS c ON c.id = a.character_id
    JOIN player.character_progression AS p ON p.character_id = c.id
    JOIN data.data_tbl_class AS cl ON cl.id = c.class_id
),
repair_candidates AS (
    SELECT *,
        CASE WHEN before_strength > expected_strength + 500 THEN expected_strength ELSE before_strength END AS after_strength,
        CASE WHEN before_agility > expected_agility + 500 THEN expected_agility ELSE before_agility END AS after_agility,
        CASE WHEN before_stamina > expected_stamina + 500 THEN expected_stamina ELSE before_stamina END AS after_stamina,
        CASE WHEN before_intelligence > expected_intelligence + 500 THEN expected_intelligence ELSE before_intelligence END AS after_intelligence,
        CASE WHEN before_spirit > expected_spirit + 500 THEN expected_spirit ELSE before_spirit END AS after_spirit
    FROM expected
)
INSERT INTO player.character_attribute_repair_audit (
    character_id,
    before_strength, before_agility, before_stamina, before_intelligence, before_spirit,
    after_strength, after_agility, after_stamina, after_intelligence, after_spirit
)
SELECT
    character_id,
    before_strength, before_agility, before_stamina, before_intelligence, before_spirit,
    after_strength, after_agility, after_stamina, after_intelligence, after_spirit
FROM repair_candidates
WHERE before_strength <> after_strength
   OR before_agility <> after_agility
   OR before_stamina <> after_stamina
   OR before_intelligence <> after_intelligence
   OR before_spirit <> after_spirit;

WITH expected AS (
    SELECT
        a.character_id,
        (cl.att_strength::integer + p.level - 1) AS expected_strength,
        (cl.att_agility::integer + p.level - 1) AS expected_agility,
        (cl.att_stamina::integer + p.level - 1) AS expected_stamina,
        (cl.att_intelligence::integer + p.level - 1) AS expected_intelligence,
        (cl.att_energy::integer + p.level - 1) AS expected_spirit
    FROM player.character_attributes AS a
    JOIN player.characters AS c ON c.id = a.character_id
    JOIN player.character_progression AS p ON p.character_id = c.id
    JOIN data.data_tbl_class AS cl ON cl.id = c.class_id
)
UPDATE player.character_attributes AS a
SET
    strength = CASE WHEN a.strength > e.expected_strength + 500 THEN e.expected_strength ELSE a.strength END,
    agility = CASE WHEN a.agility > e.expected_agility + 500 THEN e.expected_agility ELSE a.agility END,
    stamina = CASE WHEN a.stamina > e.expected_stamina + 500 THEN e.expected_stamina ELSE a.stamina END,
    intelligence = CASE WHEN a.intelligence > e.expected_intelligence + 500 THEN e.expected_intelligence ELSE a.intelligence END,
    spirit = CASE WHEN a.spirit > e.expected_spirit + 500 THEN e.expected_spirit ELSE a.spirit END
FROM expected AS e
WHERE a.character_id = e.character_id
  AND (
      a.strength > e.expected_strength + 500
      OR a.agility > e.expected_agility + 500
      OR a.stamina > e.expected_stamina + 500
      OR a.intelligence > e.expected_intelligence + 500
      OR a.spirit > e.expected_spirit + 500
  );
