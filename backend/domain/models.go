package domain

type FixedCost struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

type Expense struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Amount   float64 `json:"amount"`
	Date     string  `json:"date"`
	Category string  `json:"category,omitempty"`
}

type Budget struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Amount   float64   `json:"amount"`
	Category string    `json:"category,omitempty"`
	Expenses []Expense `json:"expenses"`
}

type APIMapping struct {
	ID         string   `json:"id"`
	Category   string   `json:"category"`
	Names      []string `json:"names"`
	LegacyName string   `json:"name,omitempty"`
}

type MonthData struct {
	Budgets          []Budget    `json:"budgets"`
	StandardExpenses []Expense   `json:"standard_expenses"`
	Income           float64     `json:"income"`
	FixedCosts       []FixedCost `json:"fixed_costs"`
	Initialized      bool        `json:"initialized"`
	// Closing is set once the month was closed.
	Closing *MonthClosing `json:"closing,omitempty"`
}

// MonthClosing records what was left of a month and what happened to it.
type MonthClosing struct {
	Amount    float64 `json:"amount"`
	Action    string  `json:"action"`
	NextMonth string  `json:"next_month"`
}

type Store struct {
	ActiveMonth string               `json:"active_month,omitempty"`
	APIMappings []APIMapping         `json:"api_mappings,omitempty"`
	// Income and FixedCosts remain to support imports from older JSON files.
	Income     float64              `json:"income"`
	FixedCosts []FixedCost          `json:"fixed_costs"`
	Months     map[string]MonthData `json:"months"`
	Auth       *AuthConfig          `json:"auth,omitempty"`
	Appearance Appearance           `json:"appearance,omitzero"`
}

// Appearance holds the chosen theme and base colour. Empty values mean the default.
type Appearance struct {
	Theme  string `json:"theme,omitempty"`
	Accent string `json:"accent,omitempty"`
}

type AuthConfig struct {
	Username        string `json:"username"`
	JWTSecret       string `json:"jwt_secret"`
	APIKeyHash      string `json:"api_key_hash,omitempty"`
	APIKeyCreatedAt string `json:"api_key_created_at,omitempty"`
}
