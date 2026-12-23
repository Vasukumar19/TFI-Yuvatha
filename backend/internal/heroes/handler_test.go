package heroes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeHeroRepo struct {
	items []Hero
}

func (f *fakeHeroRepo) List(context.Context) ([]Hero, error) { return f.items, nil }
func (f *fakeHeroRepo) GetByID(_ context.Context, id string) (*Hero, error) {
	for i := range f.items {
		if f.items[i].ID == id {
			return &f.items[i], nil
		}
	}
	return nil, nil
}

func TestListHeroesOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oath := "Jai Balayya!"
	repo := &fakeHeroRepo{
		items: []Hero{
			{ID: "h1", Slug: "prabhas", Name: "PRABHAS", Monogram: "PRB", DisplayOrder: 1, FanCount: 10},
			{ID: "h2", Slug: "jr-ntr", Name: "JR. NTR", Monogram: "NTR", DisplayOrder: 2, FanCount: 8},
			{ID: "h3", Slug: "allu-arjun", Name: "ALLU ARJUN", Monogram: "AA", DisplayOrder: 3, FanCount: 7},
			{ID: "h4", Slug: "ram-charan", Name: "RAM CHARAN", Monogram: "RC", DisplayOrder: 4, FanCount: 6},
			{ID: "h8", Slug: "balakrishna", Name: "BALAKRISHNA", Monogram: "NBK", DisplayOrder: 8, OathLine: &oath},
		},
	}

	r := gin.New()
	NewHandler(repo).Register(r.Group("/api/v1"))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/heroes", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var payload struct {
		Heroes []Hero `json:"heroes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if payload.Heroes[2].Slug != "allu-arjun" || payload.Heroes[3].Slug != "ram-charan" {
		t.Fatalf("expected #03 Allu Arjun before #04 Ram Charan, got %+v", payload.Heroes)
	}
	if payload.Heroes[4].OathLine == nil || *payload.Heroes[4].OathLine != "Jai Balayya!" {
		t.Fatalf("expected Balakrishna oath line")
	}
}