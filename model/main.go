package model

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/driver/clickhouse"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var commonGroupCol string
var commonKeyCol string
var commonTrueVal string
var commonFalseVal string

var logKeyCol string
var logGroupCol string

// jsonScanBytes 归一化 json 列的驱动返回值:不同驱动/协议模式下同一列可能
// 以 []byte 或 string 返回,静默丢弃 string 会导致字段被清零而不报错。
func jsonScanBytes(value any) []byte {
	switch v := value.(type) {
	case []byte:
		return v
	case string:
		return []byte(v)
	default:
		return nil
	}
}

func initCol() {
	// init common column names
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		commonGroupCol = `"group"`
		commonKeyCol = `"key"`
		commonTrueVal = "true"
		commonFalseVal = "false"
	} else {
		commonGroupCol = "`group`"
		commonKeyCol = "`key`"
		commonTrueVal = "1"
		commonFalseVal = "0"
	}
	switch common.LogDatabaseType() {
	case common.DatabaseTypePostgreSQL:
		logGroupCol = `"group"`
		logKeyCol = `"key"`
	default:
		logGroupCol = "`group`"
		logKeyCol = "`key`"
	}
}

var DB *gorm.DB

var LOG_DB *gorm.DB

func createRootAccountIfNeed() error {
	var user User
	//if user.Status != common.UserStatusEnabled {
	if err := DB.First(&user).Error; err != nil {
		common.SysLog(common.LogText("no user exists, create a root user for you: username is root, password is 123456"))
		hashedPassword, err := common.Password2Hash("123456")
		if err != nil {
			return err
		}
		rootUser := User{
			Username:    "root",
			Password:    hashedPassword,
			Role:        common.RoleRootUser,
			Status:      common.UserStatusEnabled,
			DisplayName: "Root User",
			AccessToken: nil,
			Quota:       decimal.NewFromInt(100000000),
		}
		DB.Create(&rootUser)
	}
	return nil
}

func CheckSetup() {
	setup := GetSetup()
	if setup == nil {
		// No setup record exists, check if we have a root user
		if RootUserExists() {
			common.SysLog(common.LogText("system is not initialized, but root user exists"))
			// Create setup record
			newSetup := Setup{
				Version:       common.Version,
				InitializedAt: time.Now().Unix(),
			}
			err := DB.Create(&newSetup).Error
			if err != nil {
				common.SysLog(common.LogText("failed to create setup record: %s", err.Error()))
			}
			constant.Setup = true
		} else {
			common.SysLog(common.LogText("system is not initialized and no root user exists"))
			constant.Setup = false
		}
	} else {
		// Setup record exists, system is initialized
		common.SysLog(common.LogText("system is already initialized at: %s", time.Unix(setup.InitializedAt, 0).String()))
		constant.Setup = true
	}
}

func isClickHouseDSN(dsn string) bool {
	return strings.HasPrefix(dsn, "clickhouse://") ||
		strings.HasPrefix(dsn, "tcp://") ||
		strings.HasPrefix(dsn, "http://") ||
		strings.HasPrefix(dsn, "https://")
}

func normalizeClickHouseDSN(dsn string) string {
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.Scheme != "https" {
		return dsn
	}
	query := parsed.Query()
	if _, ok := query["secure"]; !ok {
		query.Set("secure", "true")
		parsed.RawQuery = query.Encode()
	}
	return parsed.String()
}

func chooseDB(envName string, isLog bool) (*gorm.DB, common.DatabaseType, error) {
	dsn := os.Getenv(envName)
	if dsn != "" {
		if isClickHouseDSN(dsn) {
			if !isLog {
				return nil, "", fmt.Errorf("%s does not support ClickHouse; use SQLite, MySQL, or PostgreSQL for the primary database and LOG_SQL_DSN for ClickHouse logs", envName)
			}
			common.SysLog(common.LogText("using ClickHouse as log database"))
			db, err := gorm.Open(clickhouse.Open(normalizeClickHouseDSN(dsn)), newGormConfig(false))
			return db, common.DatabaseTypeClickHouse, err
		}
		if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
			// Use PostgreSQL
			common.SysLog(common.LogText("using PostgreSQL as database"))
			// 同时关闭 pgx 隐式与 GORM 显式预处理语句:命名 prepared statement 与
			// 事务池代理(PgBouncer/Neon/Supabase)不兼容,会触发 FATAL 08P01/42P05。
			db, err := gorm.Open(postgresMigrationDialector{postgres.Dialector{Config: &postgres.Config{
				DSN:                  dsn,
				PreferSimpleProtocol: true,
			}}}, newGormConfig(false))
			return db, common.DatabaseTypePostgreSQL, err
		}
		if strings.HasPrefix(dsn, "local") {
			common.SysLog(common.LogText("SQL_DSN not set, using SQLite as database"))
			db, err := gorm.Open(sqlite.Open(common.SQLitePath), newGormConfig(true))
			return db, common.DatabaseTypeSQLite, err
		}
		// Use MySQL
		common.SysLog(common.LogText("using MySQL as database"))
		// check parseTime
		if !strings.Contains(dsn, "parseTime") {
			if strings.Contains(dsn, "?") {
				dsn += "&parseTime=true"
			} else {
				dsn += "?parseTime=true"
			}
		}
		db, err := gorm.Open(mysqlMigrationDialector{mysql.Dialector{Config: &mysql.Config{DSN: dsn}}}, newGormConfig(true))
		return db, common.DatabaseTypeMySQL, err
	}
	// Use SQLite
	common.SysLog(common.LogText("SQL_DSN not set, using SQLite as database"))
	db, err := gorm.Open(sqlite.Open(common.SQLitePath), newGormConfig(true))
	return db, common.DatabaseTypeSQLite, err
}

func InitDB() (err error) {
	db, dbType, err := chooseDB("SQL_DSN", false)
	if err == nil {
		common.SetMainDatabaseType(dbType)
		if os.Getenv("LOG_SQL_DSN") == "" {
			common.SetLogDatabaseType(dbType)
		}
		initCol()
		if common.DebugEnabled {
			db = db.Debug()
		}
		DB = db
		// MySQL charset/collation startup check: ensure Chinese-capable charset
		if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
			if err := checkMySQLChineseSupport(DB); err != nil {
				panic(err)
			}
		}
		if err := ensureUserQuotaColumns(DB, common.MainDatabaseType()); err != nil {
			return err
		}
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		sqlDB.SetMaxIdleConns(common.GetEnvOrDefault("SQL_MAX_IDLE_CONNS", 100))
		sqlDB.SetMaxOpenConns(common.GetEnvOrDefault("SQL_MAX_OPEN_CONNS", 1000))
		sqlDB.SetConnMaxLifetime(time.Second * time.Duration(common.GetEnvOrDefault("SQL_MAX_LIFETIME", 60)))

		if !common.IsMasterNode {
			// Only the master node migrates. A node that cannot read the deadline
			// keeps rejecting legacy access tokens instead of refusing to start.
			if err := EnsureLegacyAccessTokenRetireAt(common.GetTimestamp()); err != nil {
				common.SysError(common.LogText("initialize legacy access token deadline: %s", err.Error()))
			}
			return nil
		}
		if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
			//_, _ = sqlDB.Exec("ALTER TABLE channels MODIFY model_mapping TEXT;") // TODO: delete this line when most users have upgraded
		}
		common.SysLog(common.LogText("database migration started"))
		err = migrateDB()
		return err
	} else {
		common.FatalLog(err)
	}
	return err
}

func InitLogDB() (err error) {
	if os.Getenv("LOG_SQL_DSN") == "" {
		LOG_DB = DB
		common.SetLogDatabaseType(common.MainDatabaseType())
		initCol()
		if common.IsMasterNode {
			return MigrateAuditLogs()
		}
		return
	}
	db, dbType, err := chooseDB("LOG_SQL_DSN", true)
	if err == nil {
		common.SetLogDatabaseType(dbType)
		initCol()
		if common.DebugEnabled {
			db = db.Debug()
		}
		LOG_DB = db
		// If log DB is MySQL, also ensure Chinese-capable charset
		if common.UsingLogDatabase(common.DatabaseTypeMySQL) {
			if err := checkMySQLChineseSupport(LOG_DB); err != nil {
				panic(err)
			}
		}
		sqlDB, err := LOG_DB.DB()
		if err != nil {
			return err
		}
		sqlDB.SetMaxIdleConns(common.GetEnvOrDefault("SQL_MAX_IDLE_CONNS", 100))
		sqlDB.SetMaxOpenConns(common.GetEnvOrDefault("SQL_MAX_OPEN_CONNS", 1000))
		sqlDB.SetConnMaxLifetime(time.Second * time.Duration(common.GetEnvOrDefault("SQL_MAX_LIFETIME", 60)))

		if !common.IsMasterNode {
			return nil
		}
		common.SysLog(common.LogText("database migration started"))
		err = migrateLOGDB()
		return err
	} else {
		common.FatalLog(err)
	}
	return err
}

