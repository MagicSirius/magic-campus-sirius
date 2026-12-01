-- Finalize the remaining untranslated NPC display name found by exact comparison
-- against the Luthebao source seed. Preserve all IDs and behavior fields.
UPDATE data.data_tbl_npc
SET name = 'Alma da Princesa Kamera'
WHERE id = 1580
  AND name = 'Linh Hồn Công Chúa Kamera';
