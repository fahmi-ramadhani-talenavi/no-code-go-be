-- =====================================================
-- BUFFER TABLE & REPORTING TABLE
-- Untuk performa datatable yang mengambil dari multiple forms
-- =====================================================

-- =====================================================
-- 1. BUFFER TABLE DEFINITIONS
-- =====================================================

-- Buffer table untuk reporting yang menggabungkan multiple forms
CREATE TABLE IF NOT EXISTS reporting_buffer (
    id VARCHAR(36) PRIMARY KEY,
    report_type VARCHAR(100) NOT NULL,  -- 'employee_summary', 'student_summary', etc.
    form_id VARCHAR(36) NOT NULL,
    form_name VARCHAR(255),
    submission_id VARCHAR(36),
    
    -- Common fields (dinamis, bisa ditambah sesuai kebutuhan)
    field_data JSON DEFAULT (JSON_OBJECT()),
    
    -- Pre-calculated metrics untuk performa
    metrics JSON DEFAULT (JSON_OBJECT()),
    
    -- Workflow info
    workflow_state_id VARCHAR(36),
    workflow_state_name VARCHAR(100),
    
    -- Timestamps
    submitted_at TIMESTAMP,
    completed_at TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Indexing
    INDEX idx_report_type (report_type),
    INDEX idx_form_id (form_id),
    INDEX idx_submitted_at (submitted_at),
    INDEX idx_workflow_state (workflow_state_id)
);

-- =====================================================
-- 2. SPECIFIC BUFFER TABLES
-- =====================================================

-- 2.1 Employee Summary Buffer (gabungan Leave + Attendance + Performance forms)
CREATE TABLE IF NOT EXISTS buffer_employee_summary (
    id VARCHAR(36) PRIMARY KEY,
    employee_id VARCHAR(50) NOT NULL,
    employee_name VARCHAR(200) NOT NULL,
    department VARCHAR(100),
    position VARCHAR(100),
    
    -- From Leave Form
    total_leave_days_year INT DEFAULT 0,
    annual_leave_remaining INT DEFAULT 0,
    sick_leave_days_year INT DEFAULT 0,
    last_leave_date DATE,
    last_leave_type VARCHAR(100),
    
    -- From Attendance Form
    attendance_rate DECIMAL(5,2) DEFAULT 100.00,
    total_late_days INT DEFAULT 0,
    total_absent_days INT DEFAULT 0,
    
    -- From Performance Form
    performance_score DECIMAL(5,2) DEFAULT 0.00,
    performance_period VARCHAR(50),
    kpi_achievement DECIMAL(5,2) DEFAULT 0.00,
    
    -- Aggregated metrics
    overall_score DECIMAL(5,2) DEFAULT 0.00,
    performance_category VARCHAR(50),  -- 'Excellent', 'Good', 'Fair', 'Poor'
    
    -- Timestamps
    last_submission_at TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Indexing
    INDEX idx_employee_id (employee_id),
    INDEX idx_department (department),
    INDEX idx_performance_score (performance_score),
    INDEX idx_overall_score (overall_score)
);

-- 2.2 Student Admission Summary Buffer
CREATE TABLE IF NOT EXISTS buffer_student_summary (
    id VARCHAR(36) PRIMARY KEY,
    student_name VARCHAR(200) NOT NULL,
    email VARCHAR(255),
    phone VARCHAR(20),
    
    -- From Registration Form
    nisn VARCHAR(20),
    birth_date DATE,
    gender VARCHAR(20),
    religion VARCHAR(50),
    previous_school VARCHAR(200),
    
    -- Academic scores
    un_score DECIMAL(5,2),
    test_score DECIMAL(5,2),
    interview_score DECIMAL(5,2),
    achievement_points DECIMAL(5,2) DEFAULT 0.00,
    
    -- Final calculation
    final_score DECIMAL(5,2),
    ranking INT,
    recommended_program VARCHAR(50),
    
    -- Admission status
    admission_status VARCHAR(50),  -- 'Accepted', 'Rejected', 'Waitlist', 'Pending'
    workflow_state_id VARCHAR(36),
    scholarship_eligible BOOLEAN DEFAULT FALSE,
    
    -- Timestamps
    submitted_at TIMESTAMP,
    completed_at TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Indexing
    INDEX idx_student_name (student_name),
    INDEX idx_final_score (final_score),
    INDEX idx_ranking (ranking),
    INDEX idx_admission_status (admission_status)
);

-- 2.3 Monthly Report Buffer (Aggregated per month)
CREATE TABLE IF NOT EXISTS buffer_monthly_report (
    id VARCHAR(36) PRIMARY KEY,
    report_month DATE NOT NULL,  -- First day of month
    form_id VARCHAR(36),
    form_name VARCHAR(255),
    
    -- Submission metrics
    total_submissions INT DEFAULT 0,
    completed_submissions INT DEFAULT 0,
    pending_submissions INT DEFAULT 0,
    rejected_submissions INT DEFAULT 0,
    
    -- Time metrics
    avg_completion_time_hours DECIMAL(10,2),
    min_completion_time_hours DECIMAL(10,2),
    max_completion_time_hours DECIMAL(10,2),
    
    -- Conversion metrics
    total_views INT DEFAULT 0,
    conversion_rate DECIMAL(5,2),
    
    -- Breakdown by category (stored as JSON for flexibility)
    breakdown_by_status JSON DEFAULT (JSON_OBJECT()),
    breakdown_by_department JSON DEFAULT (JSON_OBJECT()),
    breakdown_by_type JSON DEFAULT (JSON_OBJECT()),
    
    -- Top items
    top_submitters JSON DEFAULT (JSON_ARRAY()),
    
    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Indexing
    UNIQUE KEY unique_month_form (report_month, form_id),
    INDEX idx_report_month (report_month)
);