var userQuotaColumns = []string{"quota", "used_quota", "aff_quota", "aff_history"}

// ensureUserQuotaColumns rejects a legacy 32-bit wallet schema before any
// migrations run. The 64-bit-only build intentionally does not auto-upgrade
// an existing wallet; operators must migrate it explicitly before starting.
// Columns already converted to the single-track decimal(24,8) ledger pass:
// bigint (MySQL, incl. unsigned) / bigint+int8 (PostgreSQL), or
// numeric/decimal with precision 24 and scale 8.
func ensureUserQuotaColumns(db *gorm.DB, dbType common.DatabaseType) error {
	if common.GetEnvOrDefaultBool("SKIP_64BIT_QUOTA_SCHEMA_CHECK", false) {
		common.SysLog(common.LogText("SKIP_64BIT_QUOTA_SCHEMA_CHECK=true; skipping user quota schema check"))
		return nil
	}
	if db == nil || dbType == common.DatabaseTypeSQLite {
		return nil
	}
	if !db.Migrator().HasTable(&User{}) {
		return nil
	}
	for _, expected := range userQuotaColumns {
		ok, is32Bit, detail, err := checkUserQuotaColumn(db, dbType, expected)
		if err != nil {
			// Metadata lookup failed (permissions, transient error): fall back
			// to the driver type-name heuristic instead of blocking startup,
			// but still reject anything that is clearly 32-bit.
			common.SysLog(common.LogText("Warning: failed to inspect users.%s (%v); falling back to driver type names", expected, err))
			if fallbackRejectsUserQuotaColumn(db, expected) {
				return fmt.Errorf("users.%s type check inconclusive; 32-bit is not supported", expected)
			}
			continue
		}
		if ok {
			continue
		}
		if is32Bit {
			return fmt.Errorf("users.%s uses %s; 32-bit is not supported", expected, detail)
		}
		return fmt.Errorf("users.%s uses %s; only bigint or decimal(24,8) are supported", expected, detail)
	}
	return nil
}

// checkUserQuotaColumn reports whether a users quota column is already a
// 64-bit integer or the decimal(24,8) ledger type. is32Bit distinguishes a
// definite 32-bit column from other unsupported types for error messaging.
func checkUserQuotaColumn(db *gorm.DB, dbType common.DatabaseType, column string) (ok bool, is32Bit bool, detail string, err error) {
	switch dbType {
	case common.DatabaseTypeMySQL:
		var colType string
		var precision, scale sql.NullInt64
		if err := db.Raw(`SELECT COLUMN_TYPE, NUMERIC_PRECISION, NUMERIC_SCALE FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND COLUMN_NAME = ?`,
			column).Row().Scan(&colType, &precision, &scale); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return true, false, "", nil // column absent; AutoMigrate creates it as decimal
			}
			return false, false, "", err
		}
		if colType == "" {
			return true, false, "", nil // column absent; AutoMigrate creates it as decimal
		}
		normalized := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(colType)), " ", "")
		if strings.HasPrefix(normalized, "bigint") {
			return true, false, colType, nil
		}
		if strings.HasPrefix(normalized, "decimal(24,8)") {
			return true, false, colType, nil
		}
		if strings.Contains(normalized, "int") {
			return false, true, colType, nil
		}
		return false, false, colType, nil
	case common.DatabaseTypePostgreSQL:
		var dataType string
		var precision, scale sql.NullInt64
		if err := db.Raw(`SELECT data_type, numeric_precision, numeric_scale FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = ?`,
			column).Row().Scan(&dataType, &precision, &scale); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return true, false, "", nil // column absent; AutoMigrate creates it as decimal
			}
			return false, false, "", err
		}
		if dataType == "" {
			return true, false, "", nil // column absent; AutoMigrate creates it as decimal
		}
		normalized := strings.ToLower(strings.TrimSpace(dataType))
		if normalized == "bigint" || normalized == "int8" {
			return true, false, dataType, nil
		}
		if normalized == "numeric" && precision.Valid && scale.Valid && precision.Int64 == 24 && scale.Int64 == 8 {
			return true, false, dataType, nil
		}
		switch normalized {
		case "integer", "int", "int4", "smallint", "int2":
			return false, true, dataType, nil
		default:
			return false, false, dataType, nil
		}
	default:
		return false, false, "", fmt.Errorf("unsupported database type %s for user quota schema check", dbType)
	}
}

// fallbackRejectsUserQuotaColumn is the fail-safe used when information_schema
// is unreadable: accept 64-bit integers and decimal/numeric (precision
// unverifiable here), reject clear 32-bit types and anything unrecognized.
func fallbackRejectsUserQuotaColumn(db *gorm.DB, column string) bool {
	columnTypes, err := db.Migrator().ColumnTypes(&User{})
	if err != nil {
		return true
	}
	for _, actual := range columnTypes {
		if !strings.EqualFold(actual.Name(), column) {
			continue
		}
		normalized := strings.ToLower(strings.TrimSpace(actual.DatabaseTypeName()))
		if is64BitIntegerTypeName(normalized) {
			return false
		}
		if strings.HasPrefix(normalized, "decimal") || normalized == "numeric" {
			common.SysLog(common.LogText("Warning: users.%s precision unverified (%s); assuming ledger decimal", column, actual.DatabaseTypeName()))
			return false
		}
		return true
	}
	return false
}

func is64BitIntegerTypeName(normalized string) bool {
	compact := strings.ReplaceAll(normalized, " ", "")
	return compact == "bigint" || compact == "unsignedbigint" || compact == "bigintunsigned" ||
		compact == "bigint(20)" || compact == "int8"
}

func migrateDB() error {
	if err := migrateTokenKeyUniqueness(DB); err != nil {
		return err
	}
	// Single-track money ledger: ensure all ledger columns are decimal(24,8),
	// converting legacy quota-unit values to base money exactly once.
	// Idempotent: converted columns carry a money_ledger_migrations record and
	// are skipped on later boots; ambiguous state blocks startup instead of
	// silently re-scaling values.
	if err := migrateMoneyLedgerDecimal(); err != nil {
		return err
	}
	if err := migratePrefillGroupUniqueness(DB); err != nil {
		return err
	}
	// Migrate model_limits column from varchar to text for existing tables
	if err := migrateTokenModelLimitsToText(); err != nil {
		return err
	}
	if err := migrateOptionPrimaryKey(DB); err != nil {
		common.SysError(common.LogText("failed to migrate options primary key: %s", err.Error()))
	}

	err := DB.AutoMigrate(
		&Channel{},
		&Token{},
		&User{},
		&UserSession{},
		&AuthFlow{},
		&ExternalIdentityClaim{},
		&PasskeyCredential{},
		&Option{},
		&LoginEncryptionKey{},
		&Redemption{},
		&Ability{},
		&Log{},
		&Midjourney{},
		&TopUp{},
		&QuotaData{},
		&Task{},
		&TaskPlugin{},
		&Model{},
		&ModelTranslation{},
		&Vendor{},
		&PrefillGroup{},
		&Setup{},
		&TwoFA{},
		&TwoFABackupCode{},
		&Checkin{},
		&SubscriptionOrder{},
		&UserSubscription{},
		&SubscriptionPreConsumeRecord{},
		&CustomOAuthProvider{},
		&UserOAuthBinding{},
		&PerfMetric{},
		&SystemInstance{},
		&SystemTask{},
		&SystemTaskLock{},
		&CasbinRule{},
		&AuthzRole{},
		&Ticket{},
		&TicketMessage{},
		&UserAccessToken{},
	)
	if err != nil {
		return err
	}
	if err := initializeExistingModelSourceLanguages(); err != nil {
		return err
	}
	if err := InitializeUserAuthVersions(); err != nil {
		return err
	}
	if err := EnsureLegacyAccessTokenRetireAt(common.GetTimestamp()); err != nil {
		return fmt.Errorf("initialize legacy access token deadline: %w", err)
	}
	if err := InitializeExternalIdentityClaims(); err != nil {
		return err
	}
	if common.UsingMainDatabase(common.DatabaseTypeSQLite) {
		if err := ensureSubscriptionPlanTableSQLite(); err != nil {
			return err
		}
	} else {
		if err := DB.AutoMigrate(&SubscriptionPlan{}); err != nil {
			return err
		}
	}
	// Single-track base money: convert legacy quota-unit / USD option values
	// (gifts, remind threshold, trust bypass, check-in rewards) exactly once.
	// Runs after AutoMigrate so the options table exists; empty tables only
	// record the marker. See option_money_migration.go.
	if err := migrateQuotaOptionsToBaseMoney(); err != nil {
		return err
	}
	return nil
}

