package publishing

import (
	"cmp"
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

var rexAuthorID = regexp.MustCompile(`^[a-z0-9-]{1,16}$`)

type ShortAuthor struct {
	Name     string  `json:"name"`
	Short    string  `json:"short"`
	Pronouns *string `json:"pronouns"`
}

type Author struct {
	ShortAuthor
	Links      map[string]string `json:"links"`
	Details    *string           `json:"details"`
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
		author, err := queries.GetAuthorByEmail(r.Context(), string(email))
		if err != nil {
			if err == pgx.ErrNoRows {
				return josh.NotFound(josh.Error{
					Detail: "you haven't registered an author yet",
					Code:   "author-404",
				})
			}
			return shared.ServerErrorR(r, "failed to fetch author", err)
		}
		r = josh.Must(josh.WithSingleton(r, author))
		return h(r)
	}
}

// GET /authors
//
// Get basic info for all public approved authors.
func ListAuthors(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	pubs, err := queries.ListAuthors(r.Context())
	if err != nil {
		return shared.ServerErrorR(r, "failed to fetch authors", err)
	}
	resps := make([]josh.Data[ShortAuthor], len(pubs))
	for i, p := range pubs {
		resps[i] = formatShortAuthor(p)
	}
	return josh.Ok(resps)
}

// GET /author
//
// Get all info about author of the current user (even if hidden or blocked).
func GetMyAuthor(r josh.Req) josh.Resp {
	author := josh.Must(josh.GetSingleton[db.Author](r))
	return josh.Ok(formatAuthor(author))
}

// GET /author/{id}
//
// Get all info for the given non-hidden approved author (author).
func GetAuthor(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	id := r.PathValue("id")
	if !rexAuthorID.MatchString(id) {
		return josh.BadRequest(josh.Error{
			Detail: "invalid author ID",
			Source: josh.SourceParameter("id"),
			Code:   "bad-id",
		})
	}

	p, err := queries.GetAuthor(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return josh.NotFound(josh.Error{
				Detail: "author not found",
				Code:   "author-404",
			})
		}
		return shared.ServerErrorR(r, "failed to fetch author", err)
	}
	if p.Moderation != db.ModerationApproved || p.Visibility == db.VisibilityHidden {
		return josh.NotFound(josh.Error{
			Detail: "author not found",
			Code:   "author-404",
		})
	}
	return josh.Ok(formatAuthor(p))
}

// PUT /author
//
// Register author for the current user.
func PutAuthor(r josh.Req) josh.Resp {
	jwt := josh.Must(josh.GetSingleton[shared.JWT](r))
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	email := jwt.Email
	body, err := schemas.ReadBody[Author](r, "author", "_put")
	if err != nil {
		return josh.BadRequest(josh.Error{Detail: err.Error()})
	}
	attrs := body.Attributes

	// Additional validation.
	if reservedUsername(body.ID) {
		return josh.BadRequest(josh.Error{
			Detail: "ID is reserved and cannot be used",
			Source: josh.SourcePointer("/data/id"),
		})
	}
	links, err := json.Marshal(attrs.Links)
	if err != nil {
		return shared.ServerErrorR(r, "failed to save links", err)
	}

	author, err := queries.GetAuthorByEmail(r.Context(), string(email))
	if err == pgx.ErrNoRows {
		_, err = queries.GetAuthor(r.Context(), body.ID)
		if err != pgx.ErrNoRows {
			if err != nil {
				return shared.ServerErrorR(r, "failed to check ID availability", err)
			}
			return josh.BadRequest(josh.Error{
				Detail: "the given ID is already taken",
				Source: josh.SourcePointer("/data/id"),
			})
		}
		author, err = queries.AddAuthor(r.Context(), db.AddAuthorParams{
			ID:       body.ID,
			Email:    email,
			Name:     attrs.Name,
			Links:    links,
			Short:    attrs.Short,
			Details:  attrs.Details,
			Pronouns: attrs.Pronouns,
		})
		if err != nil {
			return shared.ServerErrorR(r, "failed to create author", err)
		}
		return josh.Created(formatAuthor(author))

	}
	if err != nil {
		return shared.ServerErrorR(r, "failed to check email availability", err)
	}

	// Author already exists, update it.
	if author.ID != body.ID {
		josh.BadRequest(josh.Error{
			Detail: "you already have an author registered with a different ID",
			Source: josh.SourcePointer("/data/id"),
		})
	}
	author, err = queries.UpdateAuthor(r.Context(), db.UpdateAuthorParams{
		ID:         body.ID,
		Name:       attrs.Name,
		Short:      attrs.Short,
		Details:    attrs.Details,
		Pronouns:   attrs.Pronouns,
		Visibility: cmp.Or(attrs.Visibility, db.VisibilityPublic),
		Links:      links,
	})
	if err != nil {
		return shared.ServerErrorR(r, "failed to update author", err)
	}
	return josh.Ok(author)
}

func formatShortAuthor(p db.Author) josh.Data[ShortAuthor] {
	var links map[string]string
	_ = json.Unmarshal(p.Links, &links)
	return josh.Data[ShortAuthor]{
		ID:   p.ID,
		Type: "author",
		Attributes: ShortAuthor{
			Name:     p.Name,
			Short:    p.Short,
			Pronouns: p.Pronouns,
		},
	}
}

func formatAuthor(p db.Author) josh.Data[Author] {
	var links map[string]string
	_ = json.Unmarshal(p.Links, &links)
	return josh.Data[Author]{
		ID:   p.ID,
		Type: "author",
		Attributes: Author{
			Name:       p.Name,
			Links:      links,
			Short:      p.Short,
			Details:    p.Details,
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
	case "coauthor":
	case "publisher":
	case "catalog":
	case "category":
	case "categories":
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
