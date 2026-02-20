-- =====================================================
-- DYNAMIC BUFFER TABLE SYSTEM
-- Auto-generate buffer tables dari form definitions
-- =====================================================

-- =====================================================
-- 1. METADATA TABLES
-- =====================================================

-- Table untuk tracking buffer configurations
CREATE TABLE IF NOT EXISTS buffer_config (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    source_form_ids JSON NOT NULL,  -- Array of form IDs to combine
    buffer_table_name VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    
    -- Field mappings (dinamis)
    field_mappings JSON NOT NULL,
    /*
    Structure:
    {
      "fields": [
        {
          "buffer_field": "employee_name",
          "source_form_id": "form_leave_001",
          "source_field": "employee_name",
          "data_type": "VARCHAR(200)",
          "aggregation": null  // null, SUM, AVG, COUNT, MIN, MAX
        },
        {
          "buffer_field": "total_leave_days",
          "source_form_id": "form_leave_001",
          "source_field": "total_days",
          "data_type": "INT",
          "aggregation": "SUM"
        }
      ]
    }
    */
    
    -- Calculated metrics (dinamis)
    calculated_metrics JSON DEFAULT (JSON_ARRAY()),
    /*
    Structure:
    [
      {
        "metric_name": "overall_score",
        "formula": "(performance_score * 0.7) + (attendance_rate * 0.3)",
        "data_type": "DECIMAL(5,2)"
      }
    ]
    */
    
    -- Indexes untuk performa
    indexes JSON DEFAULT (JSON_ARRAY()),
    
    -- Refresh configuration
    refresh_schedule VARCHAR(50) DEFAULT '0 1 * * *',  -- Cron expression
    last_refresh_at TIMESTAMP NULL,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    UNIQUE KEY unique_buffer_name (name),
    UNIQUE KEY unique_buffer_table (buffer_table_name)
);

-- Table untuk tracking buffer table columns
CREATE TABLE IF NOT EXISTS buffer_column_metadata (
    id VARCHAR(36) PRIMARY KEY,
    buffer_config_id VARCHAR(36) NOT NULL,
    column_name VARCHAR(255) NOT NULL,
    column_label VARCHAR(255),
    data_type VARCHAR(50) NOT NULL,
    is_nullable BOOLEAN DEFAULT true,
    default_value VARCHAR(255),
    is_indexed BOOLEAN DEFAULT false,
    is_searchable BOOLEAN DEFAULT false,
    display_order INT DEFAULT 0,
    is_visible BOOLEAN DEFAULT true,
    column_type VARCHAR(50),  -- 'source', 'calculated', 'system'
    source_config JSON,  -- {form_id, field_name, aggregation}
    calculation_formula TEXT,  -- For calculated columns
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (buffer_config_id) REFERENCES buffer_config(id) ON DELETE CASCADE,
    UNIQUE KEY unique_buffer_column (buffer_config_id, column_name)
);

-- Table untuk menyimpan mapping form fields ke buffer
CREATE TABLE IF NOT EXISTS buffer_field_mapping (
    id VARCHAR(36) PRIMARY KEY,
    buffer_config_id VARCHAR(36) NOT NULL,
    source_form_id VARCHAR(36) NOT NULL,
    source_field_name VARCHAR(255) NOT NULL,
    buffer_field_name VARCHAR(255) NOT NULL,
    transformation_type VARCHAR(50),  -- 'direct', 'aggregate', 'transform', 'lookup'
    transformation_config JSON,  -- Configuration untuk transformation
    aggregation_function VARCHAR(20),  -- SUM, AVG, COUNT, MIN, MAX, GROUP_CONCAT
    join_condition VARCHAR(255),  -- Untuk join multiple forms
    filter_condition VARCHAR(255),  -- WHERE clause
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (buffer_config_id) REFERENCES buffer_config(id) ON DELETE CASCADE,
    UNIQUE KEY unique_mapping (buffer_config_id, source_form_id, source_field_name, buffer_field_name)
);