func migrateLOGDB() error {
	if err := MigrateAuditLogs(); err != nil {
		return err
	}
	if common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		if err := migrateClickHouseLogDB(); err != nil {
			return err
		}
		// The ClickHouse logs.quota migration runs here (not in migrateDB):
		// during InitDB, LOG_DB is still nil when a split log database is
		// configured, so the main-DB pass can never reach it.
		return migrateClickHouseMoneyColumn()
	}
	// Shared database: logs.quota was already handled by the main-DB pass
	// (db_name "main"). A split log database gets its own pass with its own
	// conversion records (db_name "log") so values are never scaled twice.
	if separateLogDB() {
		logsTable, err := moneyLedgerTableName(LOG_DB, &Log{})
		if err != nil {
			return err
		}
		// LOG_DB 独立时 options 表仍在主库，复用主库 options 快照，与主库迁移一致.
		legacyUnits := readLegacyQuotaUnitsPerUSD()
		if err := migrateMoneyColumnToDecimal(LOG_DB, moneyLedgerLogDB, logsTable, "quota", true, legacyUnits); err != nil {
			return err
		}
	}
	return LOG_DB.AutoMigrate(&Log{})
}

func migrateClickHouseLogDB() error {
	ttlDays := clickHouseLogTTLDays()
	if err := LOG_DB.Exec(clickHouseLogCreateTableSQL(ttlDays)).Error; err != nil {
		return err
	}
	return syncClickHouseLogTTL(ttlDays)
}

func clickHouseLogTTLDays() int {
	ttlDays := common.GetEnvOrDefault("LOG_SQL_CLICKHOUSE_TTL_DAYS", 0)
	if ttlDays < 0 {
		return 0
	}
	return ttlDays
}

func clickHouseLogTTLExpression(ttlDays int) string {
	if ttlDays <= 0 {
		return ""
	}
	return fmt.Sprintf("toDateTime(created_at) + INTERVAL %d DAY DELETE", ttlDays)
}

func clickHouseLogTTLClause(ttlDays int) string {
	expression := clickHouseLogTTLExpression(ttlDays)
	if expression == "" {
		return ""
	}
	return "\nTTL " + expression
}

