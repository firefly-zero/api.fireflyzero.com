package publishing

import (
	"strconv"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/orsinium-labs/josh"
)

type Category struct {
	Group    string  `json:"group"`
	Slug     string  `json:"slug"`
	Name     string  `json:"name"`
	Icon     *string `json:"icon"`
	AppCount int64   `json:"app_count"`
}

// GET /categories
//
// List all app categories.
func ListCategories(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	cats, err := queries.ListCategories(r.Context())
	if err != nil {
		return shared.ServerErrorR(r, "failed to fetch categories", err)
	}
	countsList, err := queries.CountAppsPerCategory(r.Context())
	if err != nil {
		return shared.ServerErrorR(r, "failed to count apps in categories", err)
	}
	counts := make(map[int16]int64, len(countsList))
	for _, c := range countsList {
		counts[c.Category] = c.Count
	}

	resps := make([]josh.Data[Category], len(cats))
	for i, cat := range cats {
		resps[i] = formatCategory(cat, counts[cat.ID])
	}
	return josh.Ok(resps)
}

func formatCategory(cat db.Category, count int64) josh.Data[Category] {
	return josh.Data[Category]{
		ID:   formatID(cat.ID),
		Type: "category",
		Attributes: Category{
			Group:    cat.Group,
			Slug:     cat.Slug,
			Name:     cat.Name,
			Icon:     cat.Icon,
			AppCount: count,
		},
	}
}

func formatID[I ~int16](i I) string {
	return strconv.FormatInt(int64(i), 10)
}
