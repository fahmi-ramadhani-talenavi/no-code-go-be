package database

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/remake/shared/config"
	"github.com/remake/shared/pb"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

// Database wraps the sql.DB connection
type Database struct {
	DB *sql.DB
}

// New creates a new database connection based on config
func New(cfg config.DatabaseConfig) (*Database, error) {
	dsn, err := buildDSN(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to build DSN: %w", err)
	}

	db, err := sql.Open(cfg.Driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Database{DB: db}, nil
}

// buildDSN builds the connection string based on driver
func buildDSN(cfg config.DatabaseConfig) (string, error) {
	switch cfg.Driver {
	case "postgres":
		return buildPostgresDSN(cfg), nil
	case "mysql":
		return buildMySQLDSN(cfg), nil
	default:
		return "", fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}
}

// buildPostgresDSN builds PostgreSQL connection string
func buildPostgresDSN(cfg config.DatabaseConfig) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.SSLMode,
	)
}

// buildMySQLDSN builds MySQL connection string
func buildMySQLDSN(cfg config.DatabaseConfig) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=Local&charset=utf8mb4&interpolateParams=true",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
	)
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.DB.Close()
}

// Health checks database connectivity
func (d *Database) Health() error {
	return d.DB.Ping()
}

// Migrate runs database migrations for system tables
func (d *Database) Migrate(driver string) error {
	migrations := getSystemMigrations(driver)

	for _, migration := range migrations {
		if _, err := d.DB.Exec(migration); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}

// CreateFormTable creates a physical table for a published form
func (d *Database) CreateFormTable(driver string, form *pb.Form) error {
	tableName := form.TableName
	if tableName == "" {
		tableName = "form_" + form.Id
	}

	var createSQL string
	var err error

	switch driver {
	case "postgres":
		createSQL, err = buildPostgresCreateTable(form)
	case "mysql":
		createSQL, err = buildMySQLCreateTable(form)
	default:
		return fmt.Errorf("unsupported database driver: %s", driver)
	}

	if err != nil {
		return err
	}

	_, err = d.DB.Exec(createSQL)
	if err != nil {
		return fmt.Errorf("failed to create form table: %w", err)
	}

	return nil
}

// DropFormTable drops a form's physical table
func (d *Database) DropFormTable(driver string, tableName string) error {
	query := fmt.Sprintf("DROP TABLE IF EXISTS %s", d.quoteIdentifier(driver, tableName))
	_, err := d.DB.Exec(query)
	return err
}

// AlterFormTable modifies an existing form table (add/remove columns)
func (d *Database) AlterFormTable(driver string, form *pb.Form, addedFields, removedFields []*pb.Field) error {
	tableName := form.TableName

	// Add new columns
	for _, field := range addedFields {
		var alterSQL string
		var err error

		switch driver {
		case "postgres":
			alterSQL, err = buildPostgresAddColumn(tableName, field)
		case "mysql":
			alterSQL, err = buildMySQLAddColumn(tableName, field)
		}

		if err != nil {
			return err
		}

		if _, err := d.DB.Exec(alterSQL); err != nil {
			return fmt.Errorf("failed to add column %s: %w", field.Name, err)
		}
	}

	// Drop removed columns
	for _, field := range removedFields {
		query := fmt.Sprintf(
			"ALTER TABLE %s DROP COLUMN %s",
			d.quoteIdentifier(driver, tableName),
			d.quoteIdentifier(driver, field.Name),
		)

		if _, err := d.DB.Exec(query); err != nil {
			return fmt.Errorf("failed to drop column %s: %w", field.Name, err)
		}
	}

	return nil
}

// InsertSubmission inserts data into a form's physical table
func (d *Database) InsertSubmission(driver string, tableName string, data map[string]interface{}) (string, error) {
	id := generateID()
	now := time.Now()

	// Add system fields
	data["id"] = id
	data["created_at"] = now
	data["updated_at"] = now

	var columns []string
	var placeholders []string
	var values []interface{}
	i := 1

	for name, value := range data {
		columns = append(columns, d.quoteIdentifier(driver, name))
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		values = append(values, value)
		i++
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) RETURNING id",
		d.quoteIdentifier(driver, tableName),
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	if driver == "mysql" {
		// MySQL uses ? as placeholder
		for j := range placeholders {
			placeholders[j] = "?"
		}
		query = fmt.Sprintf(
			"INSERT INTO %s (%s) VALUES (%s)",
			d.quoteIdentifier(driver, tableName),
			strings.Join(columns, ", "),
			strings.Join(placeholders, ", "),
		)
	}

	var err error
	if driver == "postgres" {
		err = d.DB.QueryRow(query, values...).Scan(&id)
	} else {
		_, err = d.DB.Exec(query, values...)
	}

	if err != nil {
		return "", fmt.Errorf("failed to insert submission: %w", err)
	}

	return id, nil
}

// GetSubmissions retrieves submissions from a form's physical table
func (d *Database) GetSubmissions(driver string, tableName string, limit, offset int) ([]map[string]interface{}, int64, error) {
	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s", d.quoteIdentifier(driver, tableName))
	var total int64
	err := d.DB.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count submissions: %w", err)
	}

	// Get data
	query := fmt.Sprintf(
		"SELECT * FROM %s ORDER BY created_at DESC LIMIT %d OFFSET %d",
		d.quoteIdentifier(driver, tableName),
		limit,
		offset,
	)

	rows, err := d.DB.Query(query)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query submissions: %w", err)
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	results := make([]map[string]interface{}, 0)

	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, 0, err
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		results = append(results, row)
	}

	return results, total, nil
}