func clickHouseLogCreateTableSQL(ttlDays int) string {
	return fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS logs (
	id Int64 DEFAULT 0,
	user_id Int32 DEFAULT 0,
	created_at Int64 DEFAULT 0,
	type Int32 DEFAULT 0,
	content String DEFAULT '',
	username String DEFAULT '',
	token_name String DEFAULT '',
	model_name String DEFAULT '',
	quota Decimal(24,8) DEFAULT 0,
	prompt_tokens Int32 DEFAULT 0,
	completion_tokens Int32 DEFAULT 0,
	use_time Int32 DEFAULT 0,
	is_stream UInt8 DEFAULT 0,
	channel_id Int32 DEFAULT 0,
	token_id Int32 DEFAULT 0,
	`+"`group`"+` String DEFAULT '',
	ip String DEFAULT '',
	request_id String DEFAULT '',
	upstream_request_id String DEFAULT '',
	other String DEFAULT ''
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(toDateTime(created_at))
ORDER BY (created_at, request_id)%s`, clickHouseLogTTLClause(ttlDays))
}

func syncClickHouseLogTTL(ttlDays int) error {
	expression := clickHouseLogTTLExpression(ttlDays)
	if expression != "" {
		return LOG_DB.Exec("ALTER TABLE logs MODIFY TTL " + expression).Error
	}

	hasTTL, err := clickHouseLogTableHasTTL()
	if err != nil {
		return err
	}
	if !hasTTL {
		return nil
	}
	return LOG_DB.Exec("ALTER TABLE logs REMOVE TTL").Error
}

func clickHouseLogTableHasTTL() (bool, error) {
	var createTableSQL string
	if err := LOG_DB.Raw("SHOW CREATE TABLE logs").Scan(&createTableSQL).Error; err != nil {
		return false, err
	}
	return clickHouseCreateTableHasTTL(createTableSQL), nil
}

func clickHouseCreateTableHasTTL(createTableSQL string) bool {
	upperSQL := strings.ToUpper(createTableSQL)
	return strings.Contains(upperSQL, "\nTTL ") || strings.Contains(upperSQL, " TTL ")
}

type sqliteColumnDef struct {
	Name string
	DDL  string
}

func ensureSubscriptionPlanTableSQLite() error {
	if !common.UsingMainDatabase(common.DatabaseTypeSQLite) {
		return nil
	}
	tableName := "subscription_plans"
	if !DB.Migrator().HasTable(tableName) {
		// Fresh SQLite schema: currency defaults to empty (code fills the base
		// symbol via SubscriptionPlan.BeforeCreate/NormalizeDefaults).
		// Existing tables keep the legacy 'USD' column default and are
		// intentionally not altered (SQLite has no ALTER COLUMN; MySQL would
		// need MODIFY and PostgreSQL ALTER, both skipped because code always
		// writes an explicit value on create).
		createSQL := `CREATE TABLE ` + "`" + tableName + "`" + ` (
` + "`id`" + ` integer,
` + "`title`" + ` varchar(128) NOT NULL,
` + "`subtitle`" + ` varchar(255) DEFAULT '',
` + "`price_amount`" + ` decimal(24,8) NOT NULL DEFAULT 0,
` + "`currency`" + ` varchar(8) NOT NULL DEFAULT '',
` + "`duration_unit`" + ` varchar(16) NOT NULL DEFAULT 'month',
` + "`duration_value`" + ` integer NOT NULL DEFAULT 1,
` + "`custom_seconds`" + ` bigint NOT NULL DEFAULT 0,
` + "`enabled`" + ` numeric DEFAULT 1,
` + "`sort_order`" + ` integer DEFAULT 0,
` + "`allow_balance_pay`" + ` numeric DEFAULT 1,
` + "`allow_wallet_overflow`" + ` numeric DEFAULT 1,
` + "`stripe_price_id`" + ` varchar(128) DEFAULT '',
` + "`creem_product_id`" + ` varchar(128) DEFAULT '',
` + "`waffo_pancake_product_id`" + ` varchar(128) DEFAULT '',
` + "`max_purchase_per_user`" + ` integer DEFAULT 0,
` + "`upgrade_group`" + ` varchar(64) DEFAULT '',
` + "`downgrade_group`" + ` varchar(64) DEFAULT '',
` + "`total_amount`" + ` decimal(24,8) NOT NULL DEFAULT 0,
` + "`quota_reset_period`" + ` varchar(16) DEFAULT 'never',
` + "`quota_reset_custom_seconds`" + ` bigint DEFAULT 0,
` + "`created_at`" + ` bigint,
` + "`updated_at`" + ` bigint,
PRIMARY KEY (` + "`id`" + `)
)`
		return DB.Exec(createSQL).Error
	}
	var cols []struct {
		Name string `gorm:"column:name"`
	}
	if err := DB.Raw("PRAGMA table_info(`" + tableName + "`)").Scan(&cols).Error; err != nil {
		return err
	}
	existing := make(map[string]struct{}, len(cols))
	for _, c := range cols {
		existing[c.Name] = struct{}{}
	}
	required := []sqliteColumnDef{
		{Name: "title", DDL: "`title` varchar(128) NOT NULL"},
		{Name: "subtitle", DDL: "`subtitle` varchar(255) DEFAULT ''"},
		{Name: "price_amount", DDL: "`price_amount` decimal(24,8) NOT NULL DEFAULT 0"},
		// New SQLite columns default to empty (code fills the base symbol);
		// pre-existing 'USD'-default columns are left untouched.
		{Name: "currency", DDL: "`currency` varchar(8) NOT NULL DEFAULT ''"},
		{Name: "duration_unit", DDL: "`duration_unit` varchar(16) NOT NULL DEFAULT 'month'"},
		{Name: "duration_value", DDL: "`duration_value` integer NOT NULL DEFAULT 1"},
		{Name: "custom_seconds", DDL: "`custom_seconds` bigint NOT NULL DEFAULT 0"},
		{Name: "enabled", DDL: "`enabled` numeric DEFAULT 1"},
		{Name: "sort_order", DDL: "`sort_order` integer DEFAULT 0"},
		{Name: "allow_balance_pay", DDL: "`allow_balance_pay` numeric DEFAULT 1"},
		{Name: "allow_wallet_overflow", DDL: "`allow_wallet_overflow` numeric DEFAULT 1"},
		{Name: "stripe_price_id", DDL: "`stripe_price_id` varchar(128) DEFAULT ''"},
		{Name: "creem_product_id", DDL: "`creem_product_id` varchar(128) DEFAULT ''"},
		{Name: "waffo_pancake_product_id", DDL: "`waffo_pancake_product_id` varchar(128) DEFAULT ''"},
		{Name: "max_purchase_per_user", DDL: "`max_purchase_per_user` integer DEFAULT 0"},
		{Name: "upgrade_group", DDL: "`upgrade_group` varchar(64) DEFAULT ''"},
		{Name: "downgrade_group", DDL: "`downgrade_group` varchar(64) DEFAULT ''"},
		{Name: "total_amount", DDL: "`total_amount` decimal(24,8) NOT NULL DEFAULT 0"},
		{Name: "quota_reset_period", DDL: "`quota_reset_period` varchar(16) DEFAULT 'never'"},
		{Name: "quota_reset_custom_seconds", DDL: "`quota_reset_custom_seconds` bigint DEFAULT 0"},
		{Name: "created_at", DDL: "`created_at` bigint"},
		{Name: "updated_at", DDL: "`updated_at` bigint"},
	}
	for _, col := range required {
		if _, ok := existing[col.Name]; ok {
			continue
		}
		if err := DB.Exec("ALTER TABLE `" + tableName + "` ADD COLUMN " + col.DDL).Error; err != nil {
			return err
		}
	}
	return nil
}

// migrateTokenModelLimitsToText migrates model_limits column from varchar(1024) to text
// This is safe to run multiple times - it checks the column type first
func migrateTokenModelLimitsToText() error {
	// SQLite uses type affinity, so TEXT and VARCHAR are effectively the same — no migration needed
	if common.UsingMainDatabase(common.DatabaseTypeSQLite) {
		return nil
	}

	tableName := "tokens"
	columnName := "model_limits"

	if !DB.Migrator().HasTable(tableName) {
		return nil
	}

	if !DB.Migrator().HasColumn(&Token{}, columnName) {
		return nil
	}

	var alterSQL string
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		var dataType string
		if err := DB.Raw(`SELECT data_type FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = ? AND column_name = ?`,
			tableName, columnName).Scan(&dataType).Error; err != nil {
			common.SysLog(common.LogText("Warning: failed to query metadata for %s.%s: %v", tableName, columnName, err))
		} else if dataType == "text" {
			return nil
		}
		alterSQL = fmt.Sprintf(`ALTER TABLE %s ALTER COLUMN %s TYPE text`, tableName, columnName)
	} else if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		var columnType string
		if err := DB.Raw(`SELECT COLUMN_TYPE FROM information_schema.columns
				WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?`,
			tableName, columnName).Scan(&columnType).Error; err != nil {
			common.SysLog(common.LogText("Warning: failed to query metadata for %s.%s: %v", tableName, columnName, err))
		} else if strings.ToLower(columnType) == "text" {
			return nil
		}
		alterSQL = fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s text", tableName, columnName)
	} else {
		return nil
	}

	if alterSQL != "" {
		if err := DB.Exec(alterSQL).Error; err != nil {
			return fmt.Errorf("failed to migrate %s.%s to text: %w", tableName, columnName, err)
		}
		common.SysLog(common.LogText("Successfully migrated %s.%s to text", tableName, columnName))
	}
	return nil
}

// moneyLedgerColumn is one ledger column that must end up decimal(24,8).
// Model anchors the table: the name is derived from the GORM schema at
// runtime (TableName() overrides honored), so the historical wrong names
// (quota_datas, midjourneies) cannot recur.
// Convert marks columns whose legacy values are quota units (500000 = $1)
// needing a one-time conversion to base money. Columns already storing
// display/payment money (top-up amounts, order money, plan prices) are
// type-only: their values are preserved exactly and only the column type
// changes. Rationale per column:
//   - top_ups.amount/money, subscription_orders.money: legacy payment records
//     mixing USD amounts and quota units per provider; no single divisor is
//     valid, so values are preserved as-is (wallet balances are unaffected).
//   - subscription_plans.price_amount: USD display price, already decimal.
type moneyLedgerColumn struct {
	Model   any
	Column  string
	Convert bool
	LogDB   bool // lives in the log database (logs table) when split
}

// moneyLedgerDBNames scopes conversion records to the database that owns the
// table, so a later log-DB split/merge can never silently re-scale values.
const (
	moneyLedgerMainDB = "main"
	moneyLedgerLogDB  = "log"
)

// moneyLedgerLegacyUnitsPerUSD is the retired quota-unit scale (500000 = $1),
// kept only for the one-time migration below. New code uses base money.
const moneyLedgerLegacyUnitsPerUSD = 500000.0

// readLegacyQuotaUnitsPerUSD returns the historical quota-units-per-USD scale
// from the main-DB options table (key QuotaPerUnit), falling back to 500000
// when missing or invalid. The base-money migration is money = quota /
// legacyUnits.
func readLegacyQuotaUnitsPerUSD() float64 {
	if DB == nil {
		return moneyLedgerLegacyUnitsPerUSD
	}
	if !DB.Migrator().HasTable(&Option{}) {
		return moneyLedgerLegacyUnitsPerUSD
	}
	var value string
	if err := DB.Table("options").Where("key = ?", "QuotaPerUnit").Select("value").Scan(&value).Error; err != nil {
		return moneyLedgerLegacyUnitsPerUSD
	}
	if v, err := decimal.NewFromString(value); err == nil {
		if f, _ := v.Float64(); f > 0 {
			return f
		}
	}
	return moneyLedgerLegacyUnitsPerUSD
}

// formatLegacyUnitsLiteral renders the divisor as a float literal (e.g.
// 500000.0) so SQLite never performs integer division.
func formatLegacyUnitsLiteral(legacyUnits float64) string {
	s := decimal.NewFromFloat(legacyUnits).String()
	if !containsDotOrExp(s) {
		s += ".0"
	}
	return s
}

func containsDotOrExp(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' || s[i] == 'e' || s[i] == 'E' {
			return true
		}
	}
	return false
}

// moneyLedgerDecimalColumns lists every single-track ledger column that must
// be decimal(24,8). Fresh DBs get it via AutoMigrate; old DBs upgrading from
// int/float get it here, with legacy quota-unit values converted to base
// money exactly once (see migrateMoneyColumnToDecimal).
var moneyLedgerDecimalColumns = []moneyLedgerColumn{
	{Model: &User{}, Column: "quota", Convert: true},
	{Model: &User{}, Column: "used_quota", Convert: true},
	{Model: &User{}, Column: "aff_quota", Convert: true},
	{Model: &User{}, Column: "aff_history", Convert: true},
	{Model: &Token{}, Column: "remain_quota", Convert: true},
	{Model: &Token{}, Column: "used_quota", Convert: true},
	{Model: &Log{}, Column: "quota", Convert: true, LogDB: true},
	{Model: &QuotaData{}, Column: "quota", Convert: true},
	{Model: &Redemption{}, Column: "quota", Convert: true},
	{Model: &Channel{}, Column: "used_quota", Convert: true},
	{Model: &TopUp{}, Column: "amount", Convert: false},
	{Model: &TopUp{}, Column: "money", Convert: false},
	{Model: &Task{}, Column: "quota", Convert: true},
	{Model: &Midjourney{}, Column: "quota", Convert: true},
	{Model: &Checkin{}, Column: "quota_awarded", Convert: true},
	{Model: &SubscriptionPlan{}, Column: "price_amount", Convert: false},
	{Model: &SubscriptionPlan{}, Column: "total_amount", Convert: true},
	{Model: &SubscriptionOrder{}, Column: "money", Convert: false},
	{Model: &UserSubscription{}, Column: "amount_total", Convert: true},
	{Model: &UserSubscription{}, Column: "amount_used", Convert: true},
	{Model: &SubscriptionPreConsumeRecord{}, Column: "pre_consumed", Convert: true},
}

// MoneyLedgerMigration records one converted ledger column so the scaling
// UPDATE never runs twice. Values are converted with money = quota /
// legacyQuotaPerUnit (500000=$1 by default).
type MoneyLedgerMigration struct {
	Id         int64  `gorm:"primaryKey"`
	DbName     string `gorm:"type:varchar(16);not null;uniqueIndex:idx_money_ledger_mig,priority:1"`
	TableName  string `gorm:"type:varchar(64);not null;uniqueIndex:idx_money_ledger_mig,priority:2"`
	ColumnName string `gorm:"type:varchar(64);not null;uniqueIndex:idx_money_ledger_mig,priority:3"`
	// NOTE: legacy money_ledger_migrations.billing_rate column is ignored.
	// GORM AutoMigrate never drops columns, so old databases keep the
	// orphaned column with no reader or writer.
	ConvertedAt int64 `gorm:"bigint;not null;default:0"`
}

func moneyLedgerTableName(db *gorm.DB, model any) (string, error) {
	if tabler, ok := model.(interface{ TableName() string }); ok {
		return tabler.TableName(), nil
	}
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(model); err != nil {
		return "", err
	}
	return stmt.Schema.Table, nil
}

// separateLogDB reports whether the log database is independently configured.
// In that case the logs table is migrated in migrateLOGDB (where LOG_DB is
// ready), not in the main-DB pass.
func separateLogDB() bool {
	return strings.TrimSpace(os.Getenv("LOG_SQL_DSN")) != ""
}

func ensureMoneyLedgerMigrationTable() error {
	if DB == nil {
		return fmt.Errorf("money ledger migration requires the main database to be initialized")
	}
	return DB.AutoMigrate(&MoneyLedgerMigration{})
}

func hasMoneyLedgerMigration(dbName, tableName, columnName string) (bool, error) {
	if DB == nil {
		return false, fmt.Errorf("money ledger migration record unavailable: main database is nil")
	}
	var count int64
	if err := DB.Model(&MoneyLedgerMigration{}).
		Where("db_name = ? AND table_name = ? AND column_name = ?", dbName, tableName, columnName).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func recordMoneyLedgerMigration(dbName, tableName, columnName string) error {
	if DB == nil {
		return fmt.Errorf("cannot record money ledger migration for %s.%s: main database is nil", tableName, columnName)
	}
	migration := MoneyLedgerMigration{
		DbName:      dbName,
		TableName:   tableName,
		ColumnName:  columnName,
		ConvertedAt: common.GetTimestamp(),
	}
	return DB.Where(MoneyLedgerMigration{DbName: dbName, TableName: tableName, ColumnName: columnName}).
		FirstOrCreate(&migration).Error
}

// moneyLedgerBlockedError is the fail-closed message for ambiguous ledger
// state: decimal columns with data but no conversion record. Starting up
// would risk treating legacy quota units as base money (a 500000x silent
// amplification), so the operator must either restore the pre-ledger backup
// or confirm the values are already base money by inserting the record.
func moneyLedgerBlockedError(dbName, tableName, columnName string, rows int64) error {
	return fmt.Errorf("money ledger migration blocked: %s.%s is already decimal but holds %d rows with no conversion record; "+
		"values may still be legacy quota units (500000=$1). Restore the pre-ledger backup and restart, "+
		"or confirm the values are already base money and record (converted_at is unix seconds, use the current time): "+
		"INSERT INTO money_ledger_migrations (db_name, table_name, column_name, converted_at) VALUES ('%s', '%s', '%s', %d); backup advised",
		tableName, columnName, rows, dbName, tableName, columnName, common.GetTimestamp())
}

// migrateMoneyLedgerDecimal converts every main-DB ledger column to
// decimal(24,8), scaling legacy quota-unit values to base money exactly once:
// money = quota / legacyQuotaPerUnit (8dp). legacyQuotaPerUnit is read from
// the main-DB options table (key QuotaPerUnit), falling back to 500000 when
// missing or invalid.
// Any unsafe state returns an error and blocks startup; warnings cover only
// states that a later boot (or AutoMigrate) resolves on its own.
func migrateMoneyLedgerDecimal() error {
	if err := ensureMoneyLedgerMigrationTable(); err != nil {
		return err
	}
	legacyUnits := readLegacyQuotaUnitsPerUSD()
	for _, c := range moneyLedgerDecimalColumns {
		if c.LogDB && separateLogDB() {
			// Split log database: handled in migrateLOGDB where LOG_DB exists.
			continue
		}
		tableName, err := moneyLedgerTableName(DB, c.Model)
		if err != nil {
			common.SysLog(common.LogText("Warning: failed to resolve table name for %s: %v", c.Column, err))
			continue
		}
		if err := migrateMoneyColumnToDecimal(DB, moneyLedgerMainDB, tableName, c.Column, c.Convert, legacyUnits); err != nil {
			return err
		}
	}
	return nil
}

type moneyColumnKind int

const (
	moneyColumnDecimal     moneyColumnKind = iota // already decimal(24,8)
	moneyColumnLegacyInt                          // int/bigint: quota units (or type-only ints)
	moneyColumnLegacyMoney                        // float/double/other-precision decimal
	moneyColumnUnknown
)

// moneyColumnDef carries the rebuild parts for a MySQL MODIFY that preserves
// the original nullability, default and unsigned variant.
type moneyColumnDef struct {
	kind       moneyColumnKind
	nullable   bool
	hasDefault bool
	defValue   string
	unsigned   bool
	detail     string
}

// inspectMoneyColumn classifies the current column type. A metadata query
// failure returns an error: the caller must not guess and issue a blind
// ALTER, it either records nothing or blocks startup (fail closed).
func inspectMoneyColumn(db *gorm.DB, dbType common.DatabaseType, tableName, columnName string) (moneyColumnDef, error) {
	switch dbType {
	case common.DatabaseTypeMySQL:
		var colType, isNullable, extra string
		var colDefault sql.NullString
		var precision, scale sql.NullInt64
		if err := db.Raw(`SELECT COLUMN_TYPE, IS_NULLABLE, COLUMN_DEFAULT, EXTRA, NUMERIC_PRECISION, NUMERIC_SCALE
			FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
			tableName, columnName).Row().Scan(&colType, &isNullable, &colDefault, &extra, &precision, &scale); err != nil {
			return moneyColumnDef{}, err
		}
		def := moneyColumnDef{
			nullable:   strings.EqualFold(strings.TrimSpace(isNullable), "YES"),
			unsigned:   strings.Contains(strings.ToLower(colType), "unsigned"),
			detail:     colType,
			hasDefault: colDefault.Valid,
			defValue:   "",
		}
		if colDefault.Valid {
			if _, err := decimal.NewFromString(strings.TrimSpace(colDefault.String)); err == nil {
				def.defValue = strings.TrimSpace(colDefault.String)
			} else {
				// Expression default (e.g. DEFAULT (0)): cannot be rebuilt
				// safely, so it is dropped by the ALTER; logged by caller.
				def.hasDefault = false
			}
		}
		normalized := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(colType)), " ", "")
		switch {
		case strings.HasPrefix(normalized, "decimal(24,8)"):
			def.kind = moneyColumnDecimal
		case strings.Contains(normalized, "decimal") || normalized == "numeric":
			def.kind = moneyColumnLegacyMoney
		case strings.Contains(normalized, "int"):
			def.kind = moneyColumnLegacyInt
		case strings.Contains(normalized, "float") || strings.Contains(normalized, "double") || strings.Contains(normalized, "real"):
			def.kind = moneyColumnLegacyMoney
		default:
			def.kind = moneyColumnUnknown
		}
		return def, nil
	case common.DatabaseTypePostgreSQL:
		var dataType, isNullable string
		var colDefault sql.NullString
		var precision, scale sql.NullInt64
		if err := db.Raw(`SELECT data_type, is_nullable, column_default, numeric_precision, numeric_scale
			FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = ? AND column_name = ?`,
			tableName, columnName).Row().Scan(&dataType, &isNullable, &colDefault, &precision, &scale); err != nil {
			return moneyColumnDef{}, err
		}
		def := moneyColumnDef{nullable: strings.EqualFold(strings.TrimSpace(isNullable), "YES"), detail: dataType}
		normalized := strings.ToLower(strings.TrimSpace(dataType))
		switch {
		case normalized == "numeric" && precision.Valid && scale.Valid && precision.Int64 == 24 && scale.Int64 == 8:
			def.kind = moneyColumnDecimal
		case normalized == "numeric":
			def.kind = moneyColumnLegacyMoney
		case normalized == "bigint" || normalized == "int8" || normalized == "integer" ||
			normalized == "int" || normalized == "int4" || normalized == "smallint" || normalized == "int2":
			def.kind = moneyColumnLegacyInt
		case normalized == "double precision" || normalized == "real" || normalized == "float8" || normalized == "float4":
			def.kind = moneyColumnLegacyMoney
		default:
			def.kind = moneyColumnUnknown
		}
		return def, nil
	case common.DatabaseTypeSQLite:
		// SQLite has no ALTER COLUMN: the declared type is informational.
		// INTEGER-affinity columns store converted decimals (as TEXT/REAL)
		// without loss, REAL legacy floats read back exactly as stored, so
		// only the value conversion matters here, never a type rewrite.
		// NOTE: read PRAGMA directly — the driver's ColumnTypes normalizes
		// "decimal(24,8)" to "decimal", losing the precision we match on.
		var pragmaRows []struct {
			Name string `gorm:"column:name"`
			Type string `gorm:"column:type"`
		}
		if err := db.Raw(fmt.Sprintf(`PRAGMA table_info("%s")`, strings.ReplaceAll(tableName, `"`, `""`))).Scan(&pragmaRows).Error; err != nil {
			return moneyColumnDef{}, err
		}
		for _, col := range pragmaRows {
			if !strings.EqualFold(col.Name, columnName) {
				continue
			}
			declared := strings.ToLower(strings.TrimSpace(col.Type))
			def := moneyColumnDef{detail: col.Type}
			switch {
			case strings.Contains(declared, "decimal(24,8)") || strings.Contains(declared, "numeric(24,8)"):
				def.kind = moneyColumnDecimal
			case strings.Contains(declared, "decimal") || strings.Contains(declared, "numeric"):
				def.kind = moneyColumnLegacyMoney
			case strings.Contains(declared, "int"):
				def.kind = moneyColumnLegacyInt
			case strings.Contains(declared, "real") || strings.Contains(declared, "floa") || strings.Contains(declared, "doub"):
				def.kind = moneyColumnLegacyMoney
			default:
				def.kind = moneyColumnUnknown
			}
			return def, nil
		}
		return moneyColumnDef{}, sql.ErrNoRows
	default:
		return moneyColumnDef{}, fmt.Errorf("unsupported database type %s for %s.%s", dbType, tableName, columnName)
	}
}