-- 2.4 Dashboard Metrics Buffer (Real-time metrics)
CREATE TABLE IF NOT EXISTS buffer_dashboard_metrics (
    id VARCHAR(36) PRIMARY KEY,
    metric_key VARCHAR(100) NOT NULL UNIQUE,
    metric_type VARCHAR(50),  -- 'counter', 'gauge', 'percentage', 'chart'
    
    -- Metric value
    value DECIMAL(20,4),
    value_text VARCHAR(255),
    
    -- Context
    form_id VARCHAR(36),
    period_start DATE,
    period_end DATE,
    
    -- Breakdown (for charts)
    breakdown JSON DEFAULT (JSON_ARRAY()),
    
    -- Trend
    previous_value DECIMAL(20,4),
    change_percentage DECIMAL(5,2),
    trend VARCHAR(20),  -- 'up', 'down', 'stable'
    
    -- Timestamps
    calculated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    
    -- Indexing
    INDEX idx_metric_key (metric_key),
    INDEX idx_metric_type (metric_type)
);

-- =====================================================
-- 3. CHART DATA TABLE
-- =====================================================

CREATE TABLE IF NOT EXISTS reporting_chart_data (
    id VARCHAR(36) PRIMARY KEY,
    chart_id VARCHAR(100) NOT NULL,
    chart_type VARCHAR(50),  -- 'bar', 'line', 'pie', 'area', 'scatter'
    
    -- Chart configuration
    title VARCHAR(255),
    description TEXT,
    x_axis_label VARCHAR(100),
    y_axis_label VARCHAR(100),
    
    -- Data points (stored as JSON for flexibility)
    data_points JSON NOT NULL,
    /*
    Example structure:
    {
      "labels": ["Jan", "Feb", "Mar", ...],
      "datasets": [
        {
          "label": "Submissions",
          "data": [10, 25, 15, ...],
          "backgroundColor": "rgba(75, 192, 192, 0.2)",
          "borderColor": "rgba(75, 192, 192, 1)"
        }
      ]
    }
    */
    
    -- Filters applied
    filters JSON DEFAULT (JSON_OBJECT()),
    
    -- Time range
    period_start DATE,
    period_end DATE,
    
    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    
    -- Indexing
    INDEX idx_chart_id (chart_id),
    INDEX idx_chart_type (chart_type)
);

-- =====================================================
-- 4. STORED PROCEDURES FOR POPULATING BUFFER
-- =====================================================

DELIMITER $$

-- 4.1 Procedure untuk update Employee Summary Buffer
CREATE PROCEDURE sp_update_employee_summary()
BEGIN
    DECLARE done INT DEFAULT FALSE;
    DECLARE v_employee_id VARCHAR(50);
    DECLARE v_employee_name VARCHAR(200);
    DECLARE v_department VARCHAR(100);
    
    -- Cursor untuk iterate employees
    DECLARE emp_cursor CURSOR FOR 
        SELECT DISTINCT 
            data->>'$.employee_id' as employee_id,
            data->>'$.employee_name' as employee_name,
            data->>'$.department' as department
        FROM form_employee_leave
        WHERE data->>'$.employee_id' IS NOT NULL;
    
    DECLARE CONTINUE HANDLER FOR NOT FOUND SET done = TRUE;
    
    OPEN emp_cursor;
    
    read_loop: LOOP
        FETCH emp_cursor INTO v_employee_id, v_employee_name, v_department;
        IF done THEN
            LEAVE read_loop;
        END IF;
        
        -- Calculate metrics dari Leave form
        INSERT INTO buffer_employee_summary (
            id, employee_id, employee_name, department,
            total_leave_days_year, annual_leave_remaining,
            sick_leave_days_year, last_leave_date, last_leave_type,
            overall_score, performance_category, last_submission_at, updated_at
        )
        SELECT 
            UUID(),
            v_employee_id,
            v_employee_name,
            v_department,
            
            -- Total leave days year-to-date
            COALESCE(
                (SELECT SUM(CAST(data->>'$.total_days' AS UNSIGNED))
                 FROM form_employee_leave
                 WHERE data->>'$.employee_id' = v_employee_id
                 AND YEAR(submitted_at) = YEAR(CURDATE())),
                0
            ),
            
            -- Remaining leave (assume 12 days/year)
            12 - COALESCE(
                (SELECT SUM(CAST(data->>'$.total_days' AS UNSIGNED))
                 FROM form_employee_leave
                 WHERE data->>'$.employee_id' = v_employee_id
                 AND YEAR(submitted_at) = YEAR(CURDATE())),
                0
            ),
            
            -- Sick leave days
            COALESCE(
                (SELECT COUNT(*)
                 FROM form_employee_leave
                 WHERE data->>'$.employee_id' = v_employee_id
                 AND data->>'$.leave_type' LIKE '%Sick%'
                 AND YEAR(submitted_at) = YEAR(CURDATE())),
                0
            ),
            
            -- Last leave date
            (SELECT MAX(start_date)
             FROM form_employee_leave
             WHERE data->>'$.employee_id' = v_employee_id),
            
            -- Last leave type
            (SELECT data->>'$.leave_type'
             FROM form_employee_leave
             WHERE data->>'$.employee_id' = v_employee_id
             ORDER BY submitted_at DESC LIMIT 1),
            
            -- Overall score (placeholder - would integrate with performance form)
            75.00,
            
            -- Performance category
            'Good',
            
            -- Last submission
            NOW(),
            NOW()
        
        ON DUPLICATE KEY UPDATE
            total_leave_days_year = VALUES(total_leave_days_year),
            annual_leave_remaining = VALUES(annual_leave_remaining),
            sick_leave_days_year = VALUES(sick_leave_days_year),
            last_leave_date = VALUES(last_leave_date),
            last_leave_type = VALUES(last_leave_type),
            updated_at = NOW();
    
    END LOOP;
    
    CLOSE emp_cursor;