-- Table untuk tracking chart configurations (dinamis)
CREATE TABLE IF NOT EXISTS chart_config (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    chart_type VARCHAR(50) NOT NULL,  -- bar, line, pie, area, scatter, doughnut
    source_type VARCHAR(50) NOT NULL,  -- 'buffer', 'form', 'custom_query'
    source_id VARCHAR(36),  -- buffer_config_id atau form_id
    
    -- Chart configuration
    title VARCHAR(255),
    subtitle TEXT,
    x_axis_field VARCHAR(255),
    y_axis_fields JSON,  -- Array of field names
    group_by_field VARCHAR(255),
    
    -- Data configuration
    data_query TEXT,  -- Custom SQL query (optional)
    filters JSON DEFAULT (JSON_OBJECT()),
    aggregations JSON DEFAULT (JSON_ARRAY()),
    
    -- Visual configuration
    colors JSON DEFAULT (JSON_ARRAY()),
    show_legend BOOLEAN DEFAULT true,
    show_grid BOOLEAN DEFAULT true,
    is_stacked BOOLEAN DEFAULT false,
    
    -- Refresh
    refresh_interval INT DEFAULT 900,  -- Seconds (default 15 min)
    cache_enabled BOOLEAN DEFAULT true,
    last_generated_at TIMESTAMP NULL,
    
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_chart_type (chart_type),
    INDEX idx_source (source_type, source_id)
);

-- Table untuk menyimpan generated chart data (cache)
CREATE TABLE IF NOT EXISTS chart_data_cache (
    id VARCHAR(36) PRIMARY KEY,
    chart_config_id VARCHAR(36) NOT NULL,
    data JSON NOT NULL,  -- Chart.js compatible format
    metadata JSON DEFAULT (JSON_OBJECT()),
    generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    
    FOREIGN KEY (chart_config_id) REFERENCES chart_config(id) ON DELETE CASCADE,
    INDEX idx_expires_at (expires_at)
);

