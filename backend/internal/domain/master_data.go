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

type SystemSettings struct {
	Name     string  `json:"name"`
	Address  string  `json:"address"`
	Video    string  `json:"video"`
	Running  string  `json:"running"`
	Template string  `json:"template"`
	Rate     float64 `json:"rate"`
	Pitch    float64 `json:"pitch"`
	Header   string  `json:"header"`
	Footer   string  `json:"footer"`
	Open     string  `json:"open"`
	Close    string  `json:"close"`
	Reset    bool    `json:"reset"`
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
	GetSettings() (*SystemSettings, error)
	SaveSettings(settings *SystemSettings) error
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
	GetSettings() (*SystemSettings, error)
	SaveSettings(settings *SystemSettings) error
}
