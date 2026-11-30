-- Historical migration already applied to the Sirius production database.
-- The original migration file was omitted from the repository after deployment.
-- Its effects (creation of data.skill_translations_pt_br and related grants)
-- are already present in the production schema. This compatibility stub keeps
-- the local migration ledger aligned without re-running or changing data.
DO $$
BEGIN
  IF to_regclass('data.skill_translations_pt_br') IS NULL THEN
    RAISE EXCEPTION 'Expected previously-applied skill translation table is missing';
  END IF;
END $$;