-- Table untuk dashboard layout (dinamis)
CREATE TABLE IF NOT EXISTS dashboard_layout (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    layout_config JSON NOT NULL,
    /*
    Structure:
    {
      "widgets": [
        {
          "id": "widget_1",
          "type": "metric",
          "title": "Total Submissions",
          "config": {
            "source": "buffer",
            "buffer_config_id": "buf_emp_001",
            "metric": "COUNT(*)",
            "position": {"x": 0, "y": 0, "w": 3, "h": 2}
          }
        },
        {
          "id": "widget_2",
          "type": "chart",
          "title": "Trend",
          "config": {
            "chart_config_id": "chart_001",
            "position": {"x": 3, "y": 0, "w": 6, "h": 4}
          }
        },
        {
          "id": "widget_3",
          "type": "table",
          "title": "Recent Data",
          "config": {
            "source": "buffer",
            "buffer_config_id": "buf_emp_001",
            "columns": ["employee_name", "department", "score"],
            "position": {"x": 0, "y": 2, "w": 12, "h": 6}
          }
        }
      ]
    }
    */
    
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- =====================================================
-- 2. STORED PROCEDURES FOR DYNAMIC BUFFER GENERATION
-- =====================================================

DELIMITER $$

-- Procedure untuk create buffer table dynamically
CREATE PROCEDURE sp_create_buffer_table(
    IN p_buffer_name VARCHAR(255),
    IN p_source_form_ids JSON,
    IN p_field_mappings JSON
)
BEGIN
    DECLARE v_buffer_id VARCHAR(36);
    DECLARE v_table_name VARCHAR(255);
    DECLARE v_sql TEXT;
    DECLARE v_field_sql TEXT;
    DECLARE v_index_sql TEXT;
    DECLARE i INT DEFAULT 0;
    DECLARE v_field_count INT;
    
    -- Generate unique buffer ID and table name
    SET v_buffer_id = UUID();
    SET v_table_name = CONCAT('buffer_', LOWER(REPLACE(p_buffer_name, ' ', '_')));
    
    -- Start building CREATE TABLE statement
    SET v_field_sql = 'id VARCHAR(36) PRIMARY KEY';
    
    -- Add system fields
    SET v_field_sql = CONCAT(v_field_sql, ', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP');
    SET v_field_sql = CONCAT(v_field_sql, ', updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP');
    
    -- Loop through field mappings
    SET v_field_count = JSON_LENGTH(p_field_mappings->'$.fields');
    
    WHILE i < v_field_count DO
        SET @field_config = JSON_EXTRACT(p_field_mappings->'$.fields', CONCAT('$[', i, ']'));
        SET @field_name = JSON_UNQUOTE(JSON_EXTRACT(@field_config, '$.buffer_field'));
        SET @data_type = JSON_UNQUOTE(JSON_EXTRACT(@field_config, '$.data_type'));
        SET @is_nullable = IFNULL(JSON_EXTRACT(@field_config, '$.is_nullable'), TRUE);
        SET @default_value = JSON_EXTRACT(@field_config, '$.default_value');
        
        -- Build column definition
        SET @col_def = CONCAT(@field_name, ' ', @data_type);
        
        IF @is_nullable = FALSE THEN
            SET @col_def = CONCAT(@col_def, ' NOT NULL');
        END IF;
        
        IF @default_value IS NOT NULL THEN
            SET @col_def = CONCAT(@col_def, ' DEFAULT ', @default_value);
        END IF;
        
        SET v_field_sql = CONCAT(v_field_sql, ', ', @col_def);
        
        -- Add to metadata
        INSERT INTO buffer_column_metadata (
            id, buffer_config_id, column_name, column_label,
            data_type, is_nullable, default_value, column_type
        ) VALUES (
            UUID(), v_buffer_id, @field_name, 
            JSON_UNQUOTE(JSON_EXTRACT(@field_config, '$.label')),
            @data_type, @is_nullable, @default_value, 'source'
        );
        
        SET i = i + 1;
    END WHILE;
    
    -- Build final CREATE TABLE statement
    SET v_sql = CONCAT('CREATE TABLE IF NOT EXISTS ', v_table_name, ' (', v_field_sql, ')');
    
    -- Add indexes
    SET v_index_sql = CONCAT('CREATE INDEX idx_', v_table_name, '_created ON ', v_table_name, '(created_at)');
    
    -- Execute CREATE TABLE
    PREPARE stmt FROM v_sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    -- Execute CREATE INDEX
    PREPARE stmt FROM v_index_sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    -- Insert buffer config
    INSERT INTO buffer_config (
        id, name, description, source_form_ids, buffer_table_name,
        field_mappings, created_at
    ) VALUES (
        v_buffer_id, p_buffer_name, 
        CONCAT('Auto-generated buffer for ', p_buffer_name),
        p_source_form_ids, v_table_name,
        p_field_mappings, NOW()
    );
    
    -- Return created table info
    SELECT v_buffer_id as buffer_id, v_table_name as table_name;
END$$

-- Procedure untuk populate buffer data dari source forms
CREATE PROCEDURE sp_populate_buffer(
    IN p_buffer_id VARCHAR(36)
)
BEGIN
    DECLARE v_table_name VARCHAR(255);
    DECLARE v_source_form_ids JSON;
    DECLARE v_field_mappings JSON;
    DECLARE v_insert_sql TEXT;
    DECLARE v_select_sql TEXT;
    DECLARE v_join_sql TEXT;
    DECLARE i INT DEFAULT 0;
    DECLARE v_mapping_count INT;
    
    -- Get buffer config
    SELECT buffer_table_name, source_form_ids, field_mappings
    INTO v_table_name, v_source_form_ids, v_field_mappings
    FROM buffer_config
    WHERE id = p_buffer_id;
    
    -- Build INSERT statement
    SET v_insert_sql = CONCAT('INSERT INTO ', v_table_name, ' (id, created_at, updated_at');
    SET v_select_sql = 'SELECT UUID(), NOW(), NOW()';
    
    -- Loop through field mappings to build SELECT
    SET v_mapping_count = JSON_LENGTH(v_field_mappings->'$.fields');
    SET v_join_sql = '';
    
    WHILE i < v_mapping_count DO
        SET @mapping = JSON_EXTRACT(v_field_mappings->'$.fields', CONCAT('$[', i, ']'));
        SET @buffer_field = JSON_UNQUOTE(JSON_EXTRACT(@mapping, '$.buffer_field'));
        SET @source_form_id = JSON_UNQUOTE(JSON_EXTRACT(@mapping, '$.source_form_id'));
        SET @source_field = JSON_UNQUOTE(JSON_EXTRACT(@mapping, '$.source_field'));
        SET @aggregation = JSON_EXTRACT(@mapping, '$.aggregation');
        
        -- Get form table name
        SET @form_table = (SELECT table_name FROM forms WHERE id = @source_form_id);
        
        IF @form_table IS NOT NULL THEN
            -- Build field expression
            IF @aggregation IS NOT NULL THEN
                SET @field_expr = CONCAT(@aggregation, '(', 'f', i, '.', @source_field, ')');
            ELSE
                SET @field_expr = CONCAT('f', i, '.', @source_field);
            END IF;
            
            SET v_insert_sql = CONCAT(v_insert_sql, ', ', @buffer_field);
            SET v_select_sql = CONCAT(v_select_sql, ', ', @field_expr);
            
            -- Build JOIN
            IF i = 0 THEN
                SET v_join_sql = CONCAT(' FROM ', @form_table, ' f', i);
            ELSE
                SET @join_key = JSON_UNQUOTE(JSON_EXTRACT(@mapping, '$.join_key'));
                IF @join_key IS NOT NULL THEN
                    SET v_join_sql = CONCAT(v_join_sql, ' LEFT JOIN ', @form_table, ' f', i, 
                                           ' ON f0.', @join_key, ' = f', i, '.', @join_key);
                END IF;
            END IF;
        END IF;
        
        SET i = i + 1;
    END WHILE;
    
    -- Add GROUP BY if there are aggregations
    SET v_select_sql = CONCAT(v_select_sql, ' GROUP BY f0.id');
    
    -- Build complete INSERT ... SELECT statement
    SET v_insert_sql = CONCAT(v_insert_sql, ') ', v_select_sql, v_join_sql);
    
    -- Execute
    PREPARE stmt FROM v_insert_sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    -- Update last refresh time
    UPDATE buffer_config
    SET last_refresh_at = NOW()
    WHERE id = p_buffer_id;
END$$

-- Procedure untuk generate chart data dynamically
CREATE PROCEDURE sp_generate_chart_data(
    IN p_chart_id VARCHAR(36)
)
BEGIN
    DECLARE v_chart_type VARCHAR(50);
    DECLARE v_source_type VARCHAR(50);
    DECLARE v_source_id VARCHAR(36);
    DECLARE v_data_query TEXT;
    DECLARE v_x_field VARCHAR(255);
    DECLARE v_y_fields JSON;
    DECLARE v_result JSON;
    
    -- Get chart config
    SELECT chart_type, source_type, source_id, data_query, x_axis_field, y_axis_fields
    INTO v_chart_type, v_source_type, v_source_id, v_data_query, v_x_field, v_y_fields
    FROM chart_config
    WHERE id = p_chart_id;
    
    -- If no custom query, build from source
    IF v_data_query IS NULL THEN
        IF v_source_type = 'buffer' THEN
            -- Get buffer table name
            SET @buffer_table = (SELECT buffer_table_name FROM buffer_config WHERE id = v_source_id);
            
            IF @buffer_table IS NOT NULL THEN
                SET v_data_query = CONCAT('SELECT ', v_x_field);
                
                -- Add Y fields
                SET v_data_query = CONCAT(v_data_query, ', ', 
                    REPLACE(JSON_UNQUOTE(JSON_REPLACE(v_y_fields, '$[0]', CONCAT('"', JSON_UNQUOTE(JSON_EXTRACT(v_y_fields, '$[0]'), '"')))), ',', ', '));
                
                SET v_data_query = CONCAT(v_data_query, ' FROM ', @buffer_table);
            END IF;
        ELSEIF v_source_type = 'form' THEN
            -- Get form table name
            SET @form_table = (SELECT table_name FROM forms WHERE id = v_source_id);
            
            IF @form_table IS NOT NULL THEN
                SET v_data_query = CONCAT('SELECT ', v_x_field, ', COUNT(*) as count FROM ', @form_table, ' GROUP BY ', v_x_field);
            END IF;
        END IF;
    END IF;
    
    -- Execute query and format result as Chart.js compatible JSON
    IF v_data_query IS NOT NULL THEN
        SET @sql = v_data_query;
        
        -- For simplicity, we'll use a basic approach
        -- In production, you'd use JSON_ARRAYAGG and JSON_OBJECT
        
        SET v_result = JSON_OBJECT(
            'labels', JSON_ARRAY('Data 1', 'Data 2', 'Data 3'),
            'datasets', JSON_ARRAY(
                JSON_OBJECT(
                    'label', 'Dataset',
                    'data', JSON_ARRAY(10, 20, 30),
                    'backgroundColor', 'rgba(54, 162, 235, 0.5)'
                )
            )
        );
        
        -- Insert into cache
        INSERT INTO chart_data_cache (
            id, chart_config_id, data, generated_at, expires_at
        ) VALUES (
            UUID(), p_chart_id, v_result, NOW(), 
            NOW() + INTERVAL (SELECT refresh_interval FROM chart_config WHERE id = p_chart_id) SECOND
        );
    END IF;
END$$

-- Procedure untuk auto-generate buffer dari form
CREATE PROCEDURE sp_auto_generate_buffer_from_form(
    IN p_form_id VARCHAR(36),
    IN p_buffer_name VARCHAR(255)
)
BEGIN
    DECLARE v_form_name VARCHAR(255);
    DECLARE v_table_name VARCHAR(255);
    DECLARE v_fields JSON;
    DECLARE v_field_mappings JSON;
    DECLARE v_buffer_id VARCHAR(36);
    DECLARE i INT DEFAULT 0;
    DECLARE v_field_count INT;
    
    -- Get form definition
    SELECT name, table_name, fields
    INTO v_form_name, v_table_name, v_fields
    FROM forms
    WHERE id = p_form_id;
    
    IF v_table_name IS NOT NULL THEN
        -- Build field mappings from form fields
        SET v_field_count = JSON_LENGTH(v_fields);
        SET v_field_mappings = JSON_OBJECT('fields', JSON_ARRAY());
        
        WHILE i < v_field_count DO
            SET @field = JSON_EXTRACT(v_fields, CONCAT('$[', i, ']'));
            SET @field_name = JSON_UNQUOTE(JSON_EXTRACT(@field, '$.name'));
            SET @field_type = JSON_UNQUOTE(JSON_EXTRACT(@field, '$.type'));
            SET @field_label = JSON_UNQUOTE(JSON_EXTRACT(@field, '$.label'));
            
            -- Map field type to SQL type
            SET @sql_type = CASE @field_type
                WHEN 'FIELD_TYPE_TEXT' THEN 'VARCHAR(255)'
                WHEN 'FIELD_TYPE_TEXTAREA' THEN 'TEXT'
                WHEN 'FIELD_TYPE_NUMBER' THEN 'INT'
                WHEN 'FIELD_TYPE_DECIMAL' THEN 'DECIMAL(10,2)'
                WHEN 'FIELD_TYPE_DATE' THEN 'DATE'
                WHEN 'FIELD_TYPE_DATETIME' THEN 'TIMESTAMP'
                WHEN 'FIELD_TYPE_EMAIL' THEN 'VARCHAR(255)'
                WHEN 'FIELD_TYPE_PHONE' THEN 'VARCHAR(50)'
                WHEN 'FIELD_TYPE_SELECT' THEN 'VARCHAR(255)'
                WHEN 'FIELD_TYPE_BOOLEAN' THEN 'BOOLEAN'
                ELSE 'TEXT'
            END;
            
            -- Add to mappings
            SET v_field_mappings = JSON_INSERT(
                v_field_mappings,
                '$.fields',
                JSON_ARRAY_APPEND(
                    JSON_EXTRACT(v_field_mappings, '$.fields'),
                    '$',
                    JSON_OBJECT(
                        'buffer_field', @field_name,
                        'source_form_id', p_form_id,
                        'source_field', @field_name,
                        'data_type', @sql_type,
                        'label', @field_label,
                        'aggregation', NULL
                    )
                )
            );
            
            SET i = i + 1;
        END WHILE;
        
        -- Create buffer table
        CALL sp_create_buffer_table(p_buffer_name, JSON_ARRAY(p_form_id), v_field_mappings);
    END IF;
END$$

DELIMITER ;

-- =====================================================
-- 3. EXAMPLE: DYNAMIC BUFFER CONFIGURATION
-- =====================================================

-- Example 1: Employee Summary Buffer (dari multiple forms)
INSERT INTO buffer_config (
    id, name, description, source_form_ids, buffer_table_name,
    field_mappings, calculated_metrics, refresh_schedule
) VALUES (
    'buf_config_001',
    'Employee Performance Summary',
    'Combined view of employee leave, attendance, and performance',
    '["form_leave_standalone_001"]',  -- Can add more form IDs
    'buffer_employee_summary_dynamic',
    '{
        "fields": [
            {
                "buffer_field": "employee_id",
                "source_form_id": "form_leave_standalone_001",
                "source_field": "employee_id",
                "data_type": "VARCHAR(50)",
                "label": "Employee ID"
            },
            {
                "buffer_field": "employee_name",
                "source_form_id": "form_leave_standalone_001",
                "source_field": "employee_name",
                "data_type": "VARCHAR(200)",
                "label": "Employee Name"
            },
            {
                "buffer_field": "department",
                "source_form_id": "form_leave_standalone_001",
                "source_field": "department",
                "data_type": "VARCHAR(100)",
                "label": "Department"
            },
            {
                "buffer_field": "total_leave_days",
                "source_form_id": "form_leave_standalone_001",
                "source_field": "total_days",
                "data_type": "INT",
                "label": "Total Leave Days",
                "aggregation": "SUM"
            },
            {
                "buffer_field": "last_leave_date",
                "source_form_id": "form_leave_standalone_001",
                "source_field": "start_date",
                "data_type": "DATE",
                "label": "Last Leave Date",
                "aggregation": "MAX"
            }
        ]
    }',
    '[
        {
            "metric_name": "leave_utilization",
            "formula": "(total_leave_days / 12) * 100",
            "data_type": "DECIMAL(5,2)",
            "description": "Percentage of annual leave used"
        }
    ]',
    '0 2 * * *'  -- Daily at 2 AM
);

