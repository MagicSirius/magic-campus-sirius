-- Correct the base attributes of the three special wing templates.
-- Values are taken from the official Vua Phap Thuat wing reference:
-- blue Angel, Demon and Bich Khong wings.
UPDATE data.data_tbl_equipt_template
SET
    main_prop1 = 11,       -- Speed
    main_prop_num1 = 450,
    main_prop2 = 1,        -- HP
    main_prop_num2 = 1650,
    prop1 = 6,             -- Physical defence
    prop_num1 = 3450,
    prop2 = 7,             -- Magic defence
    prop_num2 = 3450
WHERE id IN (1676, 1677, 1678)
  AND kind = 13;