// mysqlMoneyColumnDDL rebuilds the decimal(24,8) definition from the inspected
// original, preserving nullability, default and the unsigned variant instead
// of forcing NOT NULL DEFAULT 0.
func mysqlMoneyColumnDDL(columnName string, def moneyColumnDef) string {
	var sb strings.Builder
	sb.WriteString("`" + columnName + "` decimal(24,8)")
	if def.unsigned {
		sb.WriteString(" UNSIGNED")
	}
	if def.nullable {
		sb.WriteString(" NULL")
	} else {
		sb.WriteString(" NOT NULL")
	}
	if def.hasDefault && def.defValue != "" {
		sb.WriteString(" DEFAULT " + def.defValue)
	}
	return sb.String()
}

// migrateMoneyColumnToDecimal ensures one ledger column is decimal(24,8),
// converting legacy quota-unit values to base money exactly once when
// convert is true. Already-converted columns carry a money_ledger_migrations
// record and are never re-scaled; ambiguous state blocks startup.
func migrateMoneyColumnToDecimal(db *gorm.DB, dbName, tableName, columnName string, convert bool, legacyUnits float64) error {
	if db == nil {
		return fmt.Errorf("money ledger migration for %s.%s requires a database connection", tableName, columnName)
	}
	if !db.Migrator().HasTable(tableName) {
		// Fresh install before AutoMigrate: the table is created with the
		// correct type moments later; the empty-table marker is written then.
		common.SysLog(common.LogText("Warning: money ledger migration skipped %s.%s: table not found (created by AutoMigrate)", tableName, columnName))
		return nil
	}
	if !db.Migrator().HasColumn(tableName, columnName) {
		common.SysLog(common.LogText("Warning: money ledger migration skipped %s.%s: column not found (created by AutoMigrate)", tableName, columnName))
		return nil
	}
	converted, err := hasMoneyLedgerMigration(dbName, tableName, columnName)
	if err != nil {
		return fmt.Errorf("money ledger migration for %s.%s: %w (backup advised)", tableName, columnName, err)
	}
	dbType := common.MainDatabaseType()
	if dbName == moneyLedgerLogDB {
		dbType = common.LogDatabaseType()
	}
	info, err := inspectMoneyColumn(db, dbType, tableName, columnName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			common.SysLog(common.LogText("Warning: money ledger migration skipped %s.%s: column not found (created by AutoMigrate)", tableName, columnName))
			return nil
		}
		if converted {
			// Values were already converted; a metadata hiccup must not
			// re-trigger anything. AutoMigrate keeps the type correct.
			common.SysLog(common.LogText("Warning: failed to inspect converted %s.%s: %v", tableName, columnName, err))
			return nil
		}
		return fmt.Errorf("money ledger migration for %s.%s: failed to inspect column type: %w (check permissions; backup advised)", tableName, columnName, err)
	}
	if info.kind == moneyColumnDecimal {
		if converted {
			return nil
		}
		rows, err := countMoneyColumnRows(db, tableName)
		if err != nil {
			return fmt.Errorf("money ledger migration for %s.%s: %w (backup advised)", tableName, columnName, err)
		}
		if rows > 0 {
			// Fail closed: decimal columns with data but no record may hold
			// unconverted quota units from an earlier incomplete migration.
			return moneyLedgerBlockedError(dbName, tableName, columnName, rows)
		}
		if err := recordMoneyLedgerMigration(dbName, tableName, columnName); err != nil {
			return fmt.Errorf("money ledger migration for %s.%s: %w (backup advised)", tableName, columnName, err)
		}
		common.SysLog(common.LogText("Money ledger %s.%s already decimal(24,8), recorded", tableName, columnName))
		return nil
	}
	if converted {
		// Values are already base money; only the type may still lag (e.g. a
		// previous run converted values but the ALTER did not persist). Never
		// touch data on this path.
		if err := alterMoneyColumnType(db, dbType, tableName, columnName, info); err != nil {
			common.SysLog(common.LogText("Warning: failed to align converted %s.%s to decimal(24,8): %v", tableName, columnName, err))
		}
		return nil
	}
	// No conversion record yet: an empty table has nothing to scale, so record
	// it and let AutoMigrate (or the align path above) own the type. This also
	// terminates the fresh-install path without a second boot doing anything.
	rows, err := countMoneyColumnRows(db, tableName)
	if err != nil {
		return fmt.Errorf("money ledger migration for %s.%s: %w (backup advised)", tableName, columnName, err)
	}
	if rows == 0 {
		if err := alterMoneyColumnType(db, dbType, tableName, columnName, info); err != nil {
			common.SysLog(common.LogText("Warning: failed to align empty %s.%s to decimal(24,8): %v (AutoMigrate covers it)", tableName, columnName, err))
		}
		if err := recordMoneyLedgerMigration(dbName, tableName, columnName); err != nil {
			return fmt.Errorf("money ledger migration for %s.%s: %w (backup advised)", tableName, columnName, err)
		}
		return nil
	}
	if info.kind == moneyColumnUnknown {
		return fmt.Errorf("money ledger migration blocked: %s.%s uses unsupported type %s; convert manually to base money and record, or restore the pre-ledger backup",
			tableName, columnName, info.detail)
	}
	if info.kind == moneyColumnLegacyMoney && convert {
		return fmt.Errorf("money ledger migration blocked: %s.%s holds floating/money type %s, refusing to divide legacy quota units by %v; "+
			"convert manually to base money and record, or restore the pre-ledger backup", tableName, columnName, info.detail, moneyLedgerLegacyUnitsPerUSD)
	}
	if err := alterMoneyColumnType(db, dbType, tableName, columnName, info); err != nil {
		return fmt.Errorf("money ledger migration for %s.%s: failed to alter column type: %w (backup advised)", tableName, columnName, err)
	}
	if convert {
		// ALTER first, then scale: writing fractional money into the old
		// integer column would truncate to whole units. The marker is written
		// only after the UPDATE succeeds, so a crash between the two fails
		// closed on the next boot instead of double-scaling.
		if err := convertMoneyColumnValues(db, dbType, tableName, columnName, legacyUnits); err != nil {
			return fmt.Errorf("money ledger migration for %s.%s: %w (backup advised)", tableName, columnName, err)
		}
	}
	if err := recordMoneyLedgerMigration(dbName, tableName, columnName); err != nil {
		return fmt.Errorf("money ledger migration for %s.%s: %w (backup advised; values were converted but the record write failed, refusing to continue)", tableName, columnName, err)
	}
	common.SysLog(common.LogText("Successfully migrated %s.%s to decimal(24,8)", tableName, columnName))
	return nil
}