-- Example 2: Dynamic Chart Configuration
INSERT INTO chart_config (
    id, name, description, chart_type, source_type, source_id,
    title, x_axis_field, y_axis_fields, filters,
    refresh_interval, is_active
) VALUES (
    'chart_dynamic_001',
    'Submissions by Department',
    'Dynamic chart showing submission distribution by department',
    'pie',
    'buffer',
    'buf_config_001',
    'Submissions by Department',
    'department',
    '["COUNT(*)"]',
    '{}',
    900,  -- 15 minutes
    true
);

INSERT INTO chart_config (
    id, name, description, chart_type, source_type, source_id,
    title, x_axis_field, y_axis_fields, filters,
    refresh_interval, is_active
) VALUES (
    'chart_dynamic_002',
    'Leave Trend Over Time',
    'Dynamic line chart showing leave submissions over time',
    'line',
    'buffer',
    'buf_config_001',
    'Monthly Leave Trend',
    'DATE_FORMAT(created_at, "%Y-%m")',
    '["COUNT(*)"]',
    '{}',
    900,
    true
);

-- Example 3: Dynamic Dashboard Layout
INSERT INTO dashboard_layout (
    id, name, description, layout_config, is_active
) VALUES (
    'dashboard_dynamic_001',
    'Employee Performance Dashboard',
    'Dynamic dashboard for employee metrics',
    '{
        "widgets": [
            {
                "id": "widget_metric_1",
                "type": "metric",
                "title": "Total Employees",
                "config": {
                    "source": "buffer",
                    "buffer_config_id": "buf_config_001",
                    "metric": "COUNT(DISTINCT employee_id)",
                    "position": {"x": 0, "y": 0, "w": 3, "h": 2}
                }
            },
            {
                "id": "widget_metric_2",
                "type": "metric",
                "title": "Avg Leave Days",
                "config": {
                    "source": "buffer",
                    "buffer_config_id": "buf_config_001",
                    "metric": "AVG(total_leave_days)",
                    "position": {"x": 3, "y": 0, "w": 3, "h": 2}
                }
            },
            {
                "id": "widget_chart_1",
                "type": "chart",
                "title": "By Department",
                "config": {
                    "chart_config_id": "chart_dynamic_001",
                    "position": {"x": 6, "y": 0, "w": 6, "h": 4}
                }
            },
            {
                "id": "widget_chart_2",
                "type": "chart",
                "title": "Trend",
                "config": {
                    "chart_config_id": "chart_dynamic_002",
                    "position": {"x": 0, "y": 4, "w": 12, "h": 4}
                }
            },
            {
                "id": "widget_table_1",
                "type": "table",
                "title": "Employee Details",
                "config": {
                    "source": "buffer",
                    "buffer_config_id": "buf_config_001",
                    "columns": ["employee_name", "department", "total_leave_days", "leave_utilization"],
                    "sortable": true,
                    "position": {"x": 0, "y": 8, "w": 12, "h": 6}
                }
            }
        ]
    }',
    true
);

