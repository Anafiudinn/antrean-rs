package domain

type ValidationError string

func (e ValidationError) Error() string {
	return string(e)
}

type Category struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Prefix     string `json:"prefix"`
	DailyQuota int    `json:"daily_quota"`
	IsActive   bool   `json:"is_active"`
}

type Desk struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Number      string `json:"number"`
	CategoryIDs []int  `json:"category_ids"`
	IsActive    bool   `json:"is_active"`
}

type Voucher struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	Priority int    `json:"priority"`
	IsActive bool   `json:"is_active"`
}

type MasterDataRepository interface {
	ListCategories(activeOnly bool) ([]*Category, error)
	CreateCategory(category *Category) error
	UpdateCategory(category *Category) error
	DeleteCategory(id int) error
	CategoryExists(id int) (bool, error)
	ListDesks() ([]*Desk, error)
	CreateDesk(desk *Desk) error
	UpdateDesk(desk *Desk) error
	DeleteDesk(id int) error
	ListVouchers() ([]*Voucher, error)
	CreateVoucher(voucher *Voucher) error
	UpdateVoucher(voucher *Voucher) error
	DeleteVoucher(id int) error
}

type MasterDataUseCase interface {
	ListCategories(activeOnly bool) ([]*Category, error)
	CreateCategory(category *Category) error
	UpdateCategory(category *Category) error
	DeleteCategory(id int) error
	ListDesks() ([]*Desk, error)
	CreateDesk(desk *Desk) error
	UpdateDesk(desk *Desk) error
	DeleteDesk(id int) error
	ListVouchers() ([]*Voucher, error)
	CreateVoucher(voucher *Voucher) error
	UpdateVoucher(voucher *Voucher) error
	DeleteVoucher(id int) error
}
