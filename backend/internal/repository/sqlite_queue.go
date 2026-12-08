package repository

import (
	"database/sql"

	"antrean-rs/internal/domain"
	_ "modernc.org/sqlite"
)

type sqliteQueueRepo struct {
	db *sql.DB
}

func NewSqliteQueueRepo(db *sql.DB) domain.QueueRepository {
	repo := &sqliteQueueRepo{db: db}
	repo.initTable()
	return repo
}

func (r *sqliteQueueRepo) initTable() {
	query := `
	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		prefix TEXT NOT NULL,
		is_active INTEGER DEFAULT 1,
		daily_quota INTEGER NOT NULL DEFAULT 100,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS desks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		number TEXT NOT NULL UNIQUE,
		is_active INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS desk_categories (
		desk_id INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		PRIMARY KEY (desk_id, category_id),
		FOREIGN KEY (desk_id) REFERENCES desks(id) ON DELETE CASCADE,
		FOREIGN KEY (category_id) REFERENCES categories(id)
	);

	CREATE TABLE IF NOT EXISTS vouchers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		code TEXT NOT NULL UNIQUE,
		priority INTEGER NOT NULL DEFAULT 0,
		is_active INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS queues (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		category_id INTEGER NOT NULL,
		queue_number TEXT NOT NULL,
		sequence_number INTEGER NOT NULL,
		status TEXT CHECK(status IN ('waiting', 'called', 'completed', 'skipped')) DEFAULT 'waiting',
		loket_number TEXT NULL,
		called_at DATETIME NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (category_id) REFERENCES categories(id)
	);

	CREATE TABLE IF NOT EXISTS settings (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		config TEXT NOT NULL
	);
	`
	if _, err := r.db.Exec(query); err != nil {
		panic("Gagal menginisialisasi tabel database: " + err.Error())
	}
	if err := r.ensureCategoryQuotaColumn(); err != nil {
		panic("Gagal memperbarui skema kategori: " + err.Error())
	}
	_, err := r.db.Exec(`
		INSERT OR IGNORE INTO settings (id, config) VALUES (1, ?)
	`, `{"name":"RSUD Sehat Central","address":"Jl. Kesehatan No. 1, Jakarta","video":"","running":"Selamat datang di RSUD Sehat Central","template":"Nomor antrean {nomor}, silakan menuju ke {loket}","rate":1,"pitch":1,"header":"RSUD SEHAT CENTRAL","footer":"Terima kasih, semoga lekas sembuh.","open":"07:00","close":"16:00","reset":true}`)
	if err != nil {
		panic("Gagal menyiapkan pengaturan default: " + err.Error())
	}

	_, err = r.db.Exec(`
		INSERT INTO categories (name, prefix)
		SELECT 'Pasien Umum', 'A'
		WHERE NOT EXISTS (SELECT 1 FROM categories WHERE id = 1);

		INSERT INTO categories (name, prefix)
		SELECT 'Pasien BPJS', 'B'
		WHERE NOT EXISTS (SELECT 1 FROM categories WHERE id = 2);

		INSERT INTO categories (name, prefix)
		SELECT 'Asuransi / VIP', 'C'
		WHERE NOT EXISTS (SELECT 1 FROM categories WHERE id = 3);
	`)
	if err != nil {
		panic("Gagal menyiapkan kategori default: " + err.Error())
	}
	_, err = r.db.Exec(`
		INSERT INTO desks (name, number)
		SELECT 'Loket 1', '01'
		WHERE NOT EXISTS (SELECT 1 FROM desks WHERE number = '01');

		INSERT INTO desks (name, number)
		SELECT 'Loket 2', '02'
		WHERE NOT EXISTS (SELECT 1 FROM desks WHERE number = '02');

		INSERT INTO desks (name, number)
		SELECT 'Loket 3', '03'
		WHERE NOT EXISTS (SELECT 1 FROM desks WHERE number = '03');

		INSERT OR IGNORE INTO desk_categories (desk_id, category_id)
		SELECT desks.id, categories.id FROM desks, categories
		WHERE desks.number = '01' AND categories.id = 1;

		INSERT OR IGNORE INTO desk_categories (desk_id, category_id)
		SELECT desks.id, categories.id FROM desks, categories
		WHERE desks.number = '02' AND categories.id = 2;

		INSERT OR IGNORE INTO desk_categories (desk_id, category_id)
		SELECT desks.id, categories.id FROM desks, categories
		WHERE desks.number = '03' AND categories.id = 3;
	`)
	if err != nil {
		panic("Gagal menyiapkan loket default: " + err.Error())
	}
}