END$$

-- 4.2 Procedure untuk update Student Summary Buffer
CREATE PROCEDURE sp_update_student_summary()
BEGIN
    INSERT INTO buffer_student_summary (
        id, student_name, email, phone, nisn, birth_date, gender,
        religion, previous_school, un_score, test_score,
        interview_score, achievement_points, final_score,
        admission_status, workflow_state_id, scholarship_eligible,
        submitted_at, updated_at
    )
    SELECT 
        UUID(),
        data->>'$.full_name' as student_name,
        data->>'$.email' as email,
        data->>'$.phone' as phone,
        data->>'$.nisn' as nisn,
        data->>'$.birth_date' as birth_date,
        data->>'$.gender' as gender,
        data->>'$.religion' as religion,
        data->>'$.previous_school' as previous_school,
        CAST(data->>'$.un_score' AS DECIMAL(5,2)) as un_score,
        CAST(data->>'$.test_score' AS DECIMAL(5,2)) as test_score,
        CAST(data->>'$.interview_score' AS DECIMAL(5,2)) as interview_score,
        COALESCE(CAST(data->>'$.achievement_points' AS DECIMAL(5,2)), 0) as achievement_points,
        
        -- Final score calculation: UN 30% + Test 40% + Interview 25% + Achievement 5%
        ROUND(
            (CAST(data->>'$.un_score' AS DECIMAL(5,2)) * 0.30) +
            (CAST(data->>'$.test_score' AS DECIMAL(5,2)) * 0.40) +
            (CAST(data->>'$.interview_score' AS DECIMAL(5,2)) * 0.25) +
            (COALESCE(CAST(data->>'$.achievement_points' AS DECIMAL(5,2)), 0) * 0.05),
            2
        ) as final_score,
        
        -- Status dari workflow
        LOWER(COALESCE(workflow_state_name, 'pending')) as admission_status,
        workflow_state_id,
        
        -- Scholarship eligible if final_score >= 90
        (CAST(data->>'$.un_score' AS DECIMAL(5,2)) * 0.30 +
         CAST(data->>'$.test_score' AS DECIMAL(5,2)) * 0.40 +
         CAST(data->>'$.interview_score' AS DECIMAL(5,2)) * 0.25) >= 90 as scholarship_eligible,
        
        submitted_at,
        NOW()
    FROM form_student_registration
    ON DUPLICATE KEY UPDATE
        final_score = VALUES(final_score),
        admission_status = VALUES(admission_status),
        workflow_state_id = VALUES(workflow_state_id),
        scholarship_eligible = VALUES(scholarship_eligible),
        updated_at = NOW();
    
    -- Update ranking
    UPDATE buffer_student_summary
    SET ranking = (
        SELECT COUNT(*) + 1
        FROM buffer_student_summary b2
        WHERE b2.final_score > buffer_student_summary.final_score
    );
    
    -- Update recommended program based on ranking
    UPDATE buffer_student_summary
    SET recommended_program = CASE
        WHEN ranking <= 50 THEN 'IPA'
        WHEN ranking <= 100 THEN 'IPS'
        ELSE 'Bahasa'
    END;
END$$

