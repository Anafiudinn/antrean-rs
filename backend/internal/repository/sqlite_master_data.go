package repository

import (
	"database/sql"
	"encoding/json"
	"errors"

	"antrean-rs/internal/domain"
)

func (r *sqliteQueueRepo) GetSettings() (*domain.SystemSettings, error) {
	var config string
	if err := r.db.QueryRow(`SELECT config FROM settings WHERE id = 1`).Scan(&config); err != nil {
		return nil, err
	}
	var settings domain.SystemSettings
	if err := json.Unmarshal([]byte(config), &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

func (r *sqliteQueueRepo) SaveSettings(settings *domain.SystemSettings) error {
	config, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(
		`INSERT INTO settings (id, config) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET config = excluded.config`,
		string(config),
	)
	return err
}

func (r *sqliteQueueRepo) ListCategories(activeOnly bool) ([]*domain.Category, error) {
	query := `SELECT id, name, prefix, daily_quota, is_active FROM categories`
	if activeOnly {
		query += ` WHERE is_active = 1`
	}
	query += ` ORDER BY id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]*domain.Category, 0)
	for rows.Next() {
		var category domain.Category
		var active int
		if err := rows.Scan(&category.ID, &category.Name, &category.Prefix, &category.DailyQuota, &active); err != nil {
			return nil, err
		}
		category.IsActive = active == 1
		categories = append(categories, &category)
	}
	return categories, rows.Err()
}

func (r *sqliteQueueRepo) CreateCategory(category *domain.Category) error {
	result, err := r.db.Exec(
		`INSERT INTO categories (name, prefix, daily_quota, is_active) VALUES (?, ?, ?, ?)`,
		category.Name, category.Prefix, category.DailyQuota, boolToInt(category.IsActive),
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	category.ID = int(id)
	return nil
}

func (r *sqliteQueueRepo) UpdateCategory(category *domain.Category) error {
	result, err := r.db.Exec(
		`UPDATE categories SET name = ?, prefix = ?, daily_quota = ?, is_active = ? WHERE id = ?`,
		category.Name, category.Prefix, category.DailyQuota, boolToInt(category.IsActive), category.ID,
	)
	return requireUpdatedRow(result, err)
}

func (r *sqliteQueueRepo) DeleteCategory(id int) error {
	result, err := r.db.Exec(`UPDATE categories SET is_active = 0 WHERE id = ? AND is_active = 1`, id)
	return requireUpdatedRow(result, err)
}

func (r *sqliteQueueRepo) CategoryExists(id int) (bool, error) {
	var exists int
	err := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM categories WHERE id = ?)`, id).Scan(&exists)
	return exists == 1, err
}

func (r *sqliteQueueRepo) ListDesks() ([]*domain.Desk, error) {
	rows, err := r.db.Query(`SELECT id, name, number, is_active FROM desks ORDER BY number, id`)
	if err != nil {
		return nil, err
	}
	desks := make([]*domain.Desk, 0)
	for rows.Next() {
		var desk domain.Desk
		var active int
		if err := rows.Scan(&desk.ID, &desk.Name, &desk.Number, &active); err != nil {
			rows.Close()
			return nil, err
		}
		desk.IsActive = active == 1
		desk.CategoryIDs = make([]int, 0)
		desks = append(desks, &desk)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	for _, desk := range desks {
		categoryRows, err := r.db.Query(`SELECT category_id FROM desk_categories WHERE desk_id = ? ORDER BY category_id`, desk.ID)
		if err != nil {
			return nil, err
		}
		for categoryRows.Next() {
			var categoryID int
			if err := categoryRows.Scan(&categoryID); err != nil {
				categoryRows.Close()
				return nil, err
			}
			desk.CategoryIDs = append(desk.CategoryIDs, categoryID)
		}
		if err := categoryRows.Err(); err != nil {
			categoryRows.Close()
			return nil, err
		}
		if err := categoryRows.Close(); err != nil {
			return nil, err
		}
	}
	return desks, nil
}

func (r *sqliteQueueRepo) CreateDesk(desk *domain.Desk) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`INSERT INTO desks (name, number, is_active) VALUES (?, ?, ?)`, desk.Name, desk.Number, boolToInt(desk.IsActive))
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	desk.ID = int(id)
	if err := replaceDeskCategories(tx, desk.ID, desk.CategoryIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *sqliteQueueRepo) UpdateDesk(desk *domain.Desk) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`UPDATE desks SET name = ?, number = ?, is_active = ? WHERE id = ?`,
		desk.Name, desk.Number, boolToInt(desk.IsActive), desk.ID)
	if err := requireUpdatedRow(result, err); err != nil {
		return err
	}
	if err := replaceDeskCategories(tx, desk.ID, desk.CategoryIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *sqliteQueueRepo) DeleteDesk(id int) error {
	result, err := r.db.Exec(`UPDATE desks SET is_active = 0 WHERE id = ? AND is_active = 1`, id)
	return requireUpdatedRow(result, err)
}

func replaceDeskCategories(tx *sql.Tx, deskID int, categoryIDs []int) error {
	if _, err := tx.Exec(`DELETE FROM desk_categories WHERE desk_id = ?`, deskID); err != nil {
		return err
	}
	for _, categoryID := range categoryIDs {
		if _, err := tx.Exec(`INSERT INTO desk_categories (desk_id, category_id) VALUES (?, ?)`, deskID, categoryID); err != nil {
			return err
		}
	}
	return nil
}

func (r *sqliteQueueRepo) ListVouchers() ([]*domain.Voucher, error) {
	rows, err := r.db.Query(`SELECT id, name, code, priority, is_active FROM vouchers ORDER BY priority DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	vouchers := make([]*domain.Voucher, 0)
	for rows.Next() {
		var voucher domain.Voucher
		var active int
		if err := rows.Scan(&voucher.ID, &voucher.Name, &voucher.Code, &voucher.Priority, &active); err != nil {
			return nil, err
		}
		voucher.IsActive = active == 1
		vouchers = append(vouchers, &voucher)
	}
	return vouchers, rows.Err()
}

func (r *sqliteQueueRepo) CreateVoucher(voucher *domain.Voucher) error {
	result, err := r.db.Exec(`INSERT INTO vouchers (name, code, priority, is_active) VALUES (?, ?, ?, ?)`,
		voucher.Name, voucher.Code, voucher.Priority, boolToInt(voucher.IsActive))
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	voucher.ID = int(id)
	return nil
}

func (r *sqliteQueueRepo) UpdateVoucher(voucher *domain.Voucher) error {
	result, err := r.db.Exec(`UPDATE vouchers SET name = ?, code = ?, priority = ?, is_active = ? WHERE id = ?`,
		voucher.Name, voucher.Code, voucher.Priority, boolToInt(voucher.IsActive), voucher.ID)
	return requireUpdatedRow(result, err)
}

func (r *sqliteQueueRepo) DeleteVoucher(id int) error {
	result, err := r.db.Exec(`UPDATE vouchers SET is_active = 0 WHERE id = ? AND is_active = 1`, id)
	return requireUpdatedRow(result, err)
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func requireUpdatedRow(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	if result == nil {
		return errors.New("database tidak mengembalikan hasil perubahan")
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
