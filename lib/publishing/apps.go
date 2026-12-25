package publishing

import (
	"time"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/orsinium-labs/josh"
)

type ShortApp struct {
	Name      string    `json:"name"`
	Short     string    `json:"short"`
	Coauthor  *string   `json:"coauthor"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GET /apps
//
// List basic info for all public approved apps.
func ListApps(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	apps, err := queries.ListApps(r.Context())
	if err != nil {
		return shared.ServerErrorR(r, "failed to fetch categories", err)
	}

	resps := make([]josh.Data[ShortApp], len(apps))
	for i, app := range apps {
		resps[i] = formatShortApp(app)
	}
	return josh.Ok(resps)
}

// GET /publisher/apps
//
// List basic info for all apps of the current user.
func ListMyApps(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))
	publisher := josh.Must(josh.GetSingleton[db.Publisher](r))

	apps, err := queries.ListPublisherApps(r.Context(), publisher.ID)
	if err != nil {
		return shared.ServerErrorR(r, "failed to fetch categories", err)
	}

	resps := make([]josh.Data[ShortApp], len(apps))
	for i, app := range apps {
		resps[i] = formatShortApp(app)
	}
	return josh.Ok(resps)
}

func formatShortApp(app db.App) josh.Data[ShortApp] {
	return josh.Data[ShortApp]{
		ID:   app.ID,
		Type: "app",
		Attributes: ShortApp{
			Name:      app.Name,
			Short:     app.Short,
			Coauthor:  app.Coauthor,
			CreatedAt: app.CreatedAt.Time,
			UpdatedAt: app.UpdatedAt.Time,
		},
	}
}
