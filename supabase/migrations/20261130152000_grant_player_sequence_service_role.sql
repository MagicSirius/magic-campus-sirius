-- Ensure backend-generated IDs continue working for every player table.
-- Most sequences already grant service_role access; this also covers sequences
-- introduced by newer tables such as character_quest_loops and marriage_audit_log.
grant usage, select, update on all sequences in schema player to service_role;
