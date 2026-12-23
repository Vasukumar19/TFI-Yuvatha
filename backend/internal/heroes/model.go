package heroes

import "context"

// Hero represents one of the 10 canonical Telugu cinema heroes.
type Hero struct {
	ID           string  `json:"id"`
	Slug         string  `json:"slug"`
	Name         string  `json:"name"`
	Monogram     string  `json:"monogram"`
	Epithet      string  `json:"epithet"`
	DisplayOrder int     `json:"displayOrder"`
	AccentColor  string  `json:"accentColor"`
	CutoutURL    *string `json:"cutoutUrl"`
	OathLine     *string `json:"oathLine"`
	OathMovie    *string `json:"oathMovie"`
	ChantLine    *string `json:"chantLine"`
	ChantMovie   *string `json:"chantMovie"`
	FanCount     int64   `json:"fanCount"`
}

// Repository loads hero catalog data from PostgreSQL.
type Repository interface {
	List(ctx context.Context) ([]Hero, error)
	GetByID(ctx context.Context, id string) (*Hero, error)
}