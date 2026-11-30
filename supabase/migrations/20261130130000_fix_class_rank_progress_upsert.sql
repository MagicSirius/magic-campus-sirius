-- Ensure class-rank progress exists even for characters whose progression
-- row was not created by the current character-creation path.
CREATE OR REPLACE FUNCTION player.upsert_character_class_progress(
    p_character_id bigint,
    p_class_rank smallint,
    p_quest_n integer
)
RETURNS boolean
LANGUAGE sql
SET search_path TO ''
AS $function$
    INSERT INTO "player"."character_progression" (character_id, class_rank, quest_n)
    VALUES (p_character_id, p_class_rank, p_quest_n)
    ON CONFLICT (character_id) DO UPDATE
       SET class_rank = EXCLUDED.class_rank,
           quest_n = EXCLUDED.quest_n
    RETURNING true;
$function$;

REVOKE EXECUTE ON FUNCTION player.upsert_character_class_progress(bigint, smallint, integer)
    FROM public, anon, authenticated;
GRANT EXECUTE ON FUNCTION player.upsert_character_class_progress(bigint, smallint, integer)
    TO service_role;
