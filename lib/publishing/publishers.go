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

var rexAuthorID = regexp.MustCompile(`^[a-z0-9-]{1,16}`)

type ShortPublisher struct {
	Name     string  `json:"name"`
	Short    string  `json:"short"`
	Pronouns *string `json:"pronouns"`
}

type Publisher struct {
	ShortPublisher
	Links      map[string]string `json:"links"`
	About      *string           `json:"about"`
	Visibility db.Visibility     `json:"visibility"`
	Moderation db.Moderation     `json:"moderation"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func WithMe(h josh.Handler) josh.Handler {
	return func(r josh.Req) josh.Resp {
		jwt := josh.Must(josh.GetSingleton[shared.JWT](r))
		queries := josh.Must(josh.GetSingleton[*db.Queries](r))

		email := jwt.Email
		publisher, err := queries.GetPublisherByEmail(r.Context(), string(email))
		if err != nil {
			if err == pgx.ErrNoRows {
				return josh.NotFound(josh.Error{
					Detail: "you haven't registered a publisher yet",
					Code:   "publisher-404",
				})
			}
			return shared.ServerErrorR(r, "failed to fetch publisher", err)
		}
		r = josh.Must(josh.WithSingleton(r, publisher))
		return h(r)
	}
}

// GET /publishers
//
// Get basic info for all public approved publishers.
func ListPublishers(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	pubs, err := queries.ListPublishers(r.Context())
	if err != nil {
		return shared.ServerErrorR(r, "failed to fetch publishers", err)
	}
	resps := make([]josh.Data[ShortPublisher], len(pubs))
	for i, p := range pubs {
		resps[i] = formatShortPublisher(p)
	}
	return josh.Ok(resps)
}

// GET /publisher
//
// Get all info about publisher of the current user (even if hidden or blocked).
func GetMyPublisher(r josh.Req) josh.Resp {
	publisher := josh.Must(josh.GetSingleton[db.Publisher](r))
	return josh.Ok(formatPublisher(publisher))
}

// GET /publisher/{id}
//
// Get all info for the given non-hidden approved publisher (author).
func GetPublisher(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	id := r.PathValue("id")
	if !rexAuthorID.MatchString(id) {
		return josh.BadRequest(josh.Error{
			Detail: "invalid publisher ID",
			Source: josh.SourceParameter("id"),
			Code:   "bad-id",
		})
	}

	p, err := queries.GetPublisher(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return josh.NotFound(josh.Error{
				Detail: "publisher not found",
				Code:   "publisher-404",
			})
		}
		return shared.ServerErrorR(r, "failed to fetch publisher", err)
	}
	if p.Moderation != db.ModerationApproved || p.Visibility == db.VisibilityHidden {
		return josh.NotFound(josh.Error{
			Detail: "publisher not found",
			Code:   "publisher-404",
		})
	}
	return josh.Ok(formatPublisher(p))
}

// POST /publisher
//
// Register publisher for the current user.
func AddPublisher(r josh.Req) josh.Resp {
	jwt := josh.Must(josh.GetSingleton[shared.JWT](r))
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	email := jwt.Email
	body, err := schemas.ReadBody[Publisher](r, "publisher", "_add")
	if err != nil {
		return josh.BadRequest(josh.Error{Detail: err.Error()})
	}
	attrs := body.Attributes

	// Additional validation.
	if !rexAuthorID.MatchString(body.ID) {
		return josh.BadRequest(josh.Error{
			Detail: "invalid publisher ID",
			Source: josh.SourcePointer("/data/id"),
			Code:   "bad-id",
		})
	}
	if reservedUsername(body.ID) {
		return josh.BadRequest(josh.Error{
			Detail: "ID is reserved and cannot be used",
			Source: josh.SourcePointer("/data/id"),
		})
	}
	_, err = queries.GetPublisherByEmail(r.Context(), string(email))
	if err != pgx.ErrNoRows {
		if err != nil {
			return shared.ServerErrorR(r, "failed to check email availability", err)
		}
		return josh.BadRequest(josh.Error{
			Detail: "you've already registered a publisher",
		})
	}
	_, err = queries.GetPublisher(r.Context(), body.ID)
	if err != pgx.ErrNoRows {
		if err != nil {
			return shared.ServerErrorR(r, "failed to check ID availability", err)
		}
		return josh.BadRequest(josh.Error{
			Detail: "the given ID is already taken",
			Source: josh.SourcePointer("/data/id"),
		})
	}
	links, err := json.Marshal(attrs.Links)
	if err != nil {
		return shared.ServerErrorR(r, "failed to save links", err)
	}

	// Save the user in the DB.
	params := db.AddPublisherParams{
		ID:       body.ID,
		Email:    email,
		Name:     attrs.Name,
		Links:    links,
		Short:    attrs.Short,
		About:    attrs.About,
		Pronouns: attrs.Pronouns,
	}
	publisher, err := queries.AddPublisher(r.Context(), params)
	if err != nil {
		return shared.ServerErrorR(r, "failed to create publisher", err)
	}

	return josh.Created(formatPublisher(publisher))
}

func formatShortPublisher(p db.Publisher) josh.Data[ShortPublisher] {
	var links map[string]string
	_ = json.Unmarshal(p.Links, &links)
	return josh.Data[ShortPublisher]{
		ID:   p.ID,
		Type: "publisher",
		Attributes: ShortPublisher{
			Name:     p.Name,
			Short:    p.Short,
			Pronouns: p.Pronouns,
		},
	}
}

func formatPublisher(p db.Publisher) josh.Data[Publisher] {
	var links map[string]string
	_ = json.Unmarshal(p.Links, &links)
	return josh.Data[Publisher]{
		ID:   p.ID,
		Type: "publisher",
		Attributes: Publisher{
			Name:       p.Name,
			Links:      links,
			Short:      p.Short,
			About:      p.About,
			Pronouns:   p.Pronouns,
			Visibility: p.Visibility,
			Moderation: p.Moderation,
			CreatedAt:  p.CreatedAt.Time,
			UpdatedAt:  p.UpdatedAt.Time,
		},
	}
}

func reservedUsername(name string) bool {
	switch strings.ToLower(name) {
	// roles
	case "anonymous":
	case "admin":
	case "administrator":
	case "moderator":
	case "root":
	// some swear words
	case "penis":
	case "fuck":
	// words used in UI ("domain language")
	case "bot":
	case "author":
	case "publisher":
	case "app":
	case "firefly":
	case "fireflyzero":
	case "firefly-zero":
	case "user":
	case "product":
	// JS keywords
	case "null":
	case "nil":
	case "none":
	case "nan":
	case "number":
	case "string":
	default:
		return false
	}
	return true
}