-- 4.3 Procedure untuk update Monthly Report Buffer
CREATE PROCEDURE sp_update_monthly_report(IN p_form_id VARCHAR(36), IN p_form_name VARCHAR(255))
BEGIN
    DECLARE v_month DATE;
    DECLARE done INT DEFAULT FALSE;
    
    -- Cursor untuk iterate months
    DECLARE month_cursor CURSOR FOR 
        SELECT DISTINCT DATE_FORMAT(submitted_at, '%Y-%m-01') as month
        FROM form_employee_leave
        WHERE form_id = p_form_id OR p_form_id IS NULL;
    
    DECLARE CONTINUE HANDLER FOR NOT FOUND SET done = TRUE;
    
    OPEN month_cursor;
    
    read_loop: LOOP
        FETCH month_cursor INTO v_month;
        IF done THEN
            LEAVE read_loop;
        END IF;
        
        INSERT INTO buffer_monthly_report (
            id, report_month, form_id, form_name,
            total_submissions, completed_submissions,
            pending_submissions, rejected_submissions,
            avg_completion_time_hours,
            breakdown_by_status, breakdown_by_department,
            created_at, updated_at
        )
        SELECT
            UUID(),
            v_month,
            p_form_id,
            p_form_name,
            
            -- Total submissions
            COUNT(*),
            
            -- Completed
            SUM(CASE WHEN workflow_state_name = 'Approved' THEN 1 ELSE 0 END),
            
            -- Pending
            SUM(CASE WHEN workflow_state_name IN ('Submitted', 'Manager Approval', 'HR Approval') THEN 1 ELSE 0 END),
            
            -- Rejected
            SUM(CASE WHEN workflow_state_name = 'Rejected' THEN 1 ELSE 0 END),
            
            -- Avg completion time (hours)
            AVG(
                TIMESTAMPDIFF(HOUR, submitted_at, 
                    COALESCE(completed_at, NOW())
                )
            ),
            
            -- Breakdown by status
            JSON_OBJECT(
                'Draft', SUM(CASE WHEN workflow_state_name = 'Draft' THEN 1 ELSE 0 END),
                'Submitted', SUM(CASE WHEN workflow_state_name = 'Submitted' THEN 1 ELSE 0 END),
                'Approved', SUM(CASE WHEN workflow_state_name = 'Approved' THEN 1 ELSE 0 END),
                'Rejected', SUM(CASE WHEN workflow_state_name = 'Rejected' THEN 1 ELSE 0 END)
            ),
            
            -- Breakdown by department
            JSON_OBJECT(
                'IT', SUM(CASE WHEN data->>'$.department' = 'IT' THEN 1 ELSE 0 END),
                'HR', SUM(CASE WHEN data->>'$.department' = 'HR' THEN 1 ELSE 0 END),
                'Finance', SUM(CASE WHEN data->>'$.department' = 'Finance' THEN 1 ELSE 0 END),
                'Marketing', SUM(CASE WHEN data->>'$.department' = 'Marketing' THEN 1 ELSE 0 END)
            ),
            
            NOW(),
            NOW()
        FROM form_employee_leave
        WHERE DATE_FORMAT(submitted_at, '%Y-%m-01') = v_month
        AND (form_id = p_form_id OR p_form_id IS NULL)
        ON DUPLICATE KEY UPDATE
            total_submissions = VALUES(total_submissions),
            completed_submissions = VALUES(completed_submissions),
            pending_submissions = VALUES(pending_submissions),
            rejected_submissions = VALUES(rejected_submissions),
            avg_completion_time_hours = VALUES(avg_completion_time_hours),
            breakdown_by_status = VALUES(breakdown_by_status),
            breakdown_by_department = VALUES(breakdown_by_department),
            updated_at = NOW();
    
    END LOOP;
    
    CLOSE month_cursor;
END$$

-- 4.4 Procedure untuk update Dashboard Metrics
CREATE PROCEDURE sp_update_dashboard_metrics()
BEGIN
    -- Total submissions today
    INSERT INTO buffer_dashboard_metrics (
        id, metric_key, metric_type, value, period_start, period_end, calculated_at
    ) VALUES (
        UUID(), 'submissions_today', 'counter',
        (SELECT COUNT(*) FROM form_employee_leave WHERE DATE(submitted_at) = CURDATE()),
        CURDATE(), CURDATE(), NOW()
    )
    ON DUPLICATE KEY UPDATE 
        value = VALUES(value),
        calculated_at = NOW();
    
    -- Pending approvals
    INSERT INTO buffer_dashboard_metrics (
        id, metric_key, metric_type, value, period_start, period_end, calculated_at
    ) VALUES (
        UUID(), 'pending_approvals', 'counter',
        (SELECT COUNT(*) FROM form_employee_leave WHERE workflow_state_name IN ('Manager Approval', 'HR Approval')),
        CURDATE(), CURDATE(), NOW()
    )
    ON DUPLICATE KEY UPDATE 
        value = VALUES(value),
        calculated_at = NOW();
    
    -- Average approval time (hours)
    INSERT INTO buffer_dashboard_metrics (
        id, metric_key, metric_type, value, period_start, period_end, calculated_at
    ) VALUES (
        UUID(), 'avg_approval_time', 'gauge',
        (SELECT AVG(TIMESTAMPDIFF(HOUR, submitted_at, completed_at))
         FROM form_employee_leave 
         WHERE completed_at >= DATE_SUB(CURDATE(), INTERVAL 7 DAY)),
        DATE_SUB(CURDATE(), INTERVAL 7 DAY), CURDATE(), NOW()
    )
    ON DUPLICATE KEY UPDATE 
        value = VALUES(value),
        calculated_at = NOW();
    
    -- Approval rate (percentage)
    INSERT INTO buffer_dashboard_metrics (
        id, metric_key, metric_type, value, period_start, period_end, calculated_at
    ) VALUES (
        UUID(), 'approval_rate', 'percentage',
        (SELECT 
            (SUM(CASE WHEN workflow_state_name = 'Approved' THEN 1 ELSE 0 END) / COUNT(*)) * 100
         FROM form_employee_leave 
         WHERE submitted_at >= DATE_SUB(CURDATE(), INTERVAL 30 DAY)),
        DATE_SUB(CURDATE(), INTERVAL 30 DAY), CURDATE(), NOW()
    )
    ON DUPLICATE KEY UPDATE 
        value = VALUES(value),
        calculated_at = NOW();
    
    -- Submissions by department (for chart)
    INSERT INTO buffer_dashboard_metrics (
        id, metric_key, metric_type, breakdown, period_start, period_end, calculated_at
    ) VALUES (
        UUID(), 'submissions_by_department', 'chart',
        (SELECT JSON_ARRAYAGG(
            JSON_OBJECT(
                'label', dept,
                'value', cnt
            )
         ) FROM (
            SELECT 
                data->>'$.department' as dept,
                COUNT(*) as cnt
            FROM form_employee_leave
            WHERE submitted_at >= DATE_SUB(CURDATE(), INTERVAL 30 DAY)
            GROUP BY data->>'$.department'
         ) as dept_data),
        DATE_SUB(CURDATE(), INTERVAL 30 DAY), CURDATE(), NOW()
    )
    ON DUPLICATE KEY UPDATE 
        breakdown = VALUES(breakdown),
        calculated_at = NOW();
    
    -- Submissions trend (last 7 days)
    INSERT INTO buffer_dashboard_metrics (
        id, metric_key, metric_type, breakdown, period_start, period_end, calculated_at
    ) VALUES (
        UUID(), 'submissions_trend_7d', 'chart',
        (SELECT JSON_ARRAYAGG(
            JSON_OBJECT(
                'date', DATE(submitted_at),
                'count', COUNT(*)
            )
         ) FROM (
            SELECT DATE(submitted_at) as submitted_at
            FROM form_employee_leave
            WHERE submitted_at >= DATE_SUB(CURDATE(), INTERVAL 7 DAY)
            GROUP BY DATE(submitted_at)
            ORDER BY DATE(submitted_at)
         ) as daily_data),
        DATE_SUB(CURDATE(), INTERVAL 7 DAY), CURDATE(), NOW()
    )
    ON DUPLICATE KEY UPDATE 
        breakdown = VALUES(breakdown),
        calculated_at = NOW();
