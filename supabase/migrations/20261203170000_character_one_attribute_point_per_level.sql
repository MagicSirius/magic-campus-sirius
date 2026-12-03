-- Five free points plus one automatic point in each of the five base attributes per level.
-- Restore each class baseline plus level growth, refund all previous free-point allocations,
-- and preserve aptitude evolution and all unrelated character progression.
CREATE TABLE IF NOT EXISTS player.character_attribute_reset_audit (
    character_id bigint PRIMARY KEY,
    character_name text NOT NULL,
    class_id integer NOT NULL,
    level integer NOT NULL,
    before_strength integer NOT NULL,
    before_agility integer NOT NULL,
    before_stamina integer NOT NULL,
    before_intelligence integer NOT NULL,
    before_spirit integer NOT NULL,
    before_apt_strength integer NOT NULL,
    before_apt_agility integer NOT NULL,
    before_apt_stamina integer NOT NULL,
    before_apt_intelligence integer NOT NULL,
    before_apt_energy integer NOT NULL,
    before_attr_points integer NOT NULL,
    before_max_attr_points integer NOT NULL,
    before_distributed_attr_points integer NOT NULL,
    after_strength integer NOT NULL,
    after_agility integer NOT NULL,
    after_stamina integer NOT NULL,
    after_intelligence integer NOT NULL,
    after_spirit integer NOT NULL,
    refunded_points integer NOT NULL,
    reset_at timestamptz NOT NULL DEFAULT now()
);

WITH source AS (
    SELECT
        c.id AS character_id,
        c.name AS character_name,
        c.class_id,
        p.level,
        a.strength, a.agility, a.stamina, a.intelligence, a.spirit,
        a.apt_strength, a.apt_agility, a.apt_stamina, a.apt_intelligence, a.apt_energy,
        a.attr_points, a.max_attr_points, a.distributed_attr_points,
        cl.att_strength::integer AS class_strength,
        cl.att_agility::integer AS class_agility,
        cl.att_stamina::integer AS class_stamina,
        cl.att_intelligence::integer AS class_intelligence,
        cl.att_energy::integer AS class_energy,
        GREATEST(p.level - 1, 0) AS level_growth,
        GREATEST(p.level - 1, 0) * 5 AS earned_points
    FROM player.characters c
    JOIN player.character_progression p ON p.character_id = c.id
    JOIN player.character_attributes a ON a.character_id = c.id
    JOIN data.data_tbl_class cl ON cl.id = c.class_id
),
captured AS (
    INSERT INTO player.character_attribute_reset_audit (
        character_id, character_name, class_id, level,
        before_strength, before_agility, before_stamina, before_intelligence, before_spirit,
        before_apt_strength, before_apt_agility, before_apt_stamina, before_apt_intelligence, before_apt_energy,
        before_attr_points, before_max_attr_points, before_distributed_attr_points,
        after_strength, after_agility, after_stamina, after_intelligence, after_spirit,
        refunded_points
    )
    SELECT
        character_id, character_name, class_id, level,
        strength, agility, stamina, intelligence, spirit,
        apt_strength, apt_agility, apt_stamina, apt_intelligence, apt_energy,
        attr_points, max_attr_points, distributed_attr_points,
        class_strength + level_growth, class_agility + level_growth,
        class_stamina + level_growth, class_intelligence + level_growth,
        class_energy + level_growth, earned_points
    FROM source
    ON CONFLICT (character_id) DO NOTHING
    RETURNING character_id
)
UPDATE player.character_attributes a
SET
    strength = s.class_strength + s.level_growth,
    agility = s.class_agility + s.level_growth,
    stamina = s.class_stamina + s.level_growth,
    intelligence = s.class_intelligence + s.level_growth,
    spirit = s.class_energy + s.level_growth,
    apt_strength = 0,
    apt_agility = 0,
    apt_stamina = 0,
    apt_intelligence = 0,
    apt_energy = 0,
    attr_points = s.earned_points,
    max_attr_points = s.earned_points,
    distributed_attr_points = 0
FROM source s
JOIN captured c ON c.character_id = s.character_id
WHERE a.character_id = s.character_id;
