-- =====================================================
-- NO-CODE DYNAMIC BUFFER SYSTEM
-- User dapat membuat buffer tanpa coding sama sekali
-- Support jutaan data dengan partitioning & optimization
-- =====================================================

-- =====================================================
-- 1. CORE METADATA TABLES (No-Code Configuration)
-- =====================================================

-- Table untuk menyimpan buffer configuration (user-friendly)
CREATE TABLE IF NOT EXISTS buffer_definitions (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    created_by VARCHAR(255),  -- User yang buat
    
    -- Source forms (bisa multiple)
    source_forms JSON NOT NULL,
    /*
    User select forms via UI:
    [
      {"form_id": "form_leave_001", "alias": "leave", "join_type": "left"},
      {"form_id": "form_attendance_001", "alias": "attendance", "join_type": "left"}
    ]
    */
    
    -- Table configuration
    buffer_table_name VARCHAR(255) NOT NULL,
    table_engine VARCHAR(50) DEFAULT 'InnoDB',
    partition_enabled BOOLEAN DEFAULT false,
    partition_strategy VARCHAR(50),  -- 'range', 'list', 'hash'
    partition_field VARCHAR(255),
    
    -- Status
    is_active BOOLEAN DEFAULT true,
    is_published BOOLEAN DEFAULT false,
    physical_table_created BOOLEAN DEFAULT false,
    
    -- Refresh configuration
    refresh_mode VARCHAR(50) DEFAULT 'scheduled',  -- 'manual', 'scheduled', 'realtime'
    refresh_schedule VARCHAR(50),  -- Cron: '0 2 * * *'
    refresh_interval_seconds INT DEFAULT 3600,
    last_refresh_at TIMESTAMP NULL,
    last_refresh_duration_ms INT,
    
    -- Statistics
    total_rows BIGINT DEFAULT 0,
    avg_row_size_bytes INT,
    total_size_mb DECIMAL(10,2),
    
    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    UNIQUE KEY unique_buffer_name (name),
    UNIQUE KEY unique_buffer_table (buffer_table_name),
    INDEX idx_is_active (is_active),
    INDEX idx_created_by (created_by)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table untuk column configuration (drag & drop fields)
CREATE TABLE IF NOT EXISTS buffer_columns (
    id VARCHAR(36) PRIMARY KEY,
    buffer_definition_id VARCHAR(36) NOT NULL,
    
    -- Column identity
    column_name VARCHAR(255) NOT NULL,
    column_label VARCHAR(255) NOT NULL,  -- User-friendly name
    column_description TEXT,
    
    -- Column type
    column_category VARCHAR(50) NOT NULL,  -- 'source', 'calculated', 'aggregate', 'system'
    
    -- Source field configuration
    source_form_id VARCHAR(36),  -- NULL untuk calculated/system fields
    source_field_name VARCHAR(255),  -- Field name di form
    source_field_alias VARCHAR(255),  -- Alias untuk join
    
    -- Data type
    data_type VARCHAR(50) NOT NULL,  -- 'VARCHAR', 'INT', 'DECIMAL', 'DATE', 'TIMESTAMP', 'BOOLEAN', 'JSON'
    data_length INT,  -- Untuk VARCHAR
    data_precision INT,  -- Untuk DECIMAL
    data_scale INT,  -- Untuk DECIMAL
    
    -- Constraints
    is_nullable BOOLEAN DEFAULT true,
    default_value VARCHAR(255),
    is_unique BOOLEAN DEFAULT false,
    
    -- Aggregation (untuk summary dari multiple rows)
    aggregation_function VARCHAR(20),  -- NULL, 'SUM', 'AVG', 'COUNT', 'MIN', 'MAX', 'GROUP_CONCAT'
    aggregation_distinct BOOLEAN DEFAULT false,
    
    -- Calculation formula (untuk calculated columns)
    calculation_formula TEXT,  -- SQL expression: "CONCAT(first_name, ' ', last_name)"
    calculation_dependencies JSON,  -- Fields yang dipakai: ["first_name", "last_name"]
    
    -- Indexing untuk performa
    is_indexed BOOLEAN DEFAULT false,
    index_type VARCHAR(20),  -- 'BTREE', 'HASH', 'FULLTEXT'
    is_partition_key BOOLEAN DEFAULT false,
    
    -- UI configuration
    display_order INT DEFAULT 0,
    is_visible BOOLEAN DEFAULT true,
    is_searchable BOOLEAN DEFAULT false,
    is_filterable BOOLEAN DEFAULT true,
    is_sortable BOOLEAN DEFAULT true,
    width_px INT,  -- Column width di UI
    format_pattern VARCHAR(100),  -- Date/number format
    
    -- Validation
    validation_rules JSON,  -- Min/max values, regex patterns
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    FOREIGN KEY (buffer_definition_id) REFERENCES buffer_definitions(id) ON DELETE CASCADE,
    UNIQUE KEY unique_buffer_column (buffer_definition_id, column_name),
    INDEX idx_buffer_category (buffer_definition_id, column_category),
    INDEX idx_is_indexed (is_indexed)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table untuk join configuration (relasi antar forms)
CREATE TABLE IF NOT EXISTS buffer_joins (
    id VARCHAR(36) PRIMARY KEY,
    buffer_definition_id VARCHAR(36) NOT NULL,
    
    -- Join configuration
    source_form_id VARCHAR(36) NOT NULL,
    source_alias VARCHAR(50) NOT NULL,  -- Alias untuk form di join
    
    -- Join condition
    join_type VARCHAR(20) DEFAULT 'LEFT',  -- 'INNER', 'LEFT', 'RIGHT'
    join_condition_type VARCHAR(20),  -- 'on', 'using'
    join_field_local VARCHAR(255),  -- Field di buffer utama
    join_field_foreign VARCHAR(255),  -- Field di form yang di-join
    
    -- Join order
    join_order INT DEFAULT 0,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (buffer_definition_id) REFERENCES buffer_definitions(id) ON DELETE CASCADE,
    UNIQUE KEY unique_buffer_join (buffer_definition_id, source_form_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table untuk filter configuration (WHERE clause builder)
CREATE TABLE IF NOT EXISTS buffer_filters (
    id VARCHAR(36) PRIMARY KEY,
    buffer_definition_id VARCHAR(36) NOT NULL,
    
    -- Filter configuration
    column_name VARCHAR(255) NOT NULL,
    operator VARCHAR(20) NOT NULL,  -- '=', '!=', '>', '<', '>=', '<=', 'LIKE', 'IN', 'BETWEEN', 'IS NULL'
    value_type VARCHAR(20),  -- 'literal', 'field', 'parameter'
    value_literal VARCHAR(255),  -- Nilai literal
    value_field VARCHAR(255),  -- Field reference
    value_parameter VARCHAR(255),  -- Parameter name
    
    -- Logic
    logic_operator VARCHAR(10) DEFAULT 'AND',  -- 'AND', 'OR'
    parenthesis_open BOOLEAN DEFAULT false,
    parenthesis_close BOOLEAN DEFAULT false,
    
    -- Order
    filter_order INT DEFAULT 0,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (buffer_definition_id) REFERENCES buffer_definitions(id) ON DELETE CASCADE,
    INDEX idx_buffer_filter (buffer_definition_id, filter_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table untuk menyimpan query execution history (monitoring)
CREATE TABLE IF NOT EXISTS buffer_execution_logs (
    id VARCHAR(36) PRIMARY KEY,
    buffer_definition_id VARCHAR(36) NOT NULL,
    execution_type VARCHAR(50),  -- 'refresh', 'query', 'export'
    
    -- Execution details
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP NULL,
    duration_ms INT,
    
    -- Result
    rows_affected BIGINT,
    rows_returned BIGINT,
    status VARCHAR(20),  -- 'success', 'failed', 'timeout'
    error_message TEXT,
    
    -- Query details
    query_text TEXT,
    execution_plan JSON,  -- EXPLAIN output
    
    -- Performance metrics
    rows_scanned BIGINT,
    rows_filtered BIGINT,
    temp_tables_created INT,
    disk_temp_tables INT,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (buffer_definition_id) REFERENCES buffer_definitions(id) ON DELETE CASCADE,
    INDEX idx_execution_time (started_at),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =====================================================
-- 2. PERFORMANCE OPTIMIZATION TABLES
-- =====================================================

-- Table untuk partition management (jutaan rows)
CREATE TABLE IF NOT EXISTS buffer_partitions (
    id VARCHAR(36) PRIMARY KEY,
    buffer_definition_id VARCHAR(36) NOT NULL,
    
    -- Partition info
    partition_name VARCHAR(255) NOT NULL,
    partition_type VARCHAR(20),  -- 'range', 'list', 'hash', 'key'
    partition_expression VARCHAR(255),  -- Field yang di-partition
    
    -- Partition bounds
    partition_value_from VARCHAR(255),  -- Untuk RANGE
    partition_value_to VARCHAR(255),
    partition_value_list VARCHAR(255),  -- Untuk LIST
    
    -- Storage
    tablespace_name VARCHAR(255),
    data_directory VARCHAR(255),
    
    -- Status
    is_active BOOLEAN DEFAULT true,
    row_count BIGINT DEFAULT 0,
    data_size_mb DECIMAL(10,2),
    index_size_mb DECIMAL(10,2),
    
    -- Maintenance
    last_analyzed_at TIMESTAMP NULL,
    last_optimized_at TIMESTAMP NULL,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (buffer_definition_id) REFERENCES buffer_definitions(id) ON DELETE CASCADE,
    UNIQUE KEY unique_partition (buffer_definition_id, partition_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table untuk index management
CREATE TABLE IF NOT EXISTS buffer_indexes (
    id VARCHAR(36) PRIMARY KEY,
    buffer_definition_id VARCHAR(36) NOT NULL,
    
    -- Index info
    index_name VARCHAR(255) NOT NULL,
    index_type VARCHAR(20) DEFAULT 'BTREE',  -- 'BTREE', 'HASH', 'FULLTEXT', 'SPATIAL'
    is_unique BOOLEAN DEFAULT false,
    is_primary BOOLEAN DEFAULT false,
    
    -- Indexed columns
    indexed_columns JSON NOT NULL,
    /*
    [
      {"column": "employee_id", "order": "ASC"},
      {"column": "created_at", "order": "DESC"}
    ]
    */
    
    -- Index options
    index_comment VARCHAR(255),
    is_visible BOOLEAN DEFAULT true,
    
    -- Statistics
    cardinality BIGINT,
    index_size_mb DECIMAL(10,2),
    
    -- Maintenance
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (buffer_definition_id) REFERENCES buffer_definitions(id) ON DELETE CASCADE,
    UNIQUE KEY unique_index_name (buffer_definition_id, index_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Table untuk query cache (materialized view simulation)
CREATE TABLE IF NOT EXISTS buffer_query_cache (
    id VARCHAR(36) PRIMARY KEY,
    buffer_definition_id VARCHAR(36) NOT NULL,
    query_hash VARCHAR(64) NOT NULL,  -- MD5 dari query
    
    -- Cache data
    cached_data LONGTEXT,  -- JSON format
    row_count BIGINT,
    
    -- Cache metadata
    query_parameters JSON,
    cache_key VARCHAR(255),
    
    -- Expiration
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    accessed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    access_count BIGINT DEFAULT 0,
    
    -- Status
    is_valid BOOLEAN DEFAULT true,
    
    UNIQUE KEY unique_cache_query (buffer_definition_id, query_hash),
    INDEX idx_expires_at (expires_at),
    INDEX idx_cache_key (cache_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =====================================================
-- 3. STORED PROCEDURES (No-Code Buffer Builder)
-- =====================================================

DELIMITER $$

-- Procedure untuk create buffer definition (no-code)
CREATE PROCEDURE sp_create_buffer_definition(
    IN p_name VARCHAR(255),
    IN p_description TEXT,
    IN p_created_by VARCHAR(255),
    IN p_source_forms JSON,
    IN p_columns_config JSON,
    IN p_partition_enabled BOOLEAN,
    IN p_refresh_schedule VARCHAR(50),
    OUT p_buffer_id VARCHAR(36),
    OUT p_table_name VARCHAR(255)
)
BEGIN
    DECLARE v_table_name VARCHAR(255);
    DECLARE v_column_count INT;
    DECLARE i INT DEFAULT 0;
    
    -- Generate table name
    SET v_table_name = CONCAT('buffer_', LOWER(REPLACE(p_name, ' ', '_')));
    SET p_buffer_id = UUID();
    SET p_table_name = v_table_name;
    
    -- Start transaction
    START TRANSACTION;
    
    -- Insert buffer definition
    INSERT INTO buffer_definitions (
        id, name, description, created_by, source_forms,
        buffer_table_name, partition_enabled, refresh_schedule
    ) VALUES (
        p_buffer_id, p_name, p_description, p_created_by, p_source_forms,
        v_table_name, p_partition_enabled, p_refresh_schedule
    );
    
    -- Insert columns
    SET v_column_count = JSON_LENGTH(p_columns_config);
    
    WHILE i < v_column_count DO
        SET @col = JSON_EXTRACT(p_columns_config, CONCAT('$[', i, ']'));
        SET @col_name = JSON_UNQUOTE(JSON_EXTRACT(@col, '$.column_name'));
        SET @col_label = JSON_UNQUOTE(JSON_EXTRACT(@col, '$.column_label'));
        SET @col_category = JSON_UNQUOTE(JSON_EXTRACT(@col, '$.column_category'));
        SET @data_type = JSON_UNQUOTE(JSON_EXTRACT(@col, '$.data_type'));
        SET @source_form_id = JSON_UNQUOTE(JSON_EXTRACT(@col, '$.source_form_id'));
        SET @source_field = JSON_UNQUOTE(JSON_EXTRACT(@col, '$.source_field_name'));
        SET @aggregation = JSON_EXTRACT(@col, '$.aggregation_function');
        SET @calculation = JSON_EXTRACT(@col, '$.calculation_formula');
        SET @is_indexed = IFNULL(JSON_EXTRACT(@col, '$.is_indexed'), FALSE);
        
        INSERT INTO buffer_columns (
            id, buffer_definition_id, column_name, column_label,
            column_category, data_type, source_form_id, source_field_name,
            aggregation_function, calculation_formula, is_indexed,
            display_order, is_visible
        ) VALUES (
            UUID(), p_buffer_id, @col_name, @col_label,
            @col_category, @data_type, 
            CASE WHEN @source_form_id = 'null' THEN NULL ELSE @source_form_id END,
            CASE WHEN @source_field = 'null' THEN NULL ELSE @source_field END,
            @aggregation, @calculation, @is_indexed,
            i, TRUE
        );
        
        SET i = i + 1;
    END WHILE;
    
    COMMIT;
END$$

-- Procedure untuk generate physical table dari definition
CREATE PROCEDURE sp_generate_buffer_table(
    IN p_buffer_id VARCHAR(36)
)
BEGIN
    DECLARE v_table_name VARCHAR(255);
    DECLARE v_partition_enabled BOOLEAN;
    DECLARE v_partition_field VARCHAR(255);
    DECLARE v_create_sql TEXT;
    DECLARE v_columns_sql TEXT;
    DECLARE v_indexes_sql TEXT;
    DECLARE v_partition_sql TEXT;
    DECLARE done INT DEFAULT FALSE;
    
    -- Cursor untuk columns
    DECLARE col_cursor CURSOR FOR 
        SELECT 
            column_name, data_type, data_length, data_precision, data_scale,
            is_nullable, default_value, column_category, calculation_formula
        FROM buffer_columns
        WHERE buffer_definition_id = p_buffer_id
        ORDER BY display_order;
    
    DECLARE CONTINUE HANDLER FOR NOT FOUND SET done = TRUE;
    
    -- Get buffer info
    SELECT buffer_table_name, partition_enabled, partition_field
    INTO v_table_name, v_partition_enabled, v_partition_field
    FROM buffer_definitions
    WHERE id = p_buffer_id;
    
    -- Build CREATE TABLE statement
    SET v_columns_sql = 'id VARCHAR(36) PRIMARY KEY';
    SET v_columns_sql = CONCAT(v_columns_sql, ', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP');
    SET v_columns_sql = CONCAT(v_columns_sql, ', updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP');
    
    OPEN col_cursor;
    
    read_loop: LOOP
        FETCH col_cursor INTO 
            @col_name, @data_type, @data_length, @data_precision, @data_scale,
            @is_nullable, @default_value, @category, @calculation;
        
        IF done THEN
            LEAVE read_loop;
        END IF;
        
        -- Build column definition
        SET @col_def = CONCAT('`', @col_name, '` ');
        
        -- Data type
        CASE @data_type
            WHEN 'VARCHAR' THEN SET @col_def = CONCAT(@col_def, 'VARCHAR(', IFNULL(@data_length, 255), ')');
            WHEN 'INT' THEN SET @col_def = CONCAT(@col_def, 'INT');
            WHEN 'BIGINT' THEN SET @col_def = CONCAT(@col_def, 'BIGINT');
            WHEN 'DECIMAL' THEN SET @col_def = CONCAT(@col_def, 'DECIMAL(', IFNULL(@data_precision, 10), ',', IFNULL(@data_scale, 2), ')');
            WHEN 'DATE' THEN SET @col_def = CONCAT(@col_def, 'DATE');
            WHEN 'TIMESTAMP' THEN SET @col_def = CONCAT(@col_def, 'TIMESTAMP');
            WHEN 'BOOLEAN' THEN SET @col_def = CONCAT(@col_def, 'TINYINT(1)');
            WHEN 'JSON' THEN SET @col_def = CONCAT(@col_def, 'JSON');
            ELSE SET @col_def = CONCAT(@col_def, 'TEXT');
        END CASE;
        
        -- Nullable
        IF @is_nullable = FALSE THEN
            SET @col_def = CONCAT(@col_def, ' NOT NULL');
        END IF;
        
        -- Default value
        IF @default_value IS NOT NULL THEN
            SET @col_def = CONCAT(@col_def, ' DEFAULT ', @default_value);
        END IF;
        
        SET v_columns_sql = CONCAT(v_columns_sql, ', ', @col_def);
    END LOOP;
    
    CLOSE col_cursor;
    
    -- Build CREATE TABLE
    SET v_create_sql = CONCAT('CREATE TABLE IF NOT EXISTS ', v_table_name, ' (', v_columns_sql, ') ENGINE=InnoDB DEFAULT CHARSET=utf8mb4');
    
    -- Execute CREATE TABLE
    PREPARE stmt FROM v_create_sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    -- Create indexes
    CALL sp_create_buffer_indexes(p_buffer_id);
    
    -- Create partitions if enabled
    IF v_partition_enabled AND v_partition_field IS NOT NULL THEN
        CALL sp_create_buffer_partitions(p_buffer_id, v_partition_field);
    END IF;
    
    -- Update status
    UPDATE buffer_definitions
    SET physical_table_created = TRUE,
        updated_at = NOW()
    WHERE id = p_buffer_id;
END$$

-- Procedure untuk create indexes
CREATE PROCEDURE sp_create_buffer_indexes(
    IN p_buffer_id VARCHAR(36)
)
BEGIN
    DECLARE v_table_name VARCHAR(255);
    DECLARE done INT DEFAULT FALSE;
    DECLARE v_index_name VARCHAR(255);
    DECLARE v_columns JSON;
    DECLARE v_index_type VARCHAR(20);
    
    -- Cursor untuk indexed columns
    DECLARE idx_cursor CURSOR FOR 
        SELECT column_name
        FROM buffer_columns
        WHERE buffer_definition_id = p_buffer_id AND is_indexed = TRUE;
    
    DECLARE CONTINUE HANDLER FOR NOT FOUND SET done = TRUE;
    
    SELECT buffer_table_name INTO v_table_name
    FROM buffer_definitions WHERE id = p_buffer_id;
    
    OPEN idx_cursor;
    
    read_loop: LOOP
        FETCH idx_cursor INTO v_index_name;
        
        IF done THEN
            LEAVE read_loop;
        END IF;
        
        SET @sql = CONCAT('CREATE INDEX idx_', v_table_name, '_', v_index_name, 
                         ' ON ', v_table_name, '(', v_index_name, ')');
        
        PREPARE stmt FROM @sql;
        EXECUTE stmt;
        DEALLOCATE PREPARE stmt;
    END LOOP;
    
    CLOSE idx_cursor;
END$$

-- Procedure untuk create partitions (jutaan rows support)
CREATE PROCEDURE sp_create_buffer_partitions(
    IN p_buffer_id VARCHAR(36),
    IN p_partition_field VARCHAR(255)
)
BEGIN
    DECLARE v_table_name VARCHAR(255);
    DECLARE v_years INT;
    DECLARE i INT DEFAULT 0;
    
    SELECT buffer_table_name INTO v_table_name
    FROM buffer_definitions WHERE id = p_buffer_id;
    
    -- Partition by year (RANGE)
    SET v_years = 5;  -- 5 tahun ke depan
    
    SET @alter_sql = CONCAT('ALTER TABLE ', v_table_name, ' PARTITION BY RANGE (YEAR(', p_partition_field, ')) (');
    
    WHILE i < v_years DO
        SET @year = YEAR(CURRENT_DATE) + i;
        SET @partition_name = CONCAT('p', @year);
        
        IF i > 0 THEN
            SET @alter_sql = CONCAT(@alter_sql, ', ');
        END IF;
        
        SET @alter_sql = CONCAT(@alter_sql, 'PARTITION ', @partition_name, 
                               ' VALUES LESS THAN (', @year + 1, ')');
        
        -- Insert partition metadata
        INSERT INTO buffer_partitions (
            id, buffer_definition_id, partition_name, partition_type,
            partition_expression, partition_value_from, partition_value_to
        ) VALUES (
            UUID(), p_buffer_id, @partition_name, 'range',
            p_partition_field, @year, @year
        );
        
        SET i = i + 1;
    END WHILE;
    
    SET @alter_sql = CONCAT(@alter_sql, ', PARTITION pmax VALUES LESS THAN MAXVALUE)');
    
    PREPARE stmt FROM @alter_sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
END$$

-- Procedure untuk populate buffer data (optimized untuk jutaan rows)
CREATE PROCEDURE sp_populate_buffer_optimized(
    IN p_buffer_id VARCHAR(36),
    IN p_batch_size INT
)
BEGIN
    DECLARE v_table_name VARCHAR(36);
    DECLARE v_start_time TIMESTAMP;
    DECLARE v_rows_affected BIGINT;
    
    SELECT buffer_table_name INTO v_table_name
    FROM buffer_definitions WHERE id = p_buffer_id;
    
    SET v_start_time = NOW();
    
    -- Truncate table (faster than DELETE)
    SET @truncate_sql = CONCAT('TRUNCATE TABLE ', v_table_name);
    PREPARE stmt FROM @truncate_sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    -- Insert data dengan batch (optimized)
    -- Query akan di-generate berdasarkan column mappings
    CALL sp_execute_buffer_query(p_buffer_id, v_table_name, p_batch_size);
    
    -- Update statistics
    SET @stats_sql = CONCAT('SELECT COUNT(*) INTO @row_count FROM ', v_table_name);
    PREPARE stmt FROM @stats_sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    UPDATE buffer_definitions
    SET total_rows = @row_count,
        last_refresh_at = NOW(),
        last_refresh_duration_ms = TIMESTAMPDIFF(MICROSECOND, v_start_time, NOW()) / 1000
    WHERE id = p_buffer_id;
    
    -- Log execution
    INSERT INTO buffer_execution_logs (
        id, buffer_definition_id, execution_type,
        started_at, completed_at, duration_ms,
        rows_affected, status
    ) VALUES (
        UUID(), p_buffer_id, 'refresh',
        v_start_time, NOW(),
        TIMESTAMPDIFF(MICROSECOND, v_start_time, NOW()) / 1000,
        @row_count, 'success'
    );
END$$

-- Procedure untuk execute buffer query (dynamic SQL generation)
CREATE PROCEDURE sp_execute_buffer_query(
    IN p_buffer_id VARCHAR(36),
    IN p_target_table VARCHAR(255),
    IN p_batch_size INT
)
BEGIN
    DECLARE v_select_sql TEXT;
    DECLARE v_from_sql TEXT;
    DECLARE v_join_sql TEXT;
    DECLARE v_where_sql TEXT;
    DECLARE v_insert_sql TEXT;
    
    -- Build SELECT clause dari columns
    SELECT GROUP_CONCAT(
        CASE 
            WHEN column_category = 'calculated' THEN CONCAT(calculation_formula, ' AS ', column_name)
            WHEN aggregation_function IS NOT NULL THEN CONCAT(aggregation_function, '(', source_field_name, ') AS ', column_name)
            ELSE CONCAT('t0.', source_field_name, ' AS ', column_name)
        END
        SEPARATOR ', '
    ) INTO v_select_sql
    FROM buffer_columns
    WHERE buffer_definition_id = p_buffer_id AND is_visible = TRUE;
    
    -- Build FROM clause
    SELECT CONCAT(
        '(SELECT * FROM ', 
        (SELECT table_name FROM forms WHERE id = source_form_id LIMIT 1),
        ') t0'
    ) INTO v_from_sql
    FROM buffer_definitions
    WHERE id = p_buffer_id;
    
    -- Build INSERT ... SELECT
    SET v_insert_sql = CONCAT(
        'INSERT INTO ', p_target_table, ' (id, created_at, updated_at, ',
        (SELECT GROUP_CONCAT(column_name SEPARATOR ', ') 
         FROM buffer_columns 
         WHERE buffer_definition_id = p_buffer_id AND is_visible = TRUE),
        ') SELECT UUID(), NOW(), NOW(), ', v_select_sql,
        ' FROM ', v_from_sql,
        ' WHERE 1=1',
        IF(p_batch_size > 0, CONCAT(' LIMIT ', p_batch_size), '')
    );
    
    PREPARE stmt FROM v_insert_sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
END$$

DELIMITER ;

-- =====================================================
-- 4. EXAMPLE: User Creates Buffer via UI (No-Code)
-- =====================================================

-- Example: User membuat "Employee Performance Summary" buffer
-- Via drag & drop UI tanpa coding

-- Step 1: Insert buffer definition
INSERT INTO buffer_definitions (
    id, name, description, created_by, source_forms,
    buffer_table_name, partition_enabled, partition_strategy,
    partition_field, refresh_schedule
) VALUES (
    'buf_def_001',
    'Employee Performance Summary',
    'Summary of employee leave, attendance, and performance metrics',
    'user@company.com',
    '[
        {"form_id": "form_leave_standalone_001", "alias": "leave", "join_type": "left"},
        {"form_id": "form_attendance_001", "alias": "attendance", "join_type": "left"}
    ]',
    'buffer_employee_performance',
    TRUE,  -- Enable partitioning untuk jutaan rows
    'range',
    'created_at',  -- Partition by date
    '0 2 * * *'  -- Refresh daily at 2 AM
);

-- Step 2: User drag & drop columns via UI
INSERT INTO buffer_columns (
    id, buffer_definition_id, column_name, column_label,
    column_category, data_type, source_form_id, source_field_name,
    aggregation_function, is_indexed, is_searchable, display_order
) VALUES 
-- Source fields (langsung dari form)
(UUID(), 'buf_def_001', 'employee_id', 'Employee ID', 'source', 'VARCHAR', 'form_leave_standalone_001', 'employee_id', NULL, TRUE, TRUE, 1),
(UUID(), 'buf_def_001', 'employee_name', 'Employee Name', 'source', 'VARCHAR(200)', 'form_leave_standalone_001', 'employee_name', NULL, FALSE, TRUE, 2),
(UUID(), 'buf_def_001', 'department', 'Department', 'source', 'VARCHAR(100)', 'form_leave_standalone_001', 'department', NULL, TRUE, TRUE, 3),

-- Aggregated fields (SUM, AVG, COUNT)
(UUID(), 'buf_def_001', 'total_leave_days', 'Total Leave Days', 'aggregate', 'INT', 'form_leave_standalone_001', 'total_days', 'SUM', FALSE, FALSE, 4),
(UUID(), 'buf_def_001', 'avg_leave_duration', 'Avg Leave Duration', 'aggregate', 'DECIMAL', 'form_leave_standalone_001', 'total_days', 'AVG', FALSE, FALSE, 5),
(UUID(), 'buf_def_001', 'leave_count', 'Number of Leaves', 'aggregate', 'INT', 'form_leave_standalone_001', 'id', 'COUNT', FALSE, FALSE, 6),

-- Calculated fields (formula builder)
(UUID(), 'buf_def_001', 'leave_utilization', 'Leave Utilization %', 'calculated', 'DECIMAL(5,2)', NULL, NULL, NULL, FALSE, FALSE, 7, 
 '(total_leave_days / 12) * 100', '["total_leave_days"]'),

(UUID(), 'buf_def_001', 'performance_category', 'Performance Category', 'calculated', 'VARCHAR(50)', NULL, NULL, NULL, FALSE, FALSE, 8,
 'CASE 
    WHEN performance_score >= 90 THEN "Excellent"
    WHEN performance_score >= 75 THEN "Good"
    WHEN performance_score >= 60 THEN "Fair"
    ELSE "Poor"
  END', '["performance_score"]');

-- Step 3: Generate physical table
CALL sp_generate_buffer_table('buf_def_001');

-- Step 4: Populate data
CALL sp_populate_buffer_optimized('buf_def_001', 10000);  -- Batch size 10k

-- =====================================================
-- 5. VIEWS FOR MONITORING
-- =====================================================

-- View untuk melihat buffer definitions dengan statistics
CREATE OR REPLACE VIEW view_buffer_definitions AS
SELECT 
    bd.id,
    bd.name,
    bd.description,
    bd.buffer_table_name,
    bd.is_active,
    bd.is_published,
    bd.physical_table_created,
    bd.total_rows,
    bd.total_size_mb,
    bd.refresh_mode,
    bd.refresh_schedule,
    bd.last_refresh_at,
    bd.last_refresh_duration_ms,
    JSON_LENGTH(bd.source_forms) as source_form_count,
    (SELECT COUNT(*) FROM buffer_columns WHERE buffer_definition_id = bd.id) as column_count,
    (SELECT COUNT(*) FROM buffer_columns WHERE buffer_definition_id = bd.id AND is_indexed = TRUE) as indexed_column_count,
    bd.created_at,
    bd.updated_at
FROM buffer_definitions bd;

-- View untuk melihat columns per buffer
CREATE OR REPLACE VIEW view_buffer_columns AS
SELECT 
    bd.name as buffer_name,
    bc.column_name,
    bc.column_label,
    bc.column_category,
    bc.data_type,
    bc.aggregation_function,
    bc.calculation_formula,
    bc.is_indexed,
    bc.is_searchable,
    bc.display_order,
    bc.is_visible,
    f.name as source_form_name
FROM buffer_columns bc
JOIN buffer_definitions bd ON bc.buffer_definition_id = bd.id
LEFT JOIN forms f ON bc.source_form_id = f.id
ORDER BY bd.name, bc.display_order;

-- View untuk monitoring performance
CREATE OR REPLACE VIEW view_buffer_performance AS
SELECT 
    bd.name as buffer_name,
    bd.total_rows,
    bd.total_size_mb,
    bd.last_refresh_duration_ms,
    bel.status as last_execution_status,
    bel.rows_affected as last_execution_rows,
    bel.started_at as last_execution_time,
    TIMESTAMPDIFF(SECOND, bel.started_at, NOW()) as seconds_since_last_refresh
FROM buffer_definitions bd
LEFT JOIN (
    SELECT * FROM buffer_execution_logs 
    WHERE (buffer_definition_id, started_at) IN (
        SELECT buffer_definition_id, MAX(started_at) 
        FROM buffer_execution_logs 
        GROUP BY buffer_definition_id
    )
) bel ON bd.id = bel.buffer_definition_id;

-- =====================================================
-- 6. MAINTENANCE PROCEDURES (Untuk Jutaan Rows)
-- =====================================================

DELIMITER $$

-- Procedure untuk optimize buffer (ANALYZE, OPTIMIZE)
CREATE PROCEDURE sp_optimize_buffer(
    IN p_buffer_id VARCHAR(36)
)
BEGIN
    DECLARE v_table_name VARCHAR(255);
    
    SELECT buffer_table_name INTO v_table_name
    FROM buffer_definitions WHERE id = p_buffer_id;
    
    -- ANALYZE TABLE (update statistics)
    SET @sql = CONCAT('ANALYZE TABLE ', v_table_name);
    PREPARE stmt FROM @sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    -- OPTIMIZE TABLE (defragment)
    SET @sql = CONCAT('OPTIMIZE TABLE ', v_table_name);
    PREPARE stmt FROM @sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    -- Update metadata
    UPDATE buffer_definitions
    SET total_size_mb = (
        SELECT ROUND((data_length + index_length) / 1024 / 1024, 2)
        FROM information_schema.TABLES
        WHERE table_schema = DATABASE() AND table_name = v_table_name
    )
    WHERE id = p_buffer_id;
    
    -- Log
    INSERT INTO buffer_execution_logs (
        id, buffer_definition_id, execution_type,
        started_at, completed_at, status
    ) VALUES (
        UUID(), p_buffer_id, 'optimize',
        NOW(), NOW(), 'success'
    );
END$$

-- Procedure untuk cleanup old partitions
CREATE PROCEDURE sp_cleanup_old_partitions(
    IN p_buffer_id VARCHAR(36),
    IN p_keep_years INT
)
BEGIN
    DECLARE v_table_name VARCHAR(255);
    DECLARE v_current_year INT;
    DECLARE v_drop_year INT;
    
    SELECT buffer_table_name INTO v_table_name
    FROM buffer_definitions WHERE id = p_buffer_id;
    
    SET v_current_year = YEAR(CURRENT_DATE);
    SET v_drop_year = v_current_year - p_keep_years;
    
    -- Drop partitions older than keep_years
    SET @sql = CONCAT(
        'ALTER TABLE ', v_table_name, 
        ' DROP PARTITION p', v_drop_year
    );
    
    PREPARE stmt FROM @sql;
    EXECUTE stmt;
    DEALLOCATE PREPARE stmt;
    
    -- Update metadata
    UPDATE buffer_partitions
    SET is_active = FALSE
    WHERE buffer_definition_id = p_buffer_id
    AND partition_value_from < v_drop_year;
END$$

DELIMITER ;
