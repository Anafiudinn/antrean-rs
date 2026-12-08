package usecase

import (
	"strings"
	"sync"

	"antrean-rs/internal/domain"
)

type masterDataUseCase struct {
	repo domain.MasterDataRepository

	cacheMu          sync.RWMutex
	settingsCache    *domain.SystemSettings
	categoriesAll    []*domain.Category
	categoriesActive []*domain.Category
	desksCache       []*domain.Desk
	vouchersCache    []*domain.Voucher
}

func NewMasterDataUseCase(repo domain.MasterDataRepository) domain.MasterDataUseCase {
	return &masterDataUseCase{repo: repo}
}

func cloneSettings(s *domain.SystemSettings) *domain.SystemSettings {
	if s == nil {
		return nil
	}
	copyVal := *s
	return &copyVal
}

func cloneCategories(items []*domain.Category) []*domain.Category {
	out := make([]*domain.Category, len(items))
	for i, item := range items {
		c := *item
		out[i] = &c
	}
	return out
}

func cloneDesks(items []*domain.Desk) []*domain.Desk {
	out := make([]*domain.Desk, len(items))
	for i, item := range items {
		d := *item
		d.CategoryIDs = append([]int(nil), item.CategoryIDs...)
		out[i] = &d
	}
	return out
}

func cloneVouchers(items []*domain.Voucher) []*domain.Voucher {
	out := make([]*domain.Voucher, len(items))
	for i, item := range items {
		v := *item
		out[i] = &v
	}
	return out
}

func (u *masterDataUseCase) invalidateCategories() {
	u.cacheMu.Lock()
	u.categoriesAll = nil
	u.categoriesActive = nil
	u.cacheMu.Unlock()
}

func (u *masterDataUseCase) invalidateDesks() {
	u.cacheMu.Lock()
	u.desksCache = nil
	u.cacheMu.Unlock()
}

func (u *masterDataUseCase) invalidateVouchers() {
	u.cacheMu.Lock()
	u.vouchersCache = nil
	u.cacheMu.Unlock()
}

func (u *masterDataUseCase) ListCategories(activeOnly bool) ([]*domain.Category, error) {
	u.cacheMu.RLock()
	if activeOnly && u.categoriesActive != nil {
		cached := cloneCategories(u.categoriesActive)
		u.cacheMu.RUnlock()
		return cached, nil
	}
	if !activeOnly && u.categoriesAll != nil {
		cached := cloneCategories(u.categoriesAll)
		u.cacheMu.RUnlock()
		return cached, nil
	}
	u.cacheMu.RUnlock()

	items, err := u.repo.ListCategories(activeOnly)
	if err != nil {
		return nil, err
	}

	u.cacheMu.Lock()
	if activeOnly {
		u.categoriesActive = cloneCategories(items)
	} else {
		u.categoriesAll = cloneCategories(items)
	}
	u.cacheMu.Unlock()
	return items, nil
}

func (u *masterDataUseCase) CreateCategory(category *domain.Category) error {
	if err := validateCategory(category); err != nil {
		return err
	}
	if err := u.repo.CreateCategory(category); err != nil {
		return err
	}
	u.invalidateCategories()
	return nil
}

func (u *masterDataUseCase) UpdateCategory(category *domain.Category) error {
	if category.ID <= 0 {
		return domain.ValidationError("ID kategori tidak valid")
	}
	if err := validateCategory(category); err != nil {
		return err
	}
	if err := u.repo.UpdateCategory(category); err != nil {
		return err
	}
	u.invalidateCategories()
	return nil
}

func (u *masterDataUseCase) DeleteCategory(id int) error {
	if id <= 0 {
		return domain.ValidationError("ID kategori tidak valid")
	}
	if err := u.repo.DeleteCategory(id); err != nil {
		return err
	}
	u.invalidateCategories()
	return nil
}

func (u *masterDataUseCase) ListDesks() ([]*domain.Desk, error) {
	u.cacheMu.RLock()
	if u.desksCache != nil {
		cached := cloneDesks(u.desksCache)
		u.cacheMu.RUnlock()
		return cached, nil
	}
	u.cacheMu.RUnlock()

	items, err := u.repo.ListDesks()
	if err != nil {
		return nil, err
	}

	u.cacheMu.Lock()
	u.desksCache = cloneDesks(items)
	u.cacheMu.Unlock()
	return items, nil
}

func (u *masterDataUseCase) CreateDesk(desk *domain.Desk) error {
	if err := u.validateDesk(desk); err != nil {
		return err
	}
	if err := u.repo.CreateDesk(desk); err != nil {
		return err
	}
	u.invalidateDesks()
	return nil
}

func (u *masterDataUseCase) UpdateDesk(desk *domain.Desk) error {
	if desk.ID <= 0 {
		return domain.ValidationError("ID loket tidak valid")
	}
	if err := u.validateDesk(desk); err != nil {
		return err
	}
	if err := u.repo.UpdateDesk(desk); err != nil {
		return err
	}
	u.invalidateDesks()
	return nil
}

func (u *masterDataUseCase) DeleteDesk(id int) error {
	if id <= 0 {
		return domain.ValidationError("ID loket tidak valid")
	}
	if err := u.repo.DeleteDesk(id); err != nil {
		return err
	}
	u.invalidateDesks()
	return nil
}

