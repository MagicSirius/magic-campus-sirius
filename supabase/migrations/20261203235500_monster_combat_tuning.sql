-- Runtime multipliers for public-map creatures and bosses.
-- Defaults are neutral: existing combat balance remains unchanged.
INSERT INTO public.game_tuning (key, value, category, description) VALUES
    ('monster_hp_multiplier', '1.0'::jsonb, 'combat', 'Multiplicador de HP dos monstros comuns'),
    ('monster_attack_multiplier', '1.0'::jsonb, 'combat', 'Multiplicador de ataque físico e mágico dos monstros'),
    ('monster_defense_multiplier', '1.0'::jsonb, 'combat', 'Multiplicador de defesa física dos monstros'),
    ('monster_magic_defense_multiplier', '1.0'::jsonb, 'combat', 'Multiplicador de defesa mágica dos monstros'),
    ('monster_boss_multiplier', '1.0'::jsonb, 'combat', 'Multiplicador adicional aplicado somente a chefes')
ON CONFLICT (key) DO NOTHING;
