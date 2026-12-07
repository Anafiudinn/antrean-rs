package usecase

import (
	"strings"

	"antrean-rs/internal/domain"
)

type masterDataUseCase struct {
	repo domain.MasterDataRepository
}

func NewMasterDataUseCase(repo domain.MasterDataRepository) domain.MasterDataUseCase {
	return &masterDataUseCase{repo: repo}
}

func (u *masterDataUseCase) ListCategories(activeOnly bool) ([]*domain.Category, error) {
	return u.repo.ListCategories(activeOnly)
}

func (u *masterDataUseCase) CreateCategory(category *domain.Category) error {
	if err := validateCategory(category); err != nil {
		return err
	}
	return u.repo.CreateCategory(category)
}

func (u *masterDataUseCase) UpdateCategory(category *domain.Category) error {
	if category.ID <= 0 {
		return domain.ValidationError("ID kategori tidak valid")
	}
	if err := validateCategory(category); err != nil {
		return err
	}
	return u.repo.UpdateCategory(category)
}

func (u *masterDataUseCase) DeleteCategory(id int) error {
	if id <= 0 {
		return domain.ValidationError("ID kategori tidak valid")
	}
	return u.repo.DeleteCategory(id)
}

func (u *masterDataUseCase) ListDesks() ([]*domain.Desk, error) {
	return u.repo.ListDesks()
}

func (u *masterDataUseCase) CreateDesk(desk *domain.Desk) error {
	if err := u.validateDesk(desk); err != nil {
		return err
	}
	return u.repo.CreateDesk(desk)
}

func (u *masterDataUseCase) UpdateDesk(desk *domain.Desk) error {
	if desk.ID <= 0 {
		return domain.ValidationError("ID loket tidak valid")
	}
	if err := u.validateDesk(desk); err != nil {
		return err
	}
	return u.repo.UpdateDesk(desk)
}

func (u *masterDataUseCase) DeleteDesk(id int) error {
	if id <= 0 {
		return domain.ValidationError("ID loket tidak valid")
	}
	return u.repo.DeleteDesk(id)
}

func (u *masterDataUseCase) ListVouchers() ([]*domain.Voucher, error) {
	return u.repo.ListVouchers()
}

func (u *masterDataUseCase) CreateVoucher(voucher *domain.Voucher) error {
	if err := validateVoucher(voucher); err != nil {
		return err
	}
	return u.repo.CreateVoucher(voucher)
}

func (u *masterDataUseCase) UpdateVoucher(voucher *domain.Voucher) error {
	if voucher.ID <= 0 {
		return domain.ValidationError("ID penjamin tidak valid")
	}
	if err := validateVoucher(voucher); err != nil {
		return err
	}
	return u.repo.UpdateVoucher(voucher)
}

func (u *masterDataUseCase) DeleteVoucher(id int) error {
	if id <= 0 {
		return domain.ValidationError("ID penjamin tidak valid")
	}
	return u.repo.DeleteVoucher(id)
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
