-- Persist awakening level and point totals in the progression row.
-- The previous adapter used CharacterRepository.Update(), whose split-table
-- update function intentionally does not write progression columns.
CREATE OR REPLACE FUNCTION player.upsert_character_awaken_progression(
    p_character_id bigint,
    p_awaken_level integer,
    p_awaken_points integer,
    p_awaken_points_used integer
)
RETURNS boolean
LANGUAGE sql
SET search_path TO ''
AS $function$
    WITH upd AS (
        UPDATE player.character_progression
        SET
            awaken_level = GREATEST(0, p_awaken_level),
            awaken_points = GREATEST(0, p_awaken_points),
            awaken_points_used = GREATEST(0, p_awaken_points_used)
        WHERE character_id = p_character_id
        RETURNING 1
    )
    SELECT EXISTS (SELECT 1 FROM upd);
$function$;

GRANT EXECUTE ON FUNCTION player.upsert_character_awaken_progression(bigint, integer, integer, integer) TO service_role;
