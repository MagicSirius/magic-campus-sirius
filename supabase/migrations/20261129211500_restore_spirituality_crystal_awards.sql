-- Restore deterministic Spirituality crystal rewards from the verified item descriptions.
-- Award type 35 grants a game currency; currency ID 241 is Spirituality.
WITH source_rows(item_id, award_id, award_type, reward_count, rate, quality, pre_name_type, payload, ordinal) AS (
    VALUES
        (2336::numeric, 241::numeric, 35::numeric, 400000::numeric, 100::numeric, 0::numeric, 0::numeric, '{}'::jsonb, 1),
        (2992::numeric, 241::numeric, 35::numeric, 20000::numeric, 100::numeric, 0::numeric, 0::numeric, '{}'::jsonb, 2),
        (2993::numeric, 241::numeric, 35::numeric, 50000::numeric, 100::numeric, 0::numeric, 0::numeric, '{}'::jsonb, 3),
        (2994::numeric, 241::numeric, 35::numeric, 100000::numeric, 100::numeric, 0::numeric, 0::numeric, '{}'::jsonb, 4)
),
base AS (
    SELECT COALESCE(MAX(id), 0) AS max_id
    FROM data.data_tbl_item_award
)
INSERT INTO data.data_tbl_item_award
    (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
SELECT
    base.max_id + source_rows.ordinal,
    source_rows.item_id,
    source_rows.award_id,
    source_rows.award_type,
    source_rows.reward_count,
    source_rows.rate,
    source_rows.quality,
    source_rows.pre_name_type,
    source_rows.payload
FROM source_rows
CROSS JOIN base
WHERE NOT EXISTS (
    SELECT 1
    FROM data.data_tbl_item_award existing
    WHERE existing.item_id = source_rows.item_id
      AND existing.award_id = source_rows.award_id
      AND existing.type = source_rows.award_type
);