// quoteIdentifier quotes a table or column name based on driver
func (d *Database) quoteIdentifier(driver, identifier string) string {
	if driver == "postgres" {
		return fmt.Sprintf("\"%s\"", identifier)
	}
	return fmt.Sprintf("`%s`", identifier)
}

// buildPostgresCreateTable builds CREATE TABLE statement for PostgreSQL
func buildPostgresCreateTable(form *pb.Form) (string, error) {
	tableName := form.TableName
	if tableName == "" {
		tableName = "form_" + form.Id
	}

	var columns []string

	// Add system columns
	columns = append(columns, `"id" VARCHAR(36) PRIMARY KEY`)
	columns = append(columns, `"created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP`)
	columns = append(columns, `"updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP`)

	if form.Workflow != nil && form.Workflow.Enabled {
		columns = append(columns, `"workflow_state_id" VARCHAR(36)`)
		columns = append(columns, `"submitted_by" VARCHAR(255)`)
		columns = append(columns, `"submitted_at" TIMESTAMP WITH TIME ZONE`)
	}

	// Add form fields as columns
	for _, field := range form.Fields {
		if field.IsSystem {
			continue
		}

		colDef, err := postgresColumnType(field)
		if err != nil {
			return "", err
		}
		columns = append(columns, colDef)
	}

	return fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (%s)`, tableName, strings.Join(columns, ", ")), nil
}

// postgresColumnType returns PostgreSQL column definition for a field
func postgresColumnType(field *pb.Field) (string, error) {
	var colType string
	var constraints []string

	switch field.Type {
	case pb.FieldType_FIELD_TYPE_TEXT, pb.FieldType_FIELD_TYPE_EMAIL, pb.FieldType_FIELD_TYPE_PHONE:
		maxLen := field.MaxLength
		if maxLen == 0 {
			maxLen = 255
		}
		colType = fmt.Sprintf("VARCHAR(%d)", maxLen)
	case pb.FieldType_FIELD_TYPE_TEXTAREA:
		colType = "TEXT"
	case pb.FieldType_FIELD_TYPE_NUMBER, pb.FieldType_FIELD_TYPE_INTEGER:
		colType = "INTEGER"
	case pb.FieldType_FIELD_TYPE_DECIMAL:
		precision := field.Precision
		scale := field.Scale
		if precision == 0 {
			precision = 10
		}
		if scale == 0 {
			scale = 2
		}
		colType = fmt.Sprintf("DECIMAL(%d,%d)", precision, scale)
	case pb.FieldType_FIELD_TYPE_BOOLEAN:
		colType = "BOOLEAN"
	case pb.FieldType_FIELD_TYPE_DATE:
		colType = "DATE"
	case pb.FieldType_FIELD_TYPE_DATETIME:
		colType = "TIMESTAMP WITH TIME ZONE"
	case pb.FieldType_FIELD_TYPE_TIME:
		colType = "TIME"
	case pb.FieldType_FIELD_TYPE_SELECT, pb.FieldType_FIELD_TYPE_RADIO, pb.FieldType_FIELD_TYPE_CHECKBOX:
		colType = "VARCHAR(255)"
	case pb.FieldType_FIELD_TYPE_MULTI_SELECT, pb.FieldType_FIELD_TYPE_JSON:
		colType = "JSONB"
	case pb.FieldType_FIELD_TYPE_FILE:
		colType = "JSONB" // Store file metadata as JSON
	default:
		colType = "TEXT"
	}

	if !field.Required {
		constraints = append(constraints, "NULL")
	} else {
		constraints = append(constraints, "NOT NULL")
	}

	if field.DefaultValue != "" {
		constraints = append(constraints, fmt.Sprintf("DEFAULT '%s'", field.DefaultValue))
	}

	if field.Unique {
		constraints = append(constraints, "UNIQUE")
	}

	colDef := fmt.Sprintf(`"%s" %s %s`, field.Name, colType, strings.Join(constraints, " "))

	return colDef, nil
}

// buildMySQLCreateTable builds CREATE TABLE statement for MySQL
func buildMySQLCreateTable(form *pb.Form) (string, error) {
	tableName := form.TableName
	if tableName == "" {
		tableName = "form_" + form.Id
	}

	var columns []string

	// Add system columns
	columns = append(columns, "`id` VARCHAR(36) PRIMARY KEY")
	columns = append(columns, "`created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
	columns = append(columns, "`updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP")

	if form.Workflow != nil && form.Workflow.Enabled {
		columns = append(columns, "`workflow_state_id` VARCHAR(36)")
		columns = append(columns, "`submitted_by` VARCHAR(255)")
		columns = append(columns, "`submitted_at` TIMESTAMP NULL")
	}

	// Add form fields as columns
	for _, field := range form.Fields {
		if field.IsSystem {
			continue
		}

		colDef, err := mysqlColumnType(field)
		if err != nil {
			return "", err
		}
		columns = append(columns, colDef)
	}

	return fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (%s) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci",
		tableName,
		strings.Join(columns, ", "),
	), nil
}

