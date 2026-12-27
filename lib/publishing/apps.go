package publishing

import (
	"encoding/json/v2"
	"regexp"
	"strings"
	"time"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/schemas"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/jackc/pgx/v5"
	"github.com/orsinium-labs/josh"
)

var rexAppID = regexp.MustCompile(`^[a-z0-9-]{1,16}\.[a-z0-9-]{1,16}$`)

type ShortApp struct {
	Name      string    `json:"name"`
	Short     string    `json:"short"`
	Coauthor  *string   `json:"coauthor"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type App struct {
	ShortApp
	Details    string            `json:"details"`
	Players    uint8             `json:"players"`
	Visibility db.Visibility     `json:"visibility"`
	Moderation db.Moderation     `json:"moderation"`
	BadgeText  *string           `json:"badge_text"`
	BadgeIcon  *string           `json:"badge_icon"`
	Download   *string           `json:"download"`
	Icon       *string           `json:"icon"`
	Warning    *string           `json:"warning"`
	Categories []string          `json:"categories"`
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

// GET /author/apps
//
// List basic info for all apps of the current user.
func ListMyApps(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))
	author := josh.Must(josh.GetSingleton[db.Author](r))

	apps, err := queries.ListAuthorApps(r.Context(), author.ID)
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
	if !rexAppID.MatchString(id) {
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

// PUT /author/app
//
// Resgister a new app or update an existing one.
func PutApp(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))
	author := josh.Must(josh.GetSingleton[db.Author](r))

	if author.Moderation != db.ModerationApproved {
		return josh.Forbidden(josh.Error{
			Detail: "your account is not approved, cannot push apps",
			Code:   "author-blocked",
		})
	}

	body, err := schemas.ReadBody[App](r, "app", "_put")
	if err != nil {
		return josh.BadRequest(josh.Error{Detail: err.Error()})
	}
	attrs := body.Attributes
	for _, cat := range attrs.Categories {
		if !categoryExists(cat) {
			return josh.BadRequest(josh.Error{
				Detail: "Category not found: " + cat,
				Code:   "category-404",
				Source: josh.SourcePointer("/data/attributes/categories"),
			})
		}
	}
	links, err := json.Marshal(attrs.Links)
	if err != nil {
		return shared.ServerErrorR(r, "failed to save links", err)
	}
	app, err := queries.GetApp(r.Context(), body.ID)

	// App doesn't exist yet, create it.
	if err == pgx.ErrNoRows {
		owned := strings.HasPrefix(body.ID, author.ID+".")
		if !owned {
			return josh.BadRequest(josh.Error{
				Detail: "app ID must start with `" + author.ID + ".`",
				Source: josh.SourcePointer("/data/id"),
				Code:   "bad-id",
			})
		}
		params := db.AddAppParams{
			ID:         body.ID,
			Name:       attrs.Name,
			Links:      links,
			Short:      attrs.Short,
			Details:    attrs.Details,
			Players:    int16(attrs.Players),
			Visibility: attrs.Visibility,
			Author:     author.ID,
			Download:   attrs.Download,
			Categories: attrs.Categories,
			Icon:       attrs.Icon,
		}
		app, err := queries.AddApp(r.Context(), params)
		if err != nil {
			return shared.ServerErrorR(r, "failed to create app", err)
		}
		return josh.Created(formatApp(app))
	}

	if err != nil {
		return shared.ServerErrorR(r, "failed to check email availability", err)
	}

	// App already exists, update it.
	isCoauthor := app.Coauthor != nil && *app.Coauthor == author.ID
	owned := app.Author == author.ID || isCoauthor
	if !owned {
		return josh.Forbidden(josh.Error{
			Detail: "you don't own the app, cannot update it",
			Code:   "app-403",
		})
	}
	app, err = queries.UpdateApp(r.Context(), db.UpdateAppParams{
		ID:         body.ID,
		Name:       attrs.Name,
		Links:      links,
		Short:      attrs.Short,
		Details:    attrs.Details,
		Players:    int16(attrs.Players),
		Visibility: attrs.Visibility,
		Download:   attrs.Download,
		Icon:       attrs.Icon,
	})
	if err != nil {
		return shared.ServerErrorR(r, "failed to update app", err)
	}
	return josh.Ok(app)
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

			Details:    app.Details,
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