// alterMoneyColumnType rewrites the column to decimal(24,8). MySQL rebuilds
// the definition from the inspected original (nullability, default, unsigned
// preserved). PostgreSQL ALTER COLUMN TYPE keeps NOT NULL and the default
// expression. SQLite has no ALTER COLUMN: dynamic typing stores decimals in
// legacy INT columns without loss, so this is a documented no-op.
func alterMoneyColumnType(db *gorm.DB, dbType common.DatabaseType, tableName, columnName string, info moneyColumnDef) error {
	switch dbType {
	case common.DatabaseTypeMySQL:
		return db.Exec(fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN %s", tableName, mysqlMoneyColumnDDL(columnName, info))).Error
	case common.DatabaseTypePostgreSQL:
		quotedTable := `"` + tableName + `"`
		quotedColumn := `"` + columnName + `"`
		return db.Exec(fmt.Sprintf(`ALTER TABLE %s ALTER COLUMN %s TYPE decimal(24,8) USING %s::decimal(24,8)`,
			quotedTable, quotedColumn, quotedColumn)).Error
	case common.DatabaseTypeSQLite:
		return nil
	default:
		return fmt.Errorf("unsupported database type %s for %s.%s", dbType, tableName, columnName)
	}
}

func countMoneyColumnRows(db *gorm.DB, tableName string) (int64, error) {
	var count int64
	if err := db.Table(tableName).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// convertMoneyColumnValues scales legacy quota-unit values to base money in
// one UPDATE: money = quota / legacyQuotaPerUnit (8dp), clamped to
// [MinMoney, MaxMoney]. The divisor is embedded as a float literal (e.g.
// 500000.0): with an integer literal SQLite performs integer division and
// truncates every sub-dollar remainder to zero. The WHERE clause skips zeros
// and NULLs (NULL comparisons stay NULL, preserving nullable columns). Only
// legacy integer columns reach this function, so every scaled value is a
// genuine quota unit.
func convertMoneyColumnValues(db *gorm.DB, dbType common.DatabaseType, tableName, columnName string, legacyUnits float64) error {
	maxMoney := common.MaxMoney.String()
	minMoney := common.MinMoney.String()
	divisor := formatLegacyUnitsLiteral(legacyUnits)
	var updateSQL string
	switch dbType {
	case common.DatabaseTypeMySQL:
		updateSQL = fmt.Sprintf("UPDATE `%s` SET `%s` = LEAST(GREATEST(ROUND(CAST(`%s` AS DECIMAL(32,8)) / %s, 8), %s), %s) WHERE `%s` <> 0",
			tableName, columnName, columnName, divisor, minMoney, maxMoney, columnName)
	case common.DatabaseTypePostgreSQL:
		updateSQL = fmt.Sprintf(`UPDATE "%s" SET "%s" = LEAST(GREATEST(ROUND(("%s"::numeric / %s), 8), %s), %s) WHERE "%s" <> 0`,
			tableName, columnName, columnName, divisor, minMoney, maxMoney, columnName)
	case common.DatabaseTypeSQLite:
		updateSQL = fmt.Sprintf(`UPDATE "%s" SET "%s" = min(max(round("%s" / %s, 8), %s), %s) WHERE "%s" <> 0`,
			tableName, columnName, columnName, divisor, minMoney, maxMoney, columnName)
	default:
		return fmt.Errorf("unsupported database type %s for value conversion of %s.%s", dbType, tableName, columnName)
	}
	result := db.Exec(updateSQL)
	if result.Error != nil {
		return fmt.Errorf("failed to convert %s.%s values to base money (divisor %s): %w", tableName, columnName, divisor, result.Error)
	}
	converted := result.RowsAffected
	atBound, err := countMoneyColumnAtBound(db, dbType, tableName, columnName, minMoney, maxMoney)
	if err != nil {
		common.SysLog(common.LogText("Warning: converted %d rows in %s.%s (divisor %s), bound audit unavailable: %v", converted, tableName, columnName, divisor, err))
		return nil
	}
	common.SysLog(common.LogText("Converted %d rows in %s.%s to base money (divisor %s); %d rows at ledger bound (verify: may include pre-existing bound values)",
		converted, tableName, columnName, divisor, atBound))
	return nil
}

func countMoneyColumnAtBound(db *gorm.DB, dbType common.DatabaseType, tableName, columnName, minMoney, maxMoney string) (int64, error) {
	var quote string
	switch dbType {
	case common.DatabaseTypeMySQL:
		quote = "`"
	case common.DatabaseTypePostgreSQL, common.DatabaseTypeSQLite:
		quote = `"`
	default:
		return 0, fmt.Errorf("unsupported database type %s", dbType)
	}
	var count int64
	if err := db.Table(tableName).
		Where(fmt.Sprintf("%s%s%s = %s OR %s%s%s = %s", quote, columnName, quote, maxMoney, quote, columnName, quote, minMoney)).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func migrateClickHouseMoneyColumn() error {
	if LOG_DB == nil {
		return fmt.Errorf("ClickHouse money ledger migration requires LOG_DB to be initialized")
	}
	if err := ensureMoneyLedgerMigrationTable(); err != nil {
		return err
	}
	// ClickHouse 无 options 表，取主库 options 快照（QuotaPerUnit），与主库/options 迁移一致。
	legacyUnits := readLegacyQuotaUnitsPerUSD()
	tableName := "logs"
	columnName := "quota"
	converted, err := hasMoneyLedgerMigration(moneyLedgerLogDB, tableName, columnName)
	if err != nil {
		return fmt.Errorf("ClickHouse money ledger migration for %s.%s: %w (backup advised)", tableName, columnName, err)
	}
	database := clickHouseLogDatabaseName()
	var colType string
	if err := LOG_DB.Raw(`SELECT type FROM system.columns WHERE database = ? AND table = 'logs' AND name = 'quota'`, database).Scan(&colType).Error; err != nil {
		if converted {
			common.SysLog(common.LogText("Warning: failed to query ClickHouse logs.quota type: %v", err))
			return nil
		}
		return fmt.Errorf("ClickHouse money ledger migration: failed to query logs.quota type: %w (backup advised)", err)
	}
	normalized := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(colType)), " ", "")
	if colType == "" {
		common.SysLog(common.LogText("Warning: ClickHouse logs.quota not found in database %s; skipping (created by DDL)", database))
		return nil
	}
	if normalized == "decimal(24,8)" && converted {
		return nil
	}
	var rows int64
	if err := LOG_DB.Raw("SELECT count() FROM logs").Scan(&rows).Error; err != nil {
		return fmt.Errorf("ClickHouse money ledger migration: %w (backup advised)", err)
	}
	if rows == 0 {
		// Empty table: nothing to scale. Align the type and record it.
		if normalized != "decimal(24,8)" {
			if err := LOG_DB.Exec(`ALTER TABLE logs MODIFY COLUMN quota Decimal(24,8) DEFAULT 0`).Error; err != nil {
				common.SysLog(common.LogText("Warning: failed to align empty ClickHouse logs.quota to Decimal(24,8): %v", err))
			}
		}
		if err := recordMoneyLedgerMigration(moneyLedgerLogDB, tableName, columnName); err != nil {
			return fmt.Errorf("ClickHouse money ledger migration: %w (backup advised)", err)
		}
		return nil
	}
	if normalized == "decimal(24,8)" {
		// Fail closed: decimal with data but no record may hold unconverted
		// quota units from an earlier incomplete migration.
		return moneyLedgerBlockedError(moneyLedgerLogDB, tableName, columnName, rows)
	}
	if converted {
		// Values already base money; align the type only.
		if err := LOG_DB.Exec(`ALTER TABLE logs MODIFY COLUMN quota Decimal(24,8) DEFAULT 0`).Error; err != nil {
			common.SysLog(common.LogText("Warning: failed to align converted ClickHouse logs.quota to Decimal(24,8): %v", err))
		}
		return nil
	}
	if !strings.HasPrefix(normalized, "int") && !strings.HasPrefix(normalized, "uint") {
		return fmt.Errorf("ClickHouse money ledger migration blocked: logs.quota uses unsupported type %s; convert manually to base money and record, or restore the pre-ledger backup", colType)
	}
	// MODIFY first (writing fractional money into the old integer column
	// would truncate), then scale with a synchronous mutation. The record is
	// written only after the mutation succeeds, so a crash fails closed.
	if err := LOG_DB.Exec(`ALTER TABLE logs MODIFY COLUMN quota Decimal(24,8) DEFAULT 0`).Error; err != nil {
		return fmt.Errorf("ClickHouse money ledger migration: failed to modify logs.quota type: %w (backup advised)", err)
	}
	divisor := formatLegacyUnitsLiteral(legacyUnits)
	rawExpr := fmt.Sprintf("quota / %s", divisor)
	maxMoney := common.MaxMoney.String()
	minMoney := common.MinMoney.String()
	updateSQL := fmt.Sprintf(`ALTER TABLE logs UPDATE quota = CAST(if(%[1]s > %[2]s, %[2]s, if(%[1]s < %[3]s, %[3]s, round(%[1]s, 8))), 'Decimal(24,8)') WHERE quota <> 0 SETTINGS mutations_sync = 1`, rawExpr, maxMoney, minMoney)
	if err := LOG_DB.Exec(updateSQL).Error; err != nil {
		return fmt.Errorf("ClickHouse money ledger migration: failed to convert logs.quota values (divisor %s): %w (backup advised)", divisor, err)
	}
	if err := recordMoneyLedgerMigration(moneyLedgerLogDB, tableName, columnName); err != nil {
		return fmt.Errorf("ClickHouse money ledger migration: %w (backup advised; values were converted but the record write failed, refusing to continue)", err)
	}
	common.SysLog(common.LogText("Successfully migrated ClickHouse logs.quota to Decimal(24,8) (divisor %s)", divisor))
	return nil
}

// clickHouseLogDatabaseName resolves the log database name from LOG_SQL_DSN
// so system.columns lookups never match a same-named table in another
// database on the shared ClickHouse instance.
func clickHouseLogDatabaseName() string {
	dsn := strings.TrimSpace(os.Getenv("LOG_SQL_DSN"))
	if dsn == "" {
		return "default"
	}
	parsed, err := url.Parse(normalizeClickHouseDSN(dsn))
	if err != nil {
		return "default"
	}
	if name := strings.Trim(parsed.Path, "/"); name != "" {
		return name
	}
	if name := strings.TrimSpace(parsed.Query().Get("database")); name != "" {
		return name
	}
	return "default"
}

func closeDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	err = sqlDB.Close()
	return err
}