// mysqlColumnType returns MySQL column definition for a field
func mysqlColumnType(field *pb.Field) (string, error) {
	var colType string
	var constraints []string

	switch field.Type {
	case pb.FieldType_FIELD_TYPE_TEXT, pb.FieldType_FIELD_TYPE_EMAIL, pb.FieldType_FIELD_TYPE_PHONE:
		maxLen := field.MaxLength
		if maxLen == 0 {
			maxLen = 255
		}
		colType = fmt.Sprintf("VARCHAR(%d)", maxLen)
	case pb.FieldType_FIELD_TYPE_TEXTAREA:
		colType = "TEXT"
	case pb.FieldType_FIELD_TYPE_NUMBER, pb.FieldType_FIELD_TYPE_INTEGER:
		colType = "INT"
	case pb.FieldType_FIELD_TYPE_DECIMAL:
		precision := field.Precision
		scale := field.Scale
		if precision == 0 {
			precision = 10
		}
		if scale == 0 {
			scale = 2
		}
		colType = fmt.Sprintf("DECIMAL(%d,%d)", precision, scale)
	case pb.FieldType_FIELD_TYPE_BOOLEAN:
		colType = "TINYINT(1)"
	case pb.FieldType_FIELD_TYPE_DATE:
		colType = "DATE"
	case pb.FieldType_FIELD_TYPE_DATETIME:
		colType = "DATETIME"
	case pb.FieldType_FIELD_TYPE_TIME:
		colType = "TIME"
	case pb.FieldType_FIELD_TYPE_SELECT, pb.FieldType_FIELD_TYPE_RADIO, pb.FieldType_FIELD_TYPE_CHECKBOX:
		colType = "VARCHAR(255)"
	case pb.FieldType_FIELD_TYPE_MULTI_SELECT, pb.FieldType_FIELD_TYPE_JSON:
		colType = "JSON"
	case pb.FieldType_FIELD_TYPE_FILE:
		colType = "JSON"
	default:
		colType = "TEXT"
	}

	if !field.Required {
		constraints = append(constraints, "NULL")
	} else {
		constraints = append(constraints, "NOT NULL")
	}

	if field.DefaultValue != "" {
		constraints = append(constraints, fmt.Sprintf("DEFAULT '%s'", field.DefaultValue))
	}

	if field.Unique {
		constraints = append(constraints, "UNIQUE")
	}

	colDef := fmt.Sprintf("`%s` %s %s", field.Name, colType, strings.Join(constraints, " "))

	return colDef, nil
}