func (r *sqliteQueueRepo) ensureCategoryQuotaColumn() error {
	rows, err := r.db.Query(`PRAGMA table_info(categories)`)
	if err != nil {
		return err
	}
	hasQuota := false
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			return err
		}
		if name == "daily_quota" {
			hasQuota = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if hasQuota {
		return nil
	}
	_, err = r.db.Exec(`ALTER TABLE categories ADD COLUMN daily_quota INTEGER NOT NULL DEFAULT 100`)
	return err
}

func (r *sqliteQueueRepo) GetLatestSequenceToday(categoryID int) (int, error) {
	var seq int
	query := `SELECT COALESCE(MAX(sequence_number), 0) FROM queues WHERE category_id = ? AND substr(created_at, 1, 10) = DATE('now', 'localtime')`
	err := r.db.QueryRow(query, categoryID).Scan(&seq)
	return seq, err
}

func (r *sqliteQueueRepo) GetCategoryByID(id int) (*domain.Category, error) {
	var category domain.Category
	var active int
	err := r.db.QueryRow(
		`SELECT id, name, prefix, daily_quota, is_active FROM categories WHERE id = ?`,
		id,
	).Scan(&category.ID, &category.Name, &category.Prefix, &category.DailyQuota, &active)
	if err != nil {
		return nil, err
	}
	category.IsActive = active == 1
	return &category, nil
}