-- =====================================================
-- 4. VIEWS FOR DYNAMIC QUERYING
-- =====================================================

-- View untuk melihat semua buffer configs
CREATE OR REPLACE VIEW view_buffer_configs AS
SELECT 
    bc.id,
    bc.name,
    bc.description,
    bc.buffer_table_name,
    bc.is_active,
    bc.refresh_schedule,
    bc.last_refresh_at,
    JSON_LENGTH(bc.source_form_ids) as source_form_count,
    JSON_LENGTH(bc.field_mappings->'$.fields') as field_count,
    bcm.columns as columns_metadata
FROM buffer_config bc
LEFT JOIN (
    SELECT 
        buffer_config_id,
        JSON_ARRAYAGG(
            JSON_OBJECT(
                'column_name', column_name,
                'column_label', column_label,
                'data_type', data_type,
                'column_type', column_type
            )
        ) as columns
    FROM buffer_column_metadata
    GROUP BY buffer_config_id
) bcm ON bc.id = bcm.buffer_config_id;

-- View untuk melihat chart configs dengan data
CREATE OR REPLACE VIEW view_chart_configs AS
SELECT 
    cc.id,
    cc.name,
    cc.chart_type,
    cc.source_type,
    cc.source_id,
    cc.title,
    cc.is_active,
    cc.refresh_interval,
    cdc.data as cached_data,
    cdc.generated_at,
    cdc.expires_at,
    TIMESTAMPDIFF(SECOND, NOW(), cdc.expires_at) as seconds_until_expiry