func CloseDB() error {
	if LOG_DB != DB {
		err := closeDB(LOG_DB)
		if err != nil {
			return err
		}
	}
	return closeDB(DB)
}

// checkMySQLChineseSupport ensures the MySQL connection and current schema
// default charset/collation can store Chinese characters. It allows common
// Chinese-capable charsets (utf8mb4, utf8, gbk, big5, gb18030) and panics otherwise.
func checkMySQLChineseSupport(db *gorm.DB) error {
	// 仅检测：当前库默认字符集/排序规则 + 各表的排序规则（隐含字符集）

	// Read current schema defaults
	var schemaCharset, schemaCollation string
	err := db.Raw("SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = DATABASE()").Row().Scan(&schemaCharset, &schemaCollation)
	if err != nil {
		return fmt.Errorf("Failed to read schema default charset/collation: %v", err)
	}

	toLower := func(s string) string { return strings.ToLower(s) }
	// Allowed charsets that can store Chinese text
	allowedCharsets := map[string]string{
		"utf8mb4": "utf8mb4_",
		"utf8":    "utf8_",
		"gbk":     "gbk_",
		"big5":    "big5_",
		"gb18030": "gb18030_",
	}
	isChineseCapable := func(cs, cl string) bool {
		csLower := toLower(cs)
		clLower := toLower(cl)
		if prefix, ok := allowedCharsets[csLower]; ok {
			if clLower == "" {
				return true
			}
			return strings.HasPrefix(clLower, prefix)
		}
		// 如果仅提供了排序规则，尝试按排序规则前缀判断
		for _, prefix := range allowedCharsets {
			if strings.HasPrefix(clLower, prefix) {
				return true
			}
		}
		return false
	}

	// 1) 当前库默认值必须支持中文
	if !isChineseCapable(schemaCharset, schemaCollation) {
		return fmt.Errorf("Schema default charset/collation is not Chinese-capable: schema(%s/%s). Please set to utf8mb4/utf8/gbk/big5/gb18030",
			schemaCharset, schemaCollation)
	}

	// 2) 所有物理表的排序规则（隐含字符集）必须支持中文
	type tableInfo struct {
		Name      string
		Collation *string
	}
	var tables []tableInfo
	if err := db.Raw("SELECT TABLE_NAME, TABLE_COLLATION FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE = 'BASE TABLE'").Scan(&tables).Error; err != nil {
		return fmt.Errorf("Failed to read table collations: %v", err)
	}

	var badTables []string
	for _, t := range tables {
		// NULL 或空表示继承库默认设置，已在上面校验库默认，视为通过
		if t.Collation == nil || *t.Collation == "" {
			continue
		}
		cl := *t.Collation
		// 仅凭排序规则判断是否中文可用
		ok := false
		lower := strings.ToLower(cl)
		for _, prefix := range allowedCharsets {
			if strings.HasPrefix(lower, prefix) {
				ok = true
				break
			}
		}
		if !ok {
			badTables = append(badTables, fmt.Sprintf("%s(%s)", t.Name, cl))
		}
	}

	if len(badTables) > 0 {
		// 限制输出数量以避免日志过长
		maxShow := 20
		shown := badTables
		if len(shown) > maxShow {
			shown = shown[:maxShow]
		}
		return fmt.Errorf(
			"Found tables not Chinese-capable. Please fix their collation/charset. Examples (showing up to %d): %v",
			maxShow, shown,
		)
	}
	return nil
}

var (
	lastPingTime time.Time
	pingMutex    sync.Mutex
)

func PingDB() error {
	pingMutex.Lock()
	defer pingMutex.Unlock()

	if time.Since(lastPingTime) < time.Second*10 {
		return nil
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Print(common.LogText("Error getting sql.DB from GORM: %v", err))
		return err
	}

	err = sqlDB.Ping()
	if err != nil {
		log.Print(common.LogText("Error pinging DB: %v", err))
		return err
	}

	lastPingTime = time.Now()
	common.SysLog(common.LogText("Database pinged successfully"))
	return nil
}