func (r *sqliteQueueRepo) CountQueuesToday(categoryID int) (int, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM queues WHERE category_id = ? AND substr(created_at, 1, 10) = DATE('now', 'localtime')`,
		categoryID,
	).Scan(&count)
	return count, err
}

func (r *sqliteQueueRepo) ListWaitingQueuesToday() ([]*domain.Queue, error) {
	return r.listQueuesToday("waiting")
}

func (r *sqliteQueueRepo) ListCalledQueuesToday() ([]*domain.Queue, error) {
	return r.listQueuesToday("called")
}

func (r *sqliteQueueRepo) listQueuesToday(status string) ([]*domain.Queue, error) {
	query := `
		SELECT id, category_id, queue_number, sequence_number, status, loket_number, called_at, created_at
		FROM queues
		WHERE status = ? AND substr(created_at, 1, 10) = DATE('now', 'localtime')
		ORDER BY created_at ASC, id ASC
	`
	rows, err := r.db.Query(query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	queues := make([]*domain.Queue, 0)
	for rows.Next() {
		var queue domain.Queue
		var loket sql.NullString
		var calledAt sql.NullTime
		if err := rows.Scan(
			&queue.ID,
			&queue.CategoryID,
			&queue.QueueNumber,
			&queue.SequenceNumber,
			&queue.Status,
			&loket,
			&calledAt,
			&queue.CreatedAt,
		); err != nil {
			return nil, err
		}
		if loket.Valid {
			queue.LoketNumber = &loket.String
		}
		if calledAt.Valid {
			queue.CalledAt = &calledAt.Time
		}
		queues = append(queues, &queue)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return queues, nil
}

func (r *sqliteQueueRepo) ListRecentCalledQueuesToday() ([]*domain.Queue, error) {
	query := `
		SELECT q.id, q.category_id, q.queue_number, q.sequence_number, q.status, q.loket_number, q.called_at, q.created_at
		FROM queues q
		WHERE q.called_at IS NOT NULL
		  AND date(q.called_at, 'localtime') = date('now', 'localtime')
		  AND q.id = (
			SELECT latest.id
			FROM queues latest
			WHERE latest.loket_number = q.loket_number
			  AND latest.called_at IS NOT NULL
			  AND date(latest.called_at, 'localtime') = date('now', 'localtime')
			ORDER BY latest.called_at DESC, latest.id DESC
			LIMIT 1
		  )
		ORDER BY q.called_at DESC, q.id DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	queues := make([]*domain.Queue, 0)
	for rows.Next() {
		var queue domain.Queue
		var loket sql.NullString
		var calledAt sql.NullTime
		if err := rows.Scan(
			&queue.ID,
			&queue.CategoryID,
			&queue.QueueNumber,
			&queue.SequenceNumber,
			&queue.Status,
			&loket,
			&calledAt,
			&queue.CreatedAt,
		); err != nil {
			return nil, err
		}
		if loket.Valid {
			queue.LoketNumber = &loket.String
		}
		if calledAt.Valid {
			queue.CalledAt = &calledAt.Time
		}
		queues = append(queues, &queue)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return queues, nil
}

func (r *sqliteQueueRepo) Create(q *domain.Queue) error {
	query := `INSERT INTO queues (category_id, queue_number, sequence_number, status, created_at) VALUES (?, ?, ?, ?, ?)`
	res, err := r.db.Exec(query, q.CategoryID, q.QueueNumber, q.SequenceNumber, q.Status, q.CreatedAt)
	if err != nil {
		return err
	}
	q.ID, _ = res.LastInsertId()
	return nil
}

func (r *sqliteQueueRepo) UpdateStatus(id int64, status string, loket string) error {
	query := `UPDATE queues
		SET status = ?,
		    loket_number = CASE WHEN ? = '' THEN loket_number ELSE ? END,
		    called_at = CASE WHEN ? = 'called' THEN CURRENT_TIMESTAMP ELSE called_at END
		WHERE id = ? AND (
		    (? = 'called' AND status = 'waiting' AND substr(created_at, 1, 10) = DATE('now', 'localtime'))
		    OR (? IN ('completed', 'skipped') AND status = 'called')
		)`
	result, err := r.db.Exec(query, status, loket, loket, status, id, status, status)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *sqliteQueueRepo) ClaimNextQueue(loket string) (*domain.Queue, []*domain.Queue, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	completedRows, err := tx.Query(`
		UPDATE queues
		SET status = 'completed'
		WHERE status = 'called' AND loket_number = ?
		  AND substr(created_at, 1, 10) = DATE('now', 'localtime')
		RETURNING id, category_id, queue_number, sequence_number, status, loket_number, called_at, created_at
	`, loket)
	if err != nil {
		return nil, nil, err
	}
	completedQueues := make([]*domain.Queue, 0)
	for completedRows.Next() {
		queue, err := scanQueue(completedRows)
		if err != nil {
			completedRows.Close()
			return nil, nil, err
		}
		completedQueues = append(completedQueues, queue)
	}
	if err := completedRows.Err(); err != nil {
		completedRows.Close()
		return nil, nil, err
	}
	if err := completedRows.Close(); err != nil {
		return nil, nil, err
	}

	query := `
		UPDATE queues
		SET status = 'called', loket_number = ?, called_at = CURRENT_TIMESTAMP
		WHERE id = (
			SELECT q.id
			FROM queues q
			JOIN desk_categories dc ON dc.category_id = q.category_id
			JOIN desks d ON d.id = dc.desk_id
			WHERE d.name = ? AND d.is_active = 1
			  AND q.status = 'waiting'
			  AND substr(q.created_at, 1, 10) = DATE('now', 'localtime')
			ORDER BY q.created_at ASC, q.id ASC
			LIMIT 1
		) AND status = 'waiting'
		RETURNING id, category_id, queue_number, sequence_number, status, loket_number, called_at, created_at
	`
	var queue domain.Queue
	var loketNumber sql.NullString
	var calledAt sql.NullTime
	err = tx.QueryRow(query, loket, loket).Scan(
		&queue.ID,
		&queue.CategoryID,
		&queue.QueueNumber,
		&queue.SequenceNumber,
		&queue.Status,
		&loketNumber,
		&calledAt,
		&queue.CreatedAt,
	)
	if err != nil {
		return nil, nil, err
	}
	if loketNumber.Valid {
		queue.LoketNumber = &loketNumber.String
	}
	if calledAt.Valid {
		queue.CalledAt = &calledAt.Time
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return &queue, completedQueues, nil
}

type queueScanner interface {
	Scan(dest ...interface{}) error
}

func scanQueue(scanner queueScanner) (*domain.Queue, error) {
	var queue domain.Queue
	var loketNumber sql.NullString
	var calledAt sql.NullTime
	if err := scanner.Scan(
		&queue.ID,
		&queue.CategoryID,
		&queue.QueueNumber,
		&queue.SequenceNumber,
		&queue.Status,
		&loketNumber,
		&calledAt,
		&queue.CreatedAt,
	); err != nil {
		return nil, err
	}
	if loketNumber.Valid {
		queue.LoketNumber = &loketNumber.String
	}
	if calledAt.Valid {
		queue.CalledAt = &calledAt.Time
	}
	return &queue, nil
}

func (r *sqliteQueueRepo) GetQueueByID(id int64) (*domain.Queue, error) {
	query := `SELECT id, category_id, queue_number, sequence_number, status, loket_number, called_at, created_at FROM queues WHERE id = ?`
	row := r.db.QueryRow(query, id)

	var q domain.Queue
	var calledAt sql.NullTime
	var loket sql.NullString

	err := row.Scan(&q.ID, &q.CategoryID, &q.QueueNumber, &q.SequenceNumber, &q.Status, &loket, &calledAt, &q.CreatedAt)
	if err != nil {
		return nil, err
	}

	if calledAt.Valid {
		q.CalledAt = &calledAt.Time
	}
	if loket.Valid {
		q.LoketNumber = &loket.String
	}

	return &q, nil
}
