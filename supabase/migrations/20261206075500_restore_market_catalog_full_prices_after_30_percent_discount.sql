-- Restore the reference prices shown in the Sirius market catalog.
-- The supplied catalog screenshots show prices after a 30% reduction.
-- Divide the displayed discounted values by 0.70 (multiply by 10/7).
-- The Hot/Promo/Discount/New/Limit views are status-based views over these
-- same nine catalog shops; shop 41 is only the cart and is intentionally excluded.
-- Preserve zero prices and sentinel values (999999 and above).

UPDATE data.data_tbl_shop_slot
SET
  gold = CASE
    WHEN gold > 0 AND gold < 999999 THEN round(gold * 10 / 7)
    ELSE gold
  END,
  money = CASE
    WHEN money > 0 AND money < 999999 THEN round(money * 10 / 7)
    ELSE money
  END,
  point = CASE
    WHEN point > 0 AND point < 999999 THEN round(point * 10 / 7)
    ELSE point
  END,
  p_num1 = CASE
    WHEN p_num1 > 0 AND p_num1 < 999999 THEN round(p_num1 * 10 / 7)
    ELSE p_num1
  END,
  p_num2 = CASE
    WHEN p_num2 > 0 AND p_num2 < 999999 THEN round(p_num2 * 10 / 7)
    ELSE p_num2
  END
WHERE sid IN (35, 36, 65, 66, 67, 70, 81, 88, 89);
