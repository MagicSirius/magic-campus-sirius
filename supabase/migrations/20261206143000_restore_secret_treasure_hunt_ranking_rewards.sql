-- Restore the original MC.Lezi Secret Treasure Hunt leaderboard prizes.
-- Source: official 2015-06-03 announcement, mc.lezi.com/info.php?id=109944.
-- Both weekly-score and fastest-round leaderboards use the same rank-tier reward table.
--
-- Verified current Sirius item-template crosswalk:
--   4979 = Đá Khế Ước (Contract Stone)
--   4913 = Hỗn Độn Ma Tinh (Chaos Magic Crystal)
--   4841 = Bụi Vô Hạn (Infinite Dust)
--   4758 = Pha Lê Thần Giới (Divine Realm Crystal)
--   currency 227 = realSoulCrystal / Kết Tinh Thần Dụ
--
-- The award picker grants payload.guaranteed=true rows together, so each listed
-- reward is deterministic and no reward is selected from a weighted pool.
-- This migration configures package contents only; leaderboard scoring,
-- weekly settlement, eligibility, and claim delivery remain separate systems.

INSERT INTO data.data_tbl_item_award
    (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES
    (5290001, 5290, 227, 35, 200, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5290002, 5290, 4979, 29, 35, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5290003, 5290, 4913, 29, 35, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5290004, 5290, 4841, 29, 35, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5290005, 5290, 4758, 29, 5, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5291001, 5291, 227, 35, 200, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5291002, 5291, 4979, 29, 30, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5291003, 5291, 4913, 29, 30, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5291004, 5291, 4841, 29, 30, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5291005, 5291, 4758, 29, 3, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5292001, 5292, 227, 35, 100, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5292002, 5292, 4979, 29, 25, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5292003, 5292, 4913, 29, 25, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5292004, 5292, 4841, 29, 25, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5292005, 5292, 4758, 29, 2, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5293001, 5293, 227, 35, 100, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5293002, 5293, 4979, 29, 20, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5293003, 5293, 4913, 29, 20, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5293004, 5293, 4841, 29, 20, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5294001, 5294, 227, 35, 200, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5294002, 5294, 4979, 29, 35, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5294003, 5294, 4913, 29, 35, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5294004, 5294, 4841, 29, 35, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5294005, 5294, 4758, 29, 5, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5295001, 5295, 227, 35, 200, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5295002, 5295, 4979, 29, 30, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5295003, 5295, 4913, 29, 30, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5295004, 5295, 4841, 29, 30, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5295005, 5295, 4758, 29, 3, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5296001, 5296, 227, 35, 100, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5296002, 5296, 4979, 29, 25, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5296003, 5296, 4913, 29, 25, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5296004, 5296, 4841, 29, 25, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5296005, 5296, 4758, 29, 2, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5297001, 5297, 227, 35, 100, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5297002, 5297, 4979, 29, 20, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5297003, 5297, 4913, 29, 20, 100, 0, 0, '{"guaranteed": true}'::jsonb),
    (5297004, 5297, 4841, 29, 20, 100, 0, 0, '{"guaranteed": true}'::jsonb)
ON CONFLICT (id) DO NOTHING;