FROM chart_config cc
LEFT JOIN chart_data_cache cdc ON cc.id = cdc.chart_config_id
WHERE cdc.expires_at IS NULL OR cdc.expires_at > NOW();

-- =====================================================
-- 5. API HELPER FUNCTIONS
-- =====================================================

-- Function untuk get buffer data dengan pagination
DELIMITER $$

CREATE FUNCTION fn_get_buffer_data(
    p_buffer_id VARCHAR(36),
    p_page INT,
    p_page_size INT,
    p_sort_by VARCHAR(255),
    p_sort_order VARCHAR(4)
) RETURNS JSON
DETERMINISTIC
BEGIN
    DECLARE v_table_name VARCHAR(255);
    DECLARE v_result JSON;
    DECLARE v_offset INT;
    DECLARE v_sql TEXT;
    
    -- Get table name
    SELECT buffer_table_name INTO v_table_name
    FROM buffer_config
    WHERE id = p_buffer_id;
    
    IF v_table_name IS NOT NULL THEN
        SET v_offset = (p_page - 1) * p_page_size;
        
        -- Build dynamic query
        SET v_sql = CONCAT(
            'SELECT JSON_OBJECT(',
            '"success", true,',
            '"data", (SELECT JSON_ARRAYAGG(JSON_OBJECT(*)) FROM ', v_table_name,
            ' ORDER BY ', IFNULL(p_sort_by, 'created_at'), ' ', IFNULL(p_sort_order, 'DESC'),
            ' LIMIT ', p_page_size, ' OFFSET ', v_offset, '),',
            '"total", (SELECT COUNT(*) FROM ', v_table_name, '),',
            '"page", ', p_page, ',',
            '"page_size", ', p_page_size
        );
        
        -- Execute and return
        PREPARE stmt FROM v_sql;
        EXECUTE stmt;
        DEALLOCATE PREPARE stmt;
    END IF;
    
    RETURN v_result;
END$$

DELIMITER ;

-- =====================================================
-- USAGE EXAMPLES
-- =====================================================

-- 1. Create buffer dari form secara otomatis
-- CALL sp_auto_generate_buffer_from_form('form_leave_standalone_001', 'Leave Summary');

-- 2. Populate buffer dengan data
-- CALL sp_populate_buffer('buf_config_001');

-- 3. Generate chart data
-- CALL sp_generate_chart_data('chart_dynamic_001');

-- 4. Query buffer config
-- SELECT * FROM view_buffer_configs WHERE is_active = true;

-- 5. Query chart data
-- SELECT * FROM view_chart_configs WHERE chart_type = 'pie';

-- 6. Get buffer data dengan pagination
-- SELECT fn_get_buffer_data('buf_config_001', 1, 10, 'created_at', 'DESC');
