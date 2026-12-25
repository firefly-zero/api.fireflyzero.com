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

var rexAppID = regexp.MustCompile(`^[a-z0-9-]{1,16}.[a-z0-9-]{1,16}`)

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

// POST /publisher/app
//
// Resgister a new app.
func AddApp(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))
	publisher := josh.Must(josh.GetSingleton[db.Publisher](r))

	body, err := schemas.ReadBody[App](r, "app", "_add")
	if err != nil {
		return josh.BadRequest(josh.Error{Detail: err.Error()})
	}
	attrs := body.Attributes

	// Additional validation.
	if publisher.Moderation != db.ModerationApproved {
		return josh.NotFound(josh.Error{
			Detail: "your account is not approved, cannot register apps",
			Code:   "publisher-blocked",
		})
	}
	if !rexAppID.MatchString(body.ID) {
		return josh.BadRequest(josh.Error{
			Detail: "invalid publisher ID",
			Source: josh.SourcePointer("/data/id"),
			Code:   "bad-id",
		})
	}
	if !strings.HasPrefix(body.ID, publisher.ID+".") {
		return josh.BadRequest(josh.Error{
			Detail: "app ID must tart with `" + publisher.ID + ".`",
			Source: josh.SourcePointer("/data/id"),
			Code:   "bad-id",
		})
	}
	_, err = queries.GetApp(r.Context(), body.ID)
	if err != pgx.ErrNoRows {
		if err != nil {
			return shared.ServerErrorR(r, "failed to check email availability", err)
		}
		return josh.BadRequest(josh.Error{
			Detail: "you've already registered an app with this ID",
			Source: josh.SourcePointer("/data/id"),
			Code:   "bad-id",
		})
	}
	links, err := json.Marshal(attrs.Links)
	if err != nil {
		return shared.ServerErrorR(r, "failed to save links", err)
	}

	// Save the user in the DB.
	params := db.AddAppParams{
		ID:         body.ID,
		Name:       attrs.Name,
		Links:      links,
		Short:      attrs.Short,
		Desc:       attrs.Desc,
		Players:    int16(attrs.Players),
		Visibility: attrs.Visibility,
		Coauthor:   attrs.Coauthor,
		Download:   attrs.Download,
		Icon:       attrs.Icon,
	}
	app, err := queries.AddApp(r.Context(), params)
	if err != nil {
		return shared.ServerErrorR(r, "failed to create app", err)
	}
	return josh.Ok(formatApp(app))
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