END$$

DELIMITER ;

-- =====================================================
-- 5. EXAMPLE DATA FOR BUFFER TABLES
-- =====================================================

-- 5.1 Employee Summary Buffer Data
INSERT INTO buffer_employee_summary (
    id, employee_id, employee_name, department, position,
    total_leave_days_year, annual_leave_remaining, sick_leave_days_year,
    last_leave_date, last_leave_type,
    attendance_rate, total_late_days, total_absent_days,
    performance_score, performance_period, kpi_achievement,
    overall_score, performance_category, last_submission_at
) VALUES 
(
    'buf_emp_001',
    'EMP001',
    'John Doe',
    'IT',
    'Senior Developer',
    5,  -- total_leave_days_year
    7,  -- annual_leave_remaining (12 - 5)
    2,  -- sick_leave_days_year
    '2024-03-01',
    'Annual Leave (Cuti Tahunan)',
    95.50,  -- attendance_rate
    3,  -- total_late_days
    1,  -- total_absent_days
    85.50,  -- performance_score
    'Q1 2024',
    88.00,  -- kpi_achievement
    87.25,  -- overall_score
    'Excellent',
    NOW() - INTERVAL 5 DAY
),
(
    'buf_emp_002',
    'EMP002',
    'Jane Smith',
    'HR',
    'HR Manager',
    3,
    9,
    1,
    '2024-02-25',
    'Sick Leave (Cuti Sakit)',
    98.00,
    1,
    0,
    92.00,
    'Q1 2024',
    94.50,
    93.50,
    'Excellent',
    NOW() - INTERVAL 10 DAY
),
(
    'buf_emp_003',
    'EMP003',
    'Bob Johnson',
    'Finance',
    'Accountant',
    8,
    4,
    3,
    '2024-03-05',
    'Annual Leave (Cuti Tahunan)',
    92.00,
    5,
    2,
    78.50,
    'Q1 2024',
    76.00,
    77.25,
    'Good',
    NOW() - INTERVAL 2 DAY
),
(
    'buf_emp_004',
    'EMP004',
    'Alice Williams',
    'Marketing',
    'Marketing Specialist',
    2,
    10,
    0,
    '2024-02-20',
    'Annual Leave (Cuti Tahunan)',
    99.00,
    0,
    0,
    95.00,
    'Q1 2024',
    97.50,
    96.25,
    'Excellent',
    NOW() - INTERVAL 15 DAY
),
(
    'buf_emp_005',
    'EMP005',
    'Charlie Brown',
    'IT',
    'Junior Developer',
    4,
    8,
    2,
    '2024-03-03',
    'Sick Leave (Cuti Sakit)',
    94.00,
    4,
    1,
    72.50,
    'Q1 2024',
    70.00,
    71.25,
    'Fair',
    NOW() - INTERVAL 3 DAY
);

