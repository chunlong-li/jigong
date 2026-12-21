package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Open 打开（必要时创建）SQLite 数据库。
func Open(dir string) (*sql.DB, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	path := filepath.Join(dir, "jigong.db")
	// 兼容旧文件名：gongji.db → jigong.db
	if _, err := os.Stat(path); os.IsNotExist(err) {
		old := filepath.Join(dir, "gongji.db")
		if _, e := os.Stat(old); e == nil {
			_ = os.Rename(old, path)
			_ = os.Rename(old+"-wal", path+"-wal")
			_ = os.Rename(old+"-shm", path+"-shm")
		}
	}
	dsn := "file:" + path +
		"?_pragma=busy_timeout(5000)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=foreign_keys(1)" +
		"&_pragma=synchronous(NORMAL)"

	d, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// modernc.org/sqlite 单写者模型：限制连接数可避免 SQLITE_BUSY。
	d.SetMaxOpenConns(1)
	d.SetMaxIdleConns(1)
	if err := d.Ping(); err != nil {
		return nil, err
	}
	if err := Migrate(d); err != nil {
		return nil, err
	}
	return d, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	username      TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	last_login    TEXT NOT NULL DEFAULT '',
	created_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS projects (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	name            TEXT NOT NULL,
	site_address    TEXT NOT NULL DEFAULT '',
	client          TEXT NOT NULL DEFAULT '',
	contact         TEXT NOT NULL DEFAULT '',
	contract_amount REAL NOT NULL DEFAULT 0,
	start_date      TEXT NOT NULL DEFAULT '',
	status          TEXT NOT NULL DEFAULT 'active',
	contract_type   TEXT NOT NULL DEFAULT '包工包料',
	remark          TEXT NOT NULL DEFAULT '',
	created_at      TEXT NOT NULL,
	updated_at      TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS workers (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	name         TEXT NOT NULL,
	phone        TEXT NOT NULL DEFAULT '',
	id_card      TEXT NOT NULL DEFAULT '',
	internal_rate REAL NOT NULL DEFAULT 0,
	external_rate REAL NOT NULL DEFAULT 0,
	overtime_rate REAL NOT NULL DEFAULT 0,
	remark       TEXT NOT NULL DEFAULT '',
	created_at   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS worklogs (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
	worker_id  INTEGER NOT NULL REFERENCES workers(id) ON DELETE RESTRICT,
	work_date  TEXT NOT NULL,
	mode       TEXT NOT NULL DEFAULT 'day',
	day_type   TEXT NOT NULL DEFAULT '',
	quantity   REAL NOT NULL DEFAULT 0,
	unit_price REAL NOT NULL DEFAULT 0,
	amount     REAL NOT NULL DEFAULT 0,
	content    TEXT NOT NULL DEFAULT '',
	remark     TEXT NOT NULL DEFAULT '',
	settled_at TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_worklogs_project_date ON worklogs(project_id, work_date);
CREATE INDEX IF NOT EXISTS idx_worklogs_worker ON worklogs(worker_id);

CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT PRIMARY KEY,
	username   TEXT NOT NULL DEFAULT '',
	expires_at TEXT NOT NULL,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS wage_settlements (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	project_id     INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
	worker_id      INTEGER NOT NULL REFERENCES workers(id) ON DELETE CASCADE,
	period_start   TEXT NOT NULL DEFAULT '',
	period_end     TEXT NOT NULL DEFAULT '',
	days           REAL NOT NULL DEFAULT 0,
	overtime_hours REAL NOT NULL DEFAULT 0,
	overtime_count INTEGER NOT NULL DEFAULT 0,
	hour_qty       REAL NOT NULL DEFAULT 0,
	piece_qty      REAL NOT NULL DEFAULT 0,
	amount         REAL NOT NULL DEFAULT 0,
	remark         TEXT NOT NULL DEFAULT '',
	created_at     TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_wage_settle_worker ON wage_settlements(worker_id, project_id);

CREATE TABLE IF NOT EXISTS price_categories (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	kind       TEXT NOT NULL DEFAULT 'material',
	name       TEXT NOT NULL,
	created_at TEXT NOT NULL,
	UNIQUE(kind, name)
);

CREATE TABLE IF NOT EXISTS price_items (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	kind       TEXT NOT NULL DEFAULT 'material',
	category   TEXT NOT NULL DEFAULT '',
	name       TEXT NOT NULL,
	spec       TEXT NOT NULL DEFAULT '',
	unit       TEXT NOT NULL DEFAULT '',
	price      REAL NOT NULL DEFAULT 0,
	client_price REAL NOT NULL DEFAULT 0,
	price_only REAL NOT NULL DEFAULT 0,
	client_price_only REAL NOT NULL DEFAULT 0,
	remark     TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_price_items_kind ON price_items(kind);

CREATE TABLE IF NOT EXISTS app_settings (
	k TEXT PRIMARY KEY,
	v TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS material_lists (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	quotation_id INTEGER NOT NULL DEFAULT 0,
	project_id   INTEGER NOT NULL DEFAULT 0,
	title        TEXT NOT NULL DEFAULT '',
	project_name TEXT NOT NULL DEFAULT '',
	client       TEXT NOT NULL DEFAULT '',
	total        REAL NOT NULL DEFAULT 0,
	created_at   TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS material_list_items (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	list_id  INTEGER NOT NULL REFERENCES material_lists(id) ON DELETE CASCADE,
	name     TEXT NOT NULL,
	unit     TEXT NOT NULL DEFAULT '',
	qty      REAL NOT NULL DEFAULT 0,
	price    REAL NOT NULL DEFAULT 0,
	amount   REAL NOT NULL DEFAULT 0,
	sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_material_list_items ON material_list_items(list_id, sort_order);

CREATE TABLE IF NOT EXISTS size_rules (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	kind       TEXT NOT NULL,
	params     TEXT NOT NULL DEFAULT '',
	remark     TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS calc_books (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	remark     TEXT NOT NULL DEFAULT '',
	vars       TEXT NOT NULL DEFAULT '[]',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS calc_book_rows (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	book_id    INTEGER NOT NULL,
	part       TEXT NOT NULL DEFAULT '',
	name       TEXT NOT NULL DEFAULT '',
	formula    TEXT NOT NULL DEFAULT '',
	unit       TEXT NOT NULL DEFAULT '',
	qty        REAL NOT NULL DEFAULT 0,
	price      REAL NOT NULL DEFAULT 0,
	memo       TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS calc_templates (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	kind       TEXT NOT NULL DEFAULT 'user',
	unit       TEXT NOT NULL DEFAULT '㎡',
	note       TEXT NOT NULL DEFAULT '',
	items      TEXT NOT NULL DEFAULT '[]',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS calc_rooms (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	kind       TEXT NOT NULL,
	room       TEXT NOT NULL DEFAULT '',
	params     TEXT NOT NULL DEFAULT '',
	qty        REAL NOT NULL DEFAULT 0,
	unit       TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_calc_rooms ON calc_rooms(id);

CREATE TABLE IF NOT EXISTS calc_rules (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	category   TEXT NOT NULL DEFAULT '',
	edited     INTEGER NOT NULL DEFAULT 0,
	note       TEXT NOT NULL DEFAULT '',
	builtin    INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS calc_rule_items (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	rule_id       INTEGER NOT NULL REFERENCES calc_rules(id) ON DELETE CASCADE,
	material_name TEXT NOT NULL,
	unit          TEXT NOT NULL DEFAULT '',
	basis         TEXT NOT NULL DEFAULT 'area',
	piece_len     REAL NOT NULL DEFAULT 0,
	piece_spec    TEXT NOT NULL DEFAULT '',
	round_mode    TEXT NOT NULL DEFAULT 'whole',
	factor        REAL NOT NULL DEFAULT 1,
	loss_rate     REAL NOT NULL DEFAULT 0,
	sort_order    INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_calc_rule_items ON calc_rule_items(rule_id, sort_order);

CREATE TABLE IF NOT EXISTS material_rules (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	labor_category TEXT NOT NULL DEFAULT '',
	labor_name     TEXT NOT NULL,
	material_id    INTEGER NOT NULL REFERENCES price_items(id) ON DELETE CASCADE,
	factor         REAL NOT NULL DEFAULT 1,
	loss_rate      REAL NOT NULL DEFAULT 0,
	remark         TEXT NOT NULL DEFAULT '',
	created_at     TEXT NOT NULL,
	UNIQUE(labor_category, labor_name, material_id)
);
CREATE INDEX IF NOT EXISTS idx_material_rules_labor ON material_rules(labor_category, labor_name);

CREATE TABLE IF NOT EXISTS materials (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
	in_date    TEXT NOT NULL,
	name       TEXT NOT NULL,
	spec       TEXT NOT NULL DEFAULT '',
	unit       TEXT NOT NULL DEFAULT '',
	quantity   REAL NOT NULL DEFAULT 0,
	unit_price REAL NOT NULL DEFAULT 0,
	amount     REAL NOT NULL DEFAULT 0,
	supplier   TEXT NOT NULL DEFAULT '',
	remark     TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_materials_project_date ON materials(project_id, in_date);

CREATE TABLE IF NOT EXISTS customers (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	category   TEXT NOT NULL DEFAULT '',
	contact    TEXT NOT NULL DEFAULT '',
	phone      TEXT NOT NULL DEFAULT '',
	address    TEXT NOT NULL DEFAULT '',
	remark     TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_customers_name ON customers(name);

CREATE TABLE IF NOT EXISTS customer_payments (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
	amount      REAL NOT NULL DEFAULT 0,
	note        TEXT NOT NULL DEFAULT '',
	paid_at     TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_customer_payments ON customer_payments(customer_id, id);

CREATE TABLE IF NOT EXISTS settlement_payments (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	settlement_id INTEGER NOT NULL REFERENCES settlements(id) ON DELETE CASCADE,
	amount        REAL NOT NULL DEFAULT 0,
	source        TEXT NOT NULL DEFAULT 'manual',
	note          TEXT NOT NULL DEFAULT '',
	paid_at       TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_settlement_payments ON settlement_payments(settlement_id, id);

CREATE TABLE IF NOT EXISTS quotations (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	project_id    INTEGER REFERENCES projects(id) ON DELETE CASCADE,
	project_name  TEXT NOT NULL DEFAULT '',
	contract_type TEXT NOT NULL DEFAULT '包工包料',
	quote_no    TEXT NOT NULL DEFAULT '',
	quote_date  TEXT NOT NULL,
	client      TEXT NOT NULL DEFAULT '',
	title       TEXT NOT NULL DEFAULT '报价单',
	tax_rate    REAL NOT NULL DEFAULT 0,
	subtotal    REAL NOT NULL DEFAULT 0,
	tax_amount  REAL NOT NULL DEFAULT 0,
	total       REAL NOT NULL DEFAULT 0,
	remark      TEXT NOT NULL DEFAULT '',
	completed   INTEGER NOT NULL DEFAULT 0,
	completed_at TEXT NOT NULL DEFAULT '',
	accepted    INTEGER NOT NULL DEFAULT 0,
	accepted_at TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS quotation_items (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	quotation_id INTEGER NOT NULL REFERENCES quotations(id) ON DELETE CASCADE,
	room         TEXT NOT NULL DEFAULT '',
	name         TEXT NOT NULL,
	spec         TEXT NOT NULL DEFAULT '',
	unit         TEXT NOT NULL DEFAULT '',
	quantity     REAL NOT NULL DEFAULT 0,
	unit_price   REAL NOT NULL DEFAULT 0,
	amount       REAL NOT NULL DEFAULT 0,
	sort_order   INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_quotation_items_q ON quotation_items(quotation_id);

CREATE TABLE IF NOT EXISTS settlements (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	project_id      INTEGER REFERENCES projects(id) ON DELETE CASCADE,
	project_name    TEXT NOT NULL DEFAULT '',
	contract_type   TEXT NOT NULL DEFAULT '包工包料',
	settle_no       TEXT NOT NULL DEFAULT '',
	settle_date     TEXT NOT NULL,
	period_start    TEXT NOT NULL DEFAULT '',
	period_end      TEXT NOT NULL DEFAULT '',
	payee           TEXT NOT NULL DEFAULT '',
	title           TEXT NOT NULL DEFAULT '结算单',
	work_amount     REAL NOT NULL DEFAULT 0,
	material_amount REAL NOT NULL DEFAULT 0,
	deduction       REAL NOT NULL DEFAULT 0,
	payable         REAL NOT NULL DEFAULT 0,
	remark          TEXT NOT NULL DEFAULT '',
	settled         INTEGER NOT NULL DEFAULT 0,
	settled_at      TEXT NOT NULL DEFAULT '',
	created_at      TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settlement_items (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	settlement_id INTEGER NOT NULL REFERENCES settlements(id) ON DELETE CASCADE,
	category      TEXT NOT NULL DEFAULT '记工',
	room          TEXT NOT NULL DEFAULT '',
	name          TEXT NOT NULL,
	spec          TEXT NOT NULL DEFAULT '',
	unit          TEXT NOT NULL DEFAULT '',
	quantity      REAL NOT NULL DEFAULT 0,
	unit_price    REAL NOT NULL DEFAULT 0,
	amount        REAL NOT NULL DEFAULT 0,
	sort_order    INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_settlement_items_s ON settlement_items(settlement_id);
`

// Migrate 建表（幂等），并把老库的 default_rate 迁到 internal_rate。
func Migrate(d *sql.DB) error {
	if _, err := d.Exec(schema); err != nil {
		return err
	}
	if err := migrateWorkers(d); err != nil {
		return err
	}
	if err := migrateQuotations(d); err != nil {
		return err
	}
	if err := migrateSettlements(d); err != nil {
		return err
	}
	// 分类表种子数据
	if _, err := d.Exec(`INSERT OR IGNORE INTO price_categories (kind, name, created_at)
		SELECT kind, category, datetime('now','localtime') FROM price_items
		WHERE category <> '' GROUP BY kind, category`); err != nil {
		return err
	}
	pcols2, err := tableColumns(d, "price_items")
	if err != nil {
		return err
	}
	// 施工价格合并：包工包料 / 包工 合成一类，每条同时带「包工包料价」和「包工价」
	if !pcols2["price_only"] {
		if _, err := d.Exec(`ALTER TABLE price_items ADD COLUMN price_only REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !pcols2["client_price_only"] {
		if _, err := d.Exec(`ALTER TABLE price_items ADD COLUMN client_price_only REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if err := migrateLaborKinds(d); err != nil {
		return err
	}
	qiCols, err := tableColumns(d, "quotation_items")
	if err != nil {
		return err
	}
	if !qiCols["size_rule_id"] {
		if _, err := d.Exec(`ALTER TABLE quotation_items ADD COLUMN size_rule_id INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !qiCols["size_kind"] {
		if _, err := d.Exec(`ALTER TABLE quotation_items ADD COLUMN size_kind TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !qiCols["size_params"] {
		if _, err := d.Exec(`ALTER TABLE quotation_items ADD COLUMN size_params TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !qiCols["size_mats"] {
		if _, err := d.Exec(`ALTER TABLE quotation_items ADD COLUMN size_mats TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !qiCols["calc_rule_id"] {
		if _, err := d.Exec(`ALTER TABLE quotation_items ADD COLUMN calc_rule_id INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !qiCols["price_mode"] {
		if _, err := d.Exec(`ALTER TABLE quotation_items ADD COLUMN price_mode TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}

	qcols, err := tableColumns(d, "quotations")
	if err != nil {
		return err
	}
	qicols, err := tableColumns(d, "quotation_items")
	if err != nil {
		return err
	}
	if !qicols["room"] {
		if _, err := d.Exec(`ALTER TABLE quotation_items ADD COLUMN room TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !qcols["room"] {
		if _, err := d.Exec(`ALTER TABLE quotations ADD COLUMN room TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !qcols["quote_type"] {
		if _, err := d.Exec(`ALTER TABLE quotations ADD COLUMN quote_type TEXT NOT NULL DEFAULT '客户报价'`); err != nil {
			return err
		}
	}
	ucols, err := tableColumns(d, "users")
	if err != nil {
		return err
	}
	if !ucols["last_login"] {
		if _, err := d.Exec(`ALTER TABLE users ADD COLUMN last_login TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
		// 老库已在用：视为登录过，避免升级后又弹一次默认账号提示
		if _, err := d.Exec(`UPDATE users SET last_login = created_at WHERE last_login = ''`); err != nil {
			return err
		}
	}
	if !pcols2["client_price"] {
		if _, err := d.Exec(`ALTER TABLE price_items ADD COLUMN client_price REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !pcols2["category"] {
		if _, err := d.Exec(`ALTER TABLE price_items ADD COLUMN category TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

func tableColumns(d *sql.DB, table string) (map[string]bool, error) {
	rows, err := d.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols[name] = true
	}
	return cols, nil
}

// migrateQuotations 让报价单不再强制关联已有项目（未中标也能先报价）。
func migrateQuotations(d *sql.DB) error {
	cols, err := tableColumns(d, "quotations")
	if err != nil {
		return err
	}
	if cols["project_name"] {
		return nil
	}
	ctx := context.Background()
	conn, err := d.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmts := []string{
		`CREATE TABLE quotations_new (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id    INTEGER REFERENCES projects(id) ON DELETE CASCADE,
			project_name  TEXT NOT NULL DEFAULT '',
			room          TEXT NOT NULL DEFAULT '',
			contract_type TEXT NOT NULL DEFAULT '包工包料',
			quote_type    TEXT NOT NULL DEFAULT '客户报价',
			quote_no      TEXT NOT NULL DEFAULT '',
			quote_date    TEXT NOT NULL,
			client        TEXT NOT NULL DEFAULT '',
			title         TEXT NOT NULL DEFAULT '报价单',
			tax_rate      REAL NOT NULL DEFAULT 0,
			subtotal      REAL NOT NULL DEFAULT 0,
			tax_amount    REAL NOT NULL DEFAULT 0,
			total         REAL NOT NULL DEFAULT 0,
			remark        TEXT NOT NULL DEFAULT '',
			created_at    TEXT NOT NULL
		)`,
		`INSERT INTO quotations_new
			(id, project_id, quote_no, quote_date, client, title, tax_rate, subtotal, tax_amount, total, remark, created_at)
		 SELECT id, project_id, quote_no, quote_date, client, title, tax_rate, subtotal, tax_amount, total, remark, created_at
		 FROM quotations`,
		`DROP TABLE quotations`,
		`ALTER TABLE quotations_new RENAME TO quotations`,
	}
	for _, q := range stmts {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, `PRAGMA foreign_keys=ON`)
	return err
}

// migrateSettlements 让结算单支持「自定义项目」（不必须关联已有项目）。
func migrateSettlements(d *sql.DB) error {
	cols, err := tableColumns(d, "settlements")
	if err != nil {
		return err
	}
	if cols["project_name"] {
		return nil
	}
	ctx := context.Background()
	conn, err := d.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmts := []string{
		`CREATE TABLE settlements_new (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id      INTEGER REFERENCES projects(id) ON DELETE CASCADE,
			project_name    TEXT NOT NULL DEFAULT '',
			room            TEXT NOT NULL DEFAULT '',
			contract_type   TEXT NOT NULL DEFAULT '包工包料',
			settle_no       TEXT NOT NULL DEFAULT '',
			settle_date     TEXT NOT NULL,
			period_start    TEXT NOT NULL DEFAULT '',
			period_end      TEXT NOT NULL DEFAULT '',
			payee           TEXT NOT NULL DEFAULT '',
			title           TEXT NOT NULL DEFAULT '结算单',
			work_amount     REAL NOT NULL DEFAULT 0,
			material_amount REAL NOT NULL DEFAULT 0,
			deduction       REAL NOT NULL DEFAULT 0,
			payable         REAL NOT NULL DEFAULT 0,
			received        REAL NOT NULL DEFAULT 0,
			remark          TEXT NOT NULL DEFAULT '',
			created_at      TEXT NOT NULL
		)`,
		`INSERT INTO settlements_new
			(id, project_id, settle_no, settle_date, period_start, period_end, payee, title,
			 work_amount, material_amount, deduction, payable, remark, created_at)
		 SELECT id, project_id, settle_no, settle_date, period_start, period_end, payee, title,
			 work_amount, material_amount, deduction, payable, remark, created_at
		 FROM settlements`,
		`DROP TABLE settlements`,
		`ALTER TABLE settlements_new RENAME TO settlements`,
	}
	for _, q := range stmts {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, `PRAGMA foreign_keys=ON`)
	return err
}

func migrateWorkers(d *sql.DB) error {
	cols, err := tableColumns(d, "workers")
	if err != nil {
		return err
	}
	if cols["default_rate"] && !cols["internal_rate"] {
		if _, err := d.Exec(`ALTER TABLE workers RENAME COLUMN default_rate TO internal_rate`); err != nil {
			return err
		}
		cols["internal_rate"] = true
	}
	if !cols["internal_rate"] {
		if _, err := d.Exec(`ALTER TABLE workers ADD COLUMN internal_rate REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !cols["external_rate"] {
		if _, err := d.Exec(`ALTER TABLE workers ADD COLUMN external_rate REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !cols["overtime_rate"] {
		if _, err := d.Exec(`ALTER TABLE workers ADD COLUMN overtime_rate REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}

	wcols, err := tableColumns(d, "worklogs")
	if err != nil {
		return err
	}
	if !wcols["day_type"] {
		if _, err := d.Exec(`ALTER TABLE worklogs ADD COLUMN day_type TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	pcols, err := tableColumns(d, "projects")
	if err != nil {
		return err
	}
	stcols, err := tableColumns(d, "settlements")
	if err != nil {
		return err
	}
	if !stcols["room"] {
		if _, err := d.Exec(`ALTER TABLE settlements ADD COLUMN room TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !stcols["received"] {
		if _, err := d.Exec(`ALTER TABLE settlements ADD COLUMN received REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
		if _, err := d.Exec(`UPDATE settlements SET received = payable WHERE received = 0`); err != nil {
			return err
		}
	}
	if !stcols["customer_id"] {
		if _, err := d.Exec(`ALTER TABLE settlements ADD COLUMN customer_id INTEGER DEFAULT NULL`); err != nil {
			return err
		}
	}
	if !stcols["settled"] {
		if _, err := d.Exec(`ALTER TABLE settlements ADD COLUMN settled INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !stcols["settled_at"] {
		if _, err := d.Exec(`ALTER TABLE settlements ADD COLUMN settled_at TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	qcols, err := tableColumns(d, "quotations")
	if err != nil {
		return err
	}
	if !qcols["customer_id"] {
		if _, err := d.Exec(`ALTER TABLE quotations ADD COLUMN customer_id INTEGER DEFAULT NULL`); err != nil {
			return err
		}
	}
	if !qcols["accepted"] {
		if _, err := d.Exec(`ALTER TABLE quotations ADD COLUMN accepted INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !qcols["accepted_at"] {
		if _, err := d.Exec(`ALTER TABLE quotations ADD COLUMN accepted_at TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !qcols["completed"] {
		if _, err := d.Exec(`ALTER TABLE quotations ADD COLUMN completed INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !qcols["completed_at"] {
		if _, err := d.Exec(`ALTER TABLE quotations ADD COLUMN completed_at TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	scols, err := tableColumns(d, "settlement_items")
	if err != nil {
		return err
	}
	if !scols["room"] {
		if _, err := d.Exec(`ALTER TABLE settlement_items ADD COLUMN room TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !scols["price_mode"] {
		if _, err := d.Exec(`ALTER TABLE settlement_items ADD COLUMN price_mode TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !scols["spec"] {
		if _, err := d.Exec(`ALTER TABLE settlement_items ADD COLUMN spec TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !scols["unit"] {
		if _, err := d.Exec(`ALTER TABLE settlement_items ADD COLUMN unit TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !pcols["contract_type"] {
		if _, err := d.Exec(`ALTER TABLE projects ADD COLUMN contract_type TEXT NOT NULL DEFAULT '包工包料'`); err != nil {
			return err
		}
	}
	if cols, err := tableColumns(d, "calc_rules"); err == nil && !cols["edited"] {
		if _, err := d.Exec(`ALTER TABLE calc_rules ADD COLUMN edited INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if cols, err := tableColumns(d, "calc_rules"); err == nil && !cols["category"] {
		if _, err := d.Exec(`ALTER TABLE calc_rules ADD COLUMN category TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}

	if cols, err := tableColumns(d, "price_items"); err == nil && !cols["price_area"] {
		if _, err := d.Exec(`ALTER TABLE price_items ADD COLUMN price_area REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if cols, err := tableColumns(d, "price_items"); err == nil && !cols["piece_len"] {
		if _, err := d.Exec(`ALTER TABLE price_items ADD COLUMN piece_len REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
		if _, err := d.Exec(`ALTER TABLE price_items ADD COLUMN piece_area REAL NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}

	if cols, err := tableColumns(d, "calc_rule_items"); err == nil {
		if !cols["basis"] {
			if _, err := d.Exec(`ALTER TABLE calc_rule_items ADD COLUMN basis TEXT NOT NULL DEFAULT 'area'`); err != nil {
				return err
			}
		}
		if !cols["piece_len"] {
			if _, err := d.Exec(`ALTER TABLE calc_rule_items ADD COLUMN piece_len REAL NOT NULL DEFAULT 0`); err != nil {
				return err
			}
		}
		if !cols["piece_spec"] {
			if _, err := d.Exec(`ALTER TABLE calc_rule_items ADD COLUMN piece_spec TEXT NOT NULL DEFAULT ''`); err != nil {
				return err
			}
		}
		if !cols["round_mode"] {
			if _, err := d.Exec(`ALTER TABLE calc_rule_items ADD COLUMN round_mode TEXT NOT NULL DEFAULT 'whole'`); err != nil {
				return err
			}
		}
	}

	if cols, err := tableColumns(d, "quotations"); err == nil && !cols["abandoned"] {
		if _, err := d.Exec(`ALTER TABLE quotations ADD COLUMN abandoned INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}

	// 结算单/报价单只填了客户名、没绑客户档案：按名字回填 customer_id（保证客户页统计正确）
	if _, err := d.Exec(`UPDATE settlements SET customer_id =
		(SELECT c.id FROM customers c WHERE c.name = TRIM(settlements.payee) LIMIT 1)
		WHERE COALESCE(customer_id, 0) = 0 AND TRIM(COALESCE(payee, '')) <> ''
		  AND EXISTS (SELECT 1 FROM customers c WHERE c.name = TRIM(settlements.payee))`); err != nil {
		return err
	}
	if _, err := d.Exec(`UPDATE quotations SET customer_id =
		(SELECT c.id FROM customers c WHERE c.name = TRIM(quotations.client) LIMIT 1)
		WHERE COALESCE(customer_id, 0) = 0 AND TRIM(COALESCE(client, '')) <> ''
		  AND EXISTS (SELECT 1 FROM customers c WHERE c.name = TRIM(quotations.client))`); err != nil {
		return err
	}

	if cols, err := tableColumns(d, "projects"); err == nil && !cols["customer_id"] {
		if _, err := d.Exec(`ALTER TABLE projects ADD COLUMN customer_id INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}

	// 老数据：项目的「客户」被误填成项目名，清掉；再按报价单把客户绑回来
	if _, err := d.Exec(`UPDATE projects SET client = '' WHERE TRIM(client) <> '' AND TRIM(client) = TRIM(name)`); err != nil {
		return err
	}
	if _, err := d.Exec(`UPDATE projects SET customer_id =
		(SELECT c.id FROM customers c WHERE c.name = TRIM(projects.client) LIMIT 1)
		WHERE COALESCE(customer_id,0) = 0 AND TRIM(COALESCE(client,'')) <> ''
		  AND EXISTS (SELECT 1 FROM customers c WHERE c.name = TRIM(projects.client))`); err != nil {
		return err
	}
	if _, err := d.Exec(`UPDATE projects SET customer_id = COALESCE((SELECT q.customer_id FROM quotations q
		WHERE q.project_id = projects.id AND COALESCE(q.customer_id,0) > 0 ORDER BY q.id DESC LIMIT 1), 0)
		WHERE COALESCE(customer_id,0) = 0`); err != nil {
		return err
	}

	// 删除误加的「材料预算」价目数据（该分类已废弃）
	if _, err := d.Exec(`DELETE FROM price_items WHERE kind = 'budget'`); err != nil {
		return err
	}
	if _, err := d.Exec(`DELETE FROM price_categories WHERE kind = 'budget'`); err != nil {
		return err
	}

	// 历史脏数据自愈：有已收记录的结算单，单头已收按记录合计重算（防两者漂移导致负数）
	if _, err := d.Exec(`UPDATE settlements SET received = (
			SELECT COALESCE(SUM(sp.amount), 0) FROM settlement_payments sp WHERE sp.settlement_id = settlements.id
		)
		WHERE EXISTS (SELECT 1 FROM settlement_payments sp WHERE sp.settlement_id = settlements.id)
		  AND ABS(received - (SELECT COALESCE(SUM(sp.amount), 0) FROM settlement_payments sp WHERE sp.settlement_id = settlements.id)) > 0.005`); err != nil {
		return err
	}

	// 历史脏数据自愈：已收金额不允许为负数（曾因删除记录/旧版覆盖式输入产生）
	if _, err := d.Exec(`UPDATE settlements SET received = 0 WHERE received < 0`); err != nil {
		return err
	}
	if !wcols["settled_at"] {
		if _, err := d.Exec(`ALTER TABLE worklogs ADD COLUMN settled_at TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

// migrateLaborKinds 把 labor_all / labor_only 合并成 labor：
//   - 包工行的价格搬进 price_only / client_price_only
//   - 同名同分类的包工行合并进包工包料行后删除
//   - 剩下的包工行转成 labor（包工包料价留空）
func migrateLaborKinds(d *sql.DB) error {
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM price_items WHERE kind IN ('labor_all','labor_only')`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	// 1) 包工价先存起来
	if _, err := d.Exec(`UPDATE price_items SET price_only = price, client_price_only = client_price WHERE kind = 'labor_only'`); err != nil {
		return err
	}
	// 2) 同名同分类的包工行：把包工价并到包工包料行，然后删掉
	if _, err := d.Exec(`UPDATE price_items AS a SET
			price_only = COALESCE((SELECT b.price FROM price_items b
				WHERE b.kind='labor_only' AND b.category=a.category AND b.name=a.name
				ORDER BY b.id LIMIT 1), a.price_only),
			client_price_only = COALESCE((SELECT b.client_price FROM price_items b
				WHERE b.kind='labor_only' AND b.category=a.category AND b.name=a.name
				ORDER BY b.id LIMIT 1), a.client_price_only)
		WHERE a.kind='labor_all'
		  AND EXISTS (SELECT 1 FROM price_items b
				WHERE b.kind='labor_only' AND b.category=a.category AND b.name=a.name)`); err != nil {
		return err
	}
	if _, err := d.Exec(`DELETE FROM price_items WHERE kind='labor_only'
		AND EXISTS (SELECT 1 FROM price_items b WHERE b.kind='labor_all'
			AND b.category=price_items.category AND b.name=price_items.name)`); err != nil {
		return err
	}
	// 3) 剩下的包工行转 labor（包工包料价清零）
	if _, err := d.Exec(`UPDATE price_items SET kind='labor', price=0, client_price=0 WHERE kind='labor_only'`); err != nil {
		return err
	}
	if _, err := d.Exec(`UPDATE price_items SET kind='labor' WHERE kind='labor_all'`); err != nil {
		return err
	}
	// 4) 分类表同步：把 labor_all / labor_only 的分类并到 labor
	if _, err := d.Exec(`INSERT OR IGNORE INTO price_categories (kind, name, created_at)
		SELECT 'labor', name, created_at FROM price_categories WHERE kind IN ('labor_all','labor_only')`); err != nil {
		return err
	}
	if _, err := d.Exec(`DELETE FROM price_categories WHERE kind IN ('labor_all','labor_only')`); err != nil {
		return err
	}
	if _, err := d.Exec(`INSERT OR IGNORE INTO price_categories (kind, name, created_at)
		SELECT DISTINCT kind, category, datetime('now','localtime') FROM price_items
		WHERE category <> ''`); err != nil {
		return err
	}
	return nil
}
