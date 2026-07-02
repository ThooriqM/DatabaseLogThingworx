-- name: GetPercentSSNV2Verbose :many
WITH raw_lines AS (
    SELECT UNNEST(string_to_array(sqlc.arg(line_ids)::text, ','))::int AS raw_line_id
),
cleaned_lines AS (
    SELECT DISTINCT
        UNNEST(
            CASE
                WHEN raw_line_id = 1 THEN ARRAY[7,8]
                WHEN raw_line_id = 2 THEN ARRAY[9]
                WHEN raw_line_id = 3 THEN ARRAY[8]
                WHEN raw_line_id = 4 THEN ARRAY[8]
                WHEN raw_line_id = 5 THEN ARRAY[5,6,7,8,9]
            END 
        ) AS line_id
    FROM raw_lines
),
raw_waste_categories AS (
    SELECT TRIM(UNNEST(string_to_array(sqlc.arg(waste_category_types)::text, ',')))::VARCHAR AS raw_waste_categories
),
product_categories AS (
    SELECT DISTINCT
        CASE
            WHEN raw_waste_categories = 'potato' OR raw_waste_categories = 'Potato' THEN 'Lays'
            WHEN raw_waste_categories = 'cornmeal' OR raw_waste_categories = 'Cornmeal' THEN 'Cheetos'
            WHEN raw_waste_categories = 'pellet' OR raw_waste_categories = 'Pellet' THEN 'Tawan'
            WHEN raw_waste_categories = 'flake' OR raw_waste_categories = 'Flake' THEN 'STAX'
        END AS product_categories
    FROM raw_waste_categories
),
filtered_data AS (
    SELECT
		fs.product_code,
    	p.product_name,
    	f.flavor_name,
        fs.total_weight_kg,
        fs.total_case,
        fs.total_bag,
        pc.waste_category_type,
        CASE
            WHEN EXTRACT (HOUR FROM fs.end_time) <= 7 THEN 'C'
            WHEN EXTRACT (HOUR FROM fs.end_time) <= 15 THEN 'A'
            WHEN EXTRACT (HOUR FROM fs.end_time) <= 23 THEN 'B'
            ELSE 'C'
        END AS shift_8,
        CASE
            WHEN EXTRACT (HOUR FROM fs.end_time) <= 7 THEN 'Night'
            WHEN EXTRACT (HOUR FROM fs.end_time) <= 19 THEN 'Day'
            ELSE 'Night'
        END AS shift_12
    FROM mms.fg_scanner fs
        INNER JOIN mms.products p ON fs.product_code = p.product_code
        INNER JOIN mms.product_categories pc ON p.product_category_code = pc.product_category_code
    	INNER JOIN mms.flavors f ON p.flavor_code = f.flavor_code
    WHERE
        fs.end_time > sqlc.arg(from_time)::timestamp
        AND fs.end_time <= sqlc.arg(to_time)::timestamp
        AND (fs.packing_line_id IN (SELECT line_id FROM cleaned_lines))
        AND (UPPER(pc.product_category_name) IN (SELECT UPPER(product_categories) FROM product_categories))
),
derived AS (
	SELECT
		fd.product_code,
    	fd.product_name,
    	fd.flavor_name,
		SUM(fd.total_weight_kg) AS "SUM_totalWeight",
		SUM(fd.total_case) AS "SUM_totalCases",
		SUM(fd.total_bag) AS "SUM_totalBags"
	FROM filtered_data fd
	WHERE
		(sqlc.arg(shift_8)::text = '' OR fd.shift_8 = sqlc.arg(shift_8)::text) 
		AND (sqlc.arg(shift_12)::text = '' OR fd.shift_12 = sqlc.arg(shift_12)::text)
	GROUP BY
		1,2,3
),
bom_history AS (
    SELECT
        bh.bom_history_id,
        bh.product_code,
        ROW_NUMBER() OVER (PARTITION BY bh.product_code ORDER BY bh.start_valid_date DESC) AS rn
    FROM mms.bom_history bh
    WHERE
        bh.start_valid_date <= sqlc.arg(to_time)::timestamp
        AND COALESCE(bh.end_valid_date, '9999-12-31 23:59:59') >= sqlc.arg(to_time)::timestamp
		AND EXISTS (
			SELECT 1
			FROM derived d
			WHERE bh.product_code = d.product_code
		)
),
aim AS (
	SELECT
		bh.product_code,
		b.material_code,
		AVG(pmd.aim::NUMERIC) AS aim
	FROM bom_history bh
		INNER JOIN mms.bom AS b ON bh.bom_history_id = b.bom_history_id
		INNER JOIN mms.products AS p ON bh.product_code = p.product_code
		INNER JOIN mms.cut_types AS ct ON p.cut_type_code = ct.cut_type_code
		INNER JOIN digital_quality.parameter_master_details pmd ON b.material_code = pmd.material_number AND pmd.parameter_master_category_id IN (3,8,9,15) AND ct.cut_type_group = pmd.cut_type
    WHERE
		rn = 1
		AND pmd.is_active = TRUE
		AND pmd.units = '%'
   	GROUP BY 1,2
)
SELECT
	COALESCE(d.product_code, '') AS "productCode",
    COALESCE(d.product_name, '') AS "productName",
    COALESCE(d.flavor_name, '') AS "flavorName",
    COALESCE(SUM(a.aim * CASE WHEN a.aim IS NOT NULL THEN d."SUM_totalWeight" ELSE 0 END) / SUM(CASE WHEN a.aim IS NOT NULL THEN d."SUM_totalWeight" ELSE 0 END),0) AS aim,
    SUM(d."SUM_totalWeight") AS "SUM_totalWeight",
    SUM(d."SUM_totalCases") AS "SUM_totalCases",
    SUM(d."SUM_totalBags") AS "SUM_totalBags"
FROM derived d
	LEFT JOIN aim a ON d.product_code = a.product_code
GROUP BY GROUPING SETS (
	(d.product_code, d.product_name, d.flavor_name),
    (d.flavor_name),
    ()
)
ORDER BY d.flavor_name;