func (u *masterDataUseCase) ListVouchers() ([]*domain.Voucher, error) {
	u.cacheMu.RLock()
	if u.vouchersCache != nil {
		cached := cloneVouchers(u.vouchersCache)
		u.cacheMu.RUnlock()
		return cached, nil
	}
	u.cacheMu.RUnlock()

	items, err := u.repo.ListVouchers()
	if err != nil {
		return nil, err
	}

	u.cacheMu.Lock()
	u.vouchersCache = cloneVouchers(items)
	u.cacheMu.Unlock()
	return items, nil
}

func (u *masterDataUseCase) CreateVoucher(voucher *domain.Voucher) error {
	if err := validateVoucher(voucher); err != nil {
		return err
	}
	if err := u.repo.CreateVoucher(voucher); err != nil {
		return err
	}
	u.invalidateVouchers()
	return nil
}

func (u *masterDataUseCase) UpdateVoucher(voucher *domain.Voucher) error {
	if voucher.ID <= 0 {
		return domain.ValidationError("ID penjamin tidak valid")
	}
	if err := validateVoucher(voucher); err != nil {
		return err
	}
	if err := u.repo.UpdateVoucher(voucher); err != nil {
		return err
	}
	u.invalidateVouchers()
	return nil
}

func (u *masterDataUseCase) DeleteVoucher(id int) error {
	if id <= 0 {
		return domain.ValidationError("ID penjamin tidak valid")
	}
	if err := u.repo.DeleteVoucher(id); err != nil {
		return err
	}
	u.invalidateVouchers()
	return nil
}

func (u *masterDataUseCase) GetSettings() (*domain.SystemSettings, error) {
	u.cacheMu.RLock()
	if u.settingsCache != nil {
		cached := cloneSettings(u.settingsCache)
		u.cacheMu.RUnlock()
		return cached, nil
	}
	u.cacheMu.RUnlock()

	settings, err := u.repo.GetSettings()
	if err != nil {
		return nil, err
	}

	u.cacheMu.Lock()
	u.settingsCache = cloneSettings(settings)
	u.cacheMu.Unlock()
	return settings, nil
}

func (u *masterDataUseCase) SaveSettings(settings *domain.SystemSettings) error {
	settings.Name = strings.TrimSpace(settings.Name)
	if settings.Name == "" {
		return domain.ValidationError("nama rumah sakit wajib diisi")
	}
	settings.Address = strings.TrimSpace(settings.Address)
	settings.Video = strings.TrimSpace(settings.Video)
	settings.Running = strings.TrimSpace(settings.Running)
	settings.Template = strings.TrimSpace(settings.Template)
	settings.Header = strings.TrimSpace(settings.Header)
	settings.Footer = strings.TrimSpace(settings.Footer)
	settings.Open = strings.TrimSpace(settings.Open)
	settings.Close = strings.TrimSpace(settings.Close)
	if settings.Rate < 0.5 || settings.Rate > 2 || settings.Pitch < 0.5 || settings.Pitch > 2 {
		return domain.ValidationError("pengaturan suara harus berada di antara 0.5 dan 2")
	}
	if err := u.repo.SaveSettings(settings); err != nil {
		return err
	}
	u.cacheMu.Lock()
	u.settingsCache = cloneSettings(settings)
	u.cacheMu.Unlock()
	return nil
}

func validateCategory(category *domain.Category) error {
	category.Name = strings.TrimSpace(category.Name)
	category.Prefix = strings.ToUpper(strings.TrimSpace(category.Prefix))
	if category.Name == "" || category.Prefix == "" {
		return domain.ValidationError("nama layanan dan prefix wajib diisi")
	}
	if category.DailyQuota < 1 {
		return domain.ValidationError("kuota harian minimal 1")
	}
	return nil
}

func (u *masterDataUseCase) validateDesk(desk *domain.Desk) error {
	desk.Name = strings.TrimSpace(desk.Name)
	desk.Number = strings.TrimSpace(desk.Number)
	if desk.Name == "" || desk.Number == "" {
		return domain.ValidationError("nama dan nomor loket wajib diisi")
	}
	if len(desk.CategoryIDs) == 0 {
		return domain.ValidationError("pilih minimal satu kategori layanan untuk loket")
	}
	seen := make(map[int]struct{}, len(desk.CategoryIDs))
	for _, categoryID := range desk.CategoryIDs {
		if categoryID <= 0 {
			return domain.ValidationError("ID kategori loket tidak valid")
		}
		if _, exists := seen[categoryID]; exists {
			return domain.ValidationError("kategori loket tidak boleh duplikat")
		}
		seen[categoryID] = struct{}{}
		exists, err := u.repo.CategoryExists(categoryID)
		if err != nil {
			return err
		}
		if !exists {
			return domain.ValidationError("kategori tidak ditemukan atau tidak aktif")
		}
	}
	return nil
}

func validateVoucher(voucher *domain.Voucher) error {
	voucher.Name = strings.TrimSpace(voucher.Name)
	voucher.Code = strings.ToUpper(strings.TrimSpace(voucher.Code))
	if voucher.Name == "" || voucher.Code == "" {
		return domain.ValidationError("nama dan kode penjamin wajib diisi")
	}
	if voucher.Priority < 0 {
		return domain.ValidationError("prioritas tidak boleh negatif")
	}
	return nil
}