-- 5.2 Student Summary Buffer Data
INSERT INTO buffer_student_summary (
    id, student_name, email, phone, nisn, birth_date, gender,
    religion, previous_school, un_score, test_score,
    interview_score, achievement_points, final_score,
    ranking, recommended_program, admission_status,
    workflow_state_id, scholarship_eligible, submitted_at, completed_at
) VALUES 
(
    'buf_std_001',
    'Ahmad Rizki',
    'ahmad.rizki@email.com',
    '081234567890',
    '1234567890',
    '2008-05-15',
    'Laki-laki',
    'Islam',
    'SMP Negeri 1 Jakarta',
    88.50,  -- UN score
    85.00,  -- Test score
    90.00,  -- Interview score
    10.00,  -- Achievement points
    87.38,  -- Final score: (88.5*0.3) + (85*0.4) + (90*0.25) + (10*0.05)
    5,  -- ranking
    'IPA',
    'Accepted',
    'ws_student_009',
    TRUE,  -- scholarship_eligible
    NOW() - INTERVAL 30 DAY,
    NOW() - INTERVAL 25 DAY
),
(
    'buf_std_002',
    'Siti Nurhaliza',
    'siti.nur@email.com',
    '081234567891',
    '1234567891',
    '2008-08-20',
    'Perempuan',
    'Islam',
    'SMP Negeri 2 Bandung',
    92.00,
    94.50,
    96.00,
    15.00,
    93.98,
    1,
    'IPA',
    'Accepted',
    'ws_student_009',
    TRUE,
    NOW() - INTERVAL 35 DAY,
    NOW() - INTERVAL 30 DAY
),
(
    'buf_std_003',
    'Budi Santoso',
    'budi.santoso@email.com',
    '081234567892',
    '1234567892',
    '2008-03-10',
    'Laki-laki',
    'Kristen Protestan',
    'SMP Negeri 3 Surabaya',
    85.00,
    82.50,
    88.00,
    5.00,
    84.65,
    12,
    'IPA',
    'Accepted',
    'ws_student_009',
    FALSE,
    NOW() - INTERVAL 32 DAY,
    NOW() - INTERVAL 27 DAY
),
(
    'buf_std_004',
    'Dewi Lestari',
    'dewi.lestari@email.com',
    '081234567893',
    '1234567893',
    '2008-11-05',
    'Perempuan',
    'Hindu',
    'SMP Negeri 1 Yogyakarta',
    78.50,
    75.00,
    80.00,
    0.00,
    77.55,
    45,
    'IPS',
    'Waitlist',
    'ws_student_011',
    FALSE,
    NOW() - INTERVAL 28 DAY,
    NOW() - INTERVAL 20 DAY
),
(
    'buf_std_005',
    'Eko Prasetyo',
    'eko.prasetyo@email.com',
    '081234567894',
    '1234567894',
    '2008-07-18',
    'Laki-laki',
    'Islam',
    'SMP Negeri 5 Semarang',
    72.00,
    68.50,
    70.00,
    0.00,
    70.13,
    78,
    'Bahasa',
    'Rejected',
    'ws_student_010',
    FALSE,
    NOW() - INTERVAL 25 DAY,
    NOW() - INTERVAL 15 DAY
);

-- 5.3 Monthly Report Buffer Data
INSERT INTO buffer_monthly_report (
    id, report_month, form_id, form_name,
    total_submissions, completed_submissions,
    pending_submissions, rejected_submissions,
    avg_completion_time_hours, min_completion_time_hours,
    max_completion_time_hours, conversion_rate,
    breakdown_by_status, breakdown_by_department,
    created_at
) VALUES 
(
    UUID(),
    '2024-01-01',
    'form_leave_standalone_001',
    'Employee Leave Request',
    45,  -- total_submissions
    38,  -- completed
    5,   -- pending
    2,   -- rejected
    28.50,  -- avg_completion_time_hours
    4.00,   -- min
    120.00, -- max
    84.44,  -- conversion_rate (38/45 * 100)
    '{"Draft": 0, "Submitted": 5, "Approved": 38, "Rejected": 2}',
    '{"IT": 15, "HR": 8, "Finance": 10, "Marketing": 7, "Operations": 5}',
    NOW() - INTERVAL 60 DAY
),
(
    UUID(),
    '2024-02-01',
    'form_leave_standalone_001',
    'Employee Leave Request',
    52,
    45,
    5,
    2,
    26.30,
    3.50,
    96.00,
    86.54,
    '{"Draft": 0, "Submitted": 5, "Approved": 45, "Rejected": 2}',
    '{"IT": 18, "HR": 10, "Finance": 12, "Marketing": 8, "Operations": 4}',
    NOW() - INTERVAL 30 DAY
),
(
    UUID(),
    '2024-03-01',
    'form_leave_standalone_001',
    'Employee Leave Request',
    38,
    30,
    6,
    2,
    24.80,
    2.00,
    72.00,
    78.95,
    '{"Draft": 0, "Submitted": 6, "Approved": 30, "Rejected": 2}',
    '{"IT": 12, "HR": 8, "Finance": 8, "Marketing": 6, "Operations": 4}',
    NOW()
);

-- 5.4 Dashboard Metrics Buffer Data
INSERT INTO buffer_dashboard_metrics (
    id, metric_key, metric_type, value, value_text,
    form_id, period_start, period_end,
    breakdown, previous_value, change_percentage, trend,
    calculated_at, expires_at
) VALUES 
(
    UUID(),
    'submissions_today',
    'counter',
    12,
    NULL,
    'form_leave_standalone_001',
    CURDATE(),
    CURDATE(),
    NULL,
    10,
    20.00,
    'up',
    NOW(),
    NOW() + INTERVAL 1 HOUR
),
(
    UUID(),
    'pending_approvals',
    'counter',
    8,
    NULL,
    'form_leave_standalone_001',
    CURDATE(),
    CURDATE(),
    NULL,
    12,
    -33.33,
    'down',
    NOW(),
    NOW() + INTERVAL 1 HOUR
),
(
    UUID(),
    'avg_approval_time',
    'gauge',
    26.50,
    'hours',
    'form_leave_standalone_001',
    DATE_SUB(CURDATE(), INTERVAL 7 DAY),
    CURDATE(),
    NULL,
    28.00,
    -5.36,
    'down',
    NOW(),
    NOW() + INTERVAL 1 HOUR
),
(
    UUID(),
    'approval_rate',
    'percentage',
    86.50,
    NULL,
    'form_leave_standalone_001',
    DATE_SUB(CURDATE(), INTERVAL 30 DAY),
    CURDATE(),
    NULL,
    84.00,
    2.98,
    'up',
    NOW(),
    NOW() + INTERVAL 1 HOUR
),
(
    UUID(),
    'submissions_by_department',
    'chart',
    NULL,
    NULL,
    'form_leave_standalone_001',
    DATE_SUB(CURDATE(), INTERVAL 30 DAY),
    CURDATE(),
    '[
        {"label": "IT", "value": 18},
        {"label": "HR", "value": 10},
        {"label": "Finance", "value": 12},
        {"label": "Marketing", "value": 8},
        {"label": "Operations", "value": 4}
    ]',
    NULL,
    NULL,
    NULL,
    NOW(),
    NOW() + INTERVAL 1 HOUR
),
(
    UUID(),
    'submissions_trend_7d',
    'chart',
    NULL,
    NULL,
    'form_leave_standalone_001',
    DATE_SUB(CURDATE(), INTERVAL 7 DAY),
    CURDATE(),
    '[
        {"date": "2024-03-15", "count": 5},
        {"date": "2024-03-16", "count": 3},
        {"date": "2024-03-17", "count": 2},
        {"date": "2024-03-18", "count": 8},
        {"date": "2024-03-19", "count": 6},
        {"date": "2024-03-20", "count": 4},
        {"date": "2024-03-21", "count": 5}
    ]',
    NULL,
    NULL,
    NULL,
    NOW(),
    NOW() + INTERVAL 1 HOUR
);

