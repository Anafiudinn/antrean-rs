package usecase_test

import (
	"testing"

	"antrean-rs/internal/domain"
	"antrean-rs/internal/usecase"
)

type spyMasterDataRepo struct {
	getSettingsCalls    int
	listCategoriesCalls int
	listDesksCalls      int
	listVouchersCalls   int

	settings   domain.SystemSettings
	categories []*domain.Category
	desks      []*domain.Desk
	vouchers   []*domain.Voucher
}

func (s *spyMasterDataRepo) ListCategories(activeOnly bool) ([]*domain.Category, error) {
	s.listCategoriesCalls++
	out := make([]*domain.Category, 0, len(s.categories))
	for _, c := range s.categories {
		if activeOnly && !c.IsActive {
			continue
		}
		copyItem := *c
		out = append(out, &copyItem)
	}
	return out, nil
}

func (s *spyMasterDataRepo) CreateCategory(category *domain.Category) error {
	category.ID = len(s.categories) + 1
	copyItem := *category
	s.categories = append(s.categories, &copyItem)
	return nil
}

func (s *spyMasterDataRepo) UpdateCategory(category *domain.Category) error { return nil }
func (s *spyMasterDataRepo) DeleteCategory(id int) error                    { return nil }
func (s *spyMasterDataRepo) CategoryExists(id int) (bool, error)            { return true, nil }

func (s *spyMasterDataRepo) ListDesks() ([]*domain.Desk, error) {
	s.listDesksCalls++
	out := make([]*domain.Desk, 0, len(s.desks))
	for _, d := range s.desks {
		copyItem := *d
		copyItem.CategoryIDs = append([]int(nil), d.CategoryIDs...)
		out = append(out, &copyItem)
	}
	return out, nil
}

func (s *spyMasterDataRepo) CreateDesk(desk *domain.Desk) error {
	desk.ID = len(s.desks) + 1
	copyItem := *desk
	s.desks = append(s.desks, &copyItem)
	return nil
}

func (s *spyMasterDataRepo) UpdateDesk(desk *domain.Desk) error { return nil }
func (s *spyMasterDataRepo) DeleteDesk(id int) error            { return nil }

func (s *spyMasterDataRepo) ListVouchers() ([]*domain.Voucher, error) {
	s.listVouchersCalls++
	out := make([]*domain.Voucher, 0, len(s.vouchers))
	for _, v := range s.vouchers {
		copyItem := *v
		out = append(out, &copyItem)
	}
	return out, nil
}

func (s *spyMasterDataRepo) CreateVoucher(voucher *domain.Voucher) error {
	voucher.ID = len(s.vouchers) + 1
	copyItem := *voucher
	s.vouchers = append(s.vouchers, &copyItem)
	return nil
}

func (s *spyMasterDataRepo) UpdateVoucher(voucher *domain.Voucher) error { return nil }
func (s *spyMasterDataRepo) DeleteVoucher(id int) error                  { return nil }

func (s *spyMasterDataRepo) GetSettings() (*domain.SystemSettings, error) {
	s.getSettingsCalls++
	copyVal := s.settings
	return &copyVal, nil
}

func (s *spyMasterDataRepo) SaveSettings(settings *domain.SystemSettings) error {
	s.settings = *settings
	return nil
}

func TestMasterDataUseCaseCaching(t *testing.T) {
	repo := &spyMasterDataRepo{
		settings: domain.SystemSettings{
			Name: "RSUD Awal",
			Rate: 1.0, Pitch: 1.0,
		},
		categories: []*domain.Category{
			{ID: 1, Name: "Umum", Prefix: "A", DailyQuota: 100, IsActive: true},
		},
		desks: []*domain.Desk{
			{ID: 1, Name: "Loket 1", Number: "1", CategoryIDs: []int{1}, IsActive: true},
		},
		vouchers: []*domain.Voucher{
			{ID: 1, Name: "BPJS", Code: "BPJS", Priority: 1, IsActive: true},
		},
	}

	uc := usecase.NewMasterDataUseCase(repo)

	// Settings: multiple reads only hit repo once
	s1, err := uc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	s1.Name = "Mutated By Caller"
	s2, err := uc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if repo.getSettingsCalls != 1 {
		t.Fatalf("getSettingsCalls = %d, want 1", repo.getSettingsCalls)
	}
	if s2.Name != "RSUD Awal" {
		t.Fatalf("cached settings mutated: got %q, want %q", s2.Name, "RSUD Awal")
	}

	// SaveSettings updates cache write-through without re-querying repo
	if err := uc.SaveSettings(&domain.SystemSettings{Name: "RSUD Baru", Rate: 1.1, Pitch: 1.0}); err != nil {
		t.Fatal(err)
	}
	s3, err := uc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if repo.getSettingsCalls != 1 || s3.Name != "RSUD Baru" {
		t.Fatalf("after SaveSettings: calls=%d name=%q", repo.getSettingsCalls, s3.Name)
	}

	// Desks: cached on read, invalidated on create
	if _, err := uc.ListDesks(); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.ListDesks(); err != nil {
		t.Fatal(err)
	}
	if repo.listDesksCalls != 1 {
		t.Fatalf("listDesksCalls = %d, want 1", repo.listDesksCalls)
	}
	if err := uc.CreateDesk(&domain.Desk{Name: "Loket 2", Number: "2", CategoryIDs: []int{1}, IsActive: true}); err != nil {
		t.Fatal(err)
	}
	desks, err := uc.ListDesks()
	if err != nil {
		t.Fatal(err)
	}
	if repo.listDesksCalls != 2 || len(desks) != 2 {
		t.Fatalf("after CreateDesk: calls=%d len=%d", repo.listDesksCalls, len(desks))
	}

	// Categories & Vouchers: cached on read, invalidated on create
	if _, err := uc.ListCategories(true); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.ListCategories(true); err != nil {
		t.Fatal(err)
	}
	if repo.listCategoriesCalls != 1 {
		t.Fatalf("listCategoriesCalls = %d, want 1", repo.listCategoriesCalls)
	}
	if err := uc.CreateCategory(&domain.Category{Name: "Gigi", Prefix: "G", DailyQuota: 50, IsActive: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.ListCategories(true); err != nil {
		t.Fatal(err)
	}
	if repo.listCategoriesCalls != 2 {
		t.Fatalf("after CreateCategory: calls=%d, want 2", repo.listCategoriesCalls)
	}

	if _, err := uc.ListVouchers(); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.ListVouchers(); err != nil {
		t.Fatal(err)
	}
	if repo.listVouchersCalls != 1 {
		t.Fatalf("listVouchersCalls = %d, want 1", repo.listVouchersCalls)
	}
}