// buildPostgresAddColumn builds ALTER TABLE ADD COLUMN for PostgreSQL
func buildPostgresAddColumn(tableName string, field *pb.Field) (string, error) {
	colDef, err := postgresColumnType(field)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s`, tableName, colDef), nil
}

// buildMySQLAddColumn builds ALTER TABLE ADD COLUMN for MySQL
func buildMySQLAddColumn(tableName string, field *pb.Field) (string, error) {
	colDef, err := mysqlColumnType(field)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", tableName, colDef), nil
}

// CreateIndex creates an index on a column
func (d *Database) CreateIndex(driver, tableName, columnName string) error {
	indexName := fmt.Sprintf("idx_%s_%s", tableName, columnName)
	query := fmt.Sprintf(
		"CREATE INDEX IF NOT EXISTS %s ON %s (%s)",
		d.quoteIdentifier(driver, indexName),
		d.quoteIdentifier(driver, tableName),
		d.quoteIdentifier(driver, columnName),
	)
	_, err := d.DB.Exec(query)
	return err
}

// getSystemMigrations returns SQL migrations for system tables
func getSystemMigrations(driver string) []string {
	switch driver {
	case "postgres":
		return postgresSystemMigrations
	case "mysql":
		return mysqlSystemMigrations
	default:
		return []string{}
	}
}

var postgresSystemMigrations = []string{
	`CREATE TABLE IF NOT EXISTS forms (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		table_name VARCHAR(255),
		description TEXT,
		version VARCHAR(20) DEFAULT '1.0.0',
		status VARCHAR(50) DEFAULT 'draft',
		is_multi_step BOOLEAN DEFAULT false,
		steps JSONB DEFAULT '[]',
		fields JSONB DEFAULT '[]',
		settings JSONB DEFAULT '{}',
		workflow JSONB DEFAULT '{}',
		created_by VARCHAR(255),
		updated_by VARCHAR(255),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		published_at TIMESTAMP WITH TIME ZONE
	)`,

	`CREATE TABLE IF NOT EXISTS submissions (
		id VARCHAR(36) PRIMARY KEY,
		form_id VARCHAR(36) NOT NULL,
		form_name VARCHAR(255),
		status VARCHAR(50) DEFAULT 'draft',
		current_step INTEGER DEFAULT 0,
		data JSONB DEFAULT '{}',
		workflow_state_id VARCHAR(36),
		submitted_by VARCHAR(255),
		assigned_to VARCHAR(255),
		submitted_at TIMESTAMP WITH TIME ZONE,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		completed_at TIMESTAMP WITH TIME ZONE
	)`,

	`CREATE INDEX IF NOT EXISTS idx_submissions_form_id ON submissions(form_id)`,
	`CREATE INDEX IF NOT EXISTS idx_submissions_status ON submissions(status)`,

	`CREATE TABLE IF NOT EXISTS reports (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		type VARCHAR(50),
		form_id VARCHAR(36),
		form_ids JSONB DEFAULT '[]',
		config JSONB DEFAULT '{}',
		schedule JSONB DEFAULT '{}',
		is_active BOOLEAN DEFAULT true,
		created_by VARCHAR(255),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	)`,

	`CREATE TABLE IF NOT EXISTS dashboards (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		widgets JSONB DEFAULT '[]',
		created_by VARCHAR(255),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	)`,
}

var mysqlSystemMigrations = []string{
	`CREATE TABLE IF NOT EXISTS forms (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		table_name VARCHAR(255),
		description TEXT,
		version VARCHAR(20) DEFAULT '1.0.0',
		status VARCHAR(50) DEFAULT 'draft',
		is_multi_step BOOLEAN DEFAULT false,
		steps JSON DEFAULT (JSON_ARRAY()),
		fields JSON DEFAULT (JSON_ARRAY()),
		settings JSON DEFAULT (JSON_OBJECT()),
		workflow JSON DEFAULT (JSON_OBJECT()),
		created_by VARCHAR(255),
		updated_by VARCHAR(255),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		published_at TIMESTAMP NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

	`CREATE TABLE IF NOT EXISTS submissions (
		id VARCHAR(36) PRIMARY KEY,
		form_id VARCHAR(36) NOT NULL,
		form_name VARCHAR(255),
		status VARCHAR(50) DEFAULT 'draft',
		current_step INTEGER DEFAULT 0,
		data JSON DEFAULT (JSON_OBJECT()),
		workflow_state_id VARCHAR(36),
		submitted_by VARCHAR(255),
		assigned_to VARCHAR(255),
		submitted_at TIMESTAMP NULL,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		completed_at TIMESTAMP NULL,
		INDEX idx_submissions_form_id (form_id),
		INDEX idx_submissions_status (status)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

	`CREATE TABLE IF NOT EXISTS reports (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		type VARCHAR(50),
		form_id VARCHAR(36),
		form_ids JSON DEFAULT (JSON_ARRAY()),
		config JSON DEFAULT (JSON_OBJECT()),
		schedule JSON DEFAULT (JSON_OBJECT()),
		is_active BOOLEAN DEFAULT true,
		created_by VARCHAR(255),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

	`CREATE TABLE IF NOT EXISTS dashboards (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		widgets JSON DEFAULT (JSON_ARRAY()),
		created_by VARCHAR(255),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
}
