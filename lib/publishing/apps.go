package publishing

import (
	"encoding/json/v2"
	"time"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/jackc/pgx/v5"
	"github.com/orsinium-labs/josh"
)

type ShortApp struct {
	Name      string    `json:"name"`
	Short     string    `json:"short"`
	Coauthor  *string   `json:"coauthor"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type App struct {
	ShortApp
	Desc       string            `json:"desc"`
	Players    uint8             `json:"players"`
	Visibility db.Visibility     `json:"visibility"`
	Moderation db.Moderation     `json:"moderation"`
	BadgeText  *string           `json:"badge_text"`
	BadgeIcon  *string           `json:"badge_icon"`
	Download   *string           `json:"download"`
	Icon       *string           `json:"icon"`
	Warning    *string           `json:"warning"`
	Links      map[string]string `json:"links"`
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

// GET /app/{app}
//
// Get all info for the given non-hidden approved app.
func GetApp(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	id := r.PathValue("app")
	if !rexAuthorID.MatchString(id) {
		return josh.BadRequest(josh.Error{
			Detail: "invalid app ID",
			Source: josh.SourceParameter("id"),
			Code:   "bad-id",
		})
	}

	p, err := queries.GetApp(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return josh.NotFound(josh.Error{
				Detail: "app not found",
				Code:   "app-404",
			})
		}
		return shared.ServerErrorR(r, "failed to fetch app", err)
	}
	if p.Moderation != db.ModerationApproved || p.Visibility == db.VisibilityHidden {
		return josh.NotFound(josh.Error{
			Detail: "app not found",
			Code:   "app-404",
		})
	}
	return josh.Ok(formatApp(p))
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

func formatApp(app db.App) josh.Data[App] {
	var links map[string]string
	_ = json.Unmarshal(app.Links, &links)
	return josh.Data[App]{
		ID:   app.ID,
		Type: "app",
		Attributes: App{
			Name:      app.Name,
			Short:     app.Short,
			Coauthor:  app.Coauthor,
			CreatedAt: app.CreatedAt.Time,
			UpdatedAt: app.UpdatedAt.Time,

			Desc:       app.Desc,
			Players:    uint8(app.Players),
			Visibility: app.Visibility,
			Moderation: app.Moderation,
			BadgeText:  app.BadgeText,
			BadgeIcon:  app.BadgeIcon,
			Download:   app.Download,
			Icon:       app.Icon,
			Warning:    app.Warning,
			Links:      links,
		},
	}
}