-- 5.5 Chart Data Buffer
INSERT INTO reporting_chart_data (
    id, chart_id, chart_type, title, description,
    x_axis_label, y_axis_label, data_points,
    filters, period_start, period_end,
    created_at, expires_at
) VALUES 
(
    UUID(),
    'leave_submissions_by_month',
    'bar',
    'Leave Submissions by Month',
    'Total leave submissions per month in 2024',
    'Month',
    'Submissions',
    '{
        "labels": ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"],
        "datasets": [
            {
                "label": "2024",
                "data": [45, 52, 38, 0, 0, 0, 0, 0, 0, 0, 0, 0],
                "backgroundColor": "rgba(54, 162, 235, 0.5)",
                "borderColor": "rgba(54, 162, 235, 1)",
                "borderWidth": 1
            }
        ]
    }',
    '{"form_id": "form_leave_standalone_001"}',
    '2024-01-01',
    '2024-12-31',
    NOW(),
    NOW() + INTERVAL 24 HOUR
),
(
    UUID(),
    'leave_by_department',
    'pie',
    'Leave Submissions by Department',
    'Distribution of leave submissions by department',
    'Department',
    'Count',
    '{
        "labels": ["IT", "HR", "Finance", "Marketing", "Operations"],
        "datasets": [
            {
                "data": [18, 10, 12, 8, 4],
                "backgroundColor": [
                    "rgba(255, 99, 132, 0.5)",
                    "rgba(54, 162, 235, 0.5)",
                    "rgba(255, 206, 86, 0.5)",
                    "rgba(75, 192, 192, 0.5)",
                    "rgba(153, 102, 255, 0.5)"
                ],
                "borderColor": [
                    "rgba(255, 99, 132, 1)",
                    "rgba(54, 162, 235, 1)",
                    "rgba(255, 206, 86, 1)",
                    "rgba(75, 192, 192, 1)",
                    "rgba(153, 102, 255, 1)"
                ],
                "borderWidth": 1
            }
        ]
    }',
    '{"form_id": "form_leave_standalone_001", "period": "last_30_days"}',
    DATE_SUB(CURDATE(), INTERVAL 30 DAY),
    CURDATE(),
    NOW(),
    NOW() + INTERVAL 24 HOUR
),
(
    UUID(),
    'approval_timeline',
    'line',
    'Approval Timeline Trend',
    'Average approval time over the last 7 days',
    'Date',
    'Hours',
    '{
        "labels": ["Day 1", "Day 2", "Day 3", "Day 4", "Day 5", "Day 6", "Day 7"],
        "datasets": [
            {
                "label": "Avg Approval Time (hours)",
                "data": [32, 28, 30, 25, 27, 24, 26],
                "fill": false,
                "borderColor": "rgba(75, 192, 192, 1)",
                "tension": 0.1
            }
        ]
    }',
    '{"form_id": "form_leave_standalone_001"}',
    DATE_SUB(CURDATE(), INTERVAL 7 DAY),
    CURDATE(),
    NOW(),
    NOW() + INTERVAL 24 HOUR
),
(
    UUID(),
    'student_scores_distribution',
    'scatter',
    'Student Scores Distribution',
    'UN Score vs Test Score vs Final Score',
    'UN Score',
    'Test Score',
    '{
        "datasets": [
            {
                "label": "Accepted Students",
                "data": [
                    {"x": 88.5, "y": 85.0, "r": 10, "name": "Ahmad Rizki"},
                    {"x": 92.0, "y": 94.5, "r": 10, "name": "Siti Nurhaliza"},
                    {"x": 85.0, "y": 82.5, "r": 10, "name": "Budi Santoso"}
                ],
                "backgroundColor": "rgba(75, 192, 192, 0.5)"
            },
            {
                "label": "Waitlist",
                "data": [
                    {"x": 78.5, "y": 75.0, "r": 10, "name": "Dewi Lestari"}
                ],
                "backgroundColor": "rgba(255, 206, 86, 0.5)"
            },
            {
                "label": "Rejected",
                "data": [
                    {"x": 72.0, "y": 68.5, "r": 10, "name": "Eko Prasetyo"}
                ],
                "backgroundColor": "rgba(255, 99, 132, 0.5)"
            }
        ]
    }',
    '{"form_id": "form_student_registration_002"}',
    '2024-01-01',
    CURDATE(),
    NOW(),
    NOW() + INTERVAL 24 HOUR
);

-- =====================================================
-- 6. VIEWS FOR EASY QUERYING
-- =====================================================

-- View untuk Employee Summary
CREATE OR REPLACE VIEW view_employee_summary AS
SELECT 
    id,
    employee_id,
    employee_name,
    department,
    position,
    total_leave_days_year,
    annual_leave_remaining,
    sick_leave_days_year,
    last_leave_date,
    last_leave_type,
    attendance_rate,
    total_late_days,
    total_absent_days,
    performance_score,
    performance_period,
    kpi_achievement,
    overall_score,
    performance_category,
    last_submission_at,
    updated_at
FROM buffer_employee_summary
ORDER BY overall_score DESC;

-- View untuk Student Summary dengan Ranking
CREATE OR REPLACE VIEW view_student_summary AS
SELECT 
    id,
    student_name,
    email,
    phone,
    nisn,
    birth_date,
    gender,
    religion,
    previous_school,
    un_score,
    test_score,
    interview_score,
    achievement_points,
    final_score,
    ranking,
    recommended_program,
    admission_status,
    workflow_state_id,
    scholarship_eligible,
    submitted_at,
    completed_at,
    updated_at
FROM buffer_student_summary
ORDER BY ranking ASC;

-- View untuk Monthly Report
CREATE OR REPLACE VIEW view_monthly_report AS
SELECT 
    id,
    report_month,
    form_id,
    form_name,
    total_submissions,
    completed_submissions,
    pending_submissions,
    rejected_submissions,
    avg_completion_time_hours,
    conversion_rate,
    breakdown_by_status,
    breakdown_by_department,
    created_at,
    updated_at
FROM buffer_monthly_report
ORDER BY report_month DESC;

-- View untuk Dashboard Metrics
CREATE OR REPLACE VIEW view_dashboard_metrics AS
SELECT 
    id,
    metric_key,
    metric_type,
    value,
    value_text,
    breakdown,
    previous_value,
    change_percentage,
    trend,
    calculated_at,
    expires_at
FROM buffer_dashboard_metrics
WHERE expires_at IS NULL OR expires_at > NOW()
ORDER BY metric_key;

-- View untuk Chart Data
CREATE OR REPLACE VIEW view_chart_data AS
SELECT 
    id,
    chart_id,
    chart_type,
    title,
    description,
    x_axis_label,
    y_axis_label,
    data_points,
    period_start,
    period_end,
    created_at,
    expires_at
FROM reporting_chart_data
WHERE expires_at IS NULL OR expires_at > NOW()
ORDER BY chart_id;

-- =====================================================
-- 7. SCHEDULED EVENTS (Auto-refresh buffer)
-- =====================================================

-- Enable event scheduler
SET GLOBAL event_scheduler = ON;

-- Event untuk update employee summary setiap hari jam 1 pagi
CREATE EVENT IF NOT EXISTS event_update_employee_summary
ON SCHEDULE EVERY 1 DAY
STARTS CURRENT_DATE + INTERVAL 1 DAY
DO
BEGIN
    CALL sp_update_employee_summary();
END;

-- Event untuk update student summary setiap hari jam 2 pagi
CREATE EVENT IF NOT EXISTS event_update_student_summary
ON SCHEDULE EVERY 1 DAY
STARTS CURRENT_DATE + INTERVAL 1 DAY + INTERVAL 1 HOUR
DO
BEGIN
    CALL sp_update_student_summary();
END;

-- Event untuk update monthly report setiap tanggal 1
CREATE EVENT IF NOT EXISTS event_update_monthly_report
ON SCHEDULE EVERY 1 MONTH
STARTS DATE_FORMAT(CURRENT_DATE + INTERVAL 1 MONTH, '%Y-%m-01')
DO
BEGIN
    CALL sp_update_monthly_report(NULL, NULL);
END;

-- Event untuk update dashboard metrics setiap 15 menit
CREATE EVENT IF NOT EXISTS event_update_dashboard_metrics
ON SCHEDULE EVERY 15 MINUTE
STARTS CURRENT_DATE
DO
BEGIN
    CALL sp_update_dashboard_metrics();
END;

-- =====================================================
-- 8. QUERY EXAMPLES
-- =====================================================

-- Query 1: Get employee summary untuk datatable
-- SELECT * FROM view_employee_summary WHERE department = 'IT' LIMIT 10;

-- Query 2: Get student ranking
-- SELECT student_name, final_score, ranking, recommended_program, admission_status FROM view_student_summary WHERE ranking <= 20;

-- Query 3: Get monthly trend
-- SELECT report_month, total_submissions, completed_submissions, conversion_rate FROM view_monthly_report WHERE form_name = 'Employee Leave Request' ORDER BY report_month DESC LIMIT 12;

-- Query 4: Get dashboard metrics
-- SELECT metric_key, value, trend, change_percentage FROM view_dashboard_metrics WHERE metric_type = 'counter';

-- Query 5: Get chart data
-- SELECT chart_id, chart_type, title, data_points FROM view_chart_data WHERE chart_type = 'bar';

-- Query 6: Get employee performance category distribution
-- SELECT performance_category, COUNT(*) as count FROM buffer_employee_summary GROUP BY performance_category;

-- Query 7: Get admission statistics
-- SELECT admission_status, COUNT(*) as count, AVG(final_score) as avg_score FROM buffer_student_summary GROUP BY admission_status;
