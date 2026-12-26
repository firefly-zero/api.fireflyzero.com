package publishing_test

import (
	"testing"

	"github.com/firefly-zero/api.fireflyzero.com/lib/apitest"
	"github.com/matryer/is"
)

func TestListAuthors_Empty(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	r := c.Get("/authors")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)
}

func TestListAuthors(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("merry@example.com")

	r := c.Get("/authors")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)

	u.Register()
	r = c.Get("/authors")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)

	u.Approve()
	r = c.Get("/authors")
	c.EqBody(r, `{"data": [{
		"id": "merry",
		"type": "author",
		"attributes": object
	}]}`)
	is.Equal(r.StatusCode, 200)
}

func TestGetAuthor_NotFound(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	r := c.Get("/author/whatever")
	is.Equal(r.StatusCode, 404)
	c.EqBody(r, `{"errors": [{
		"detail": string,
		"code": "author-404"
	}]}`)
}

func TestAddAuthor_EmptyRequest(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("frodo@example.com")
	r := u.Put("/author", `{"data": {}}`)
	c.EqBody(r, `{"errors": [{"detail": string}]}`)
	is.Equal(r.StatusCode, 400)
}

func TestAddAuthor(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("bilbo@example.com")
	r := u.Put("/author", `{"data": {
		"type": "author",
		"id": "lux",
		"attributes": {
			"name": "Lux",
			"links": {"home": "https://fireflyzero.com"},
			"short": "Home of bright ideas.",
			"details": "We make it FOSS, we make it cool.",
			"pronouns": "they/them"
		}
	}}`)
	c.EqBody(r, `{"data": {
		"id": "lux",
		"type": "author",
		"attributes": {
			"name": "Lux",
			"links": {"home": "https://fireflyzero.com"},
			"short": "Home of bright ideas.",
			"details": "We make it FOSS, we make it cool.",
			"pronouns": "they/them",

			"moderation": "pending",
			"visibility": "public",
			"created_at": string,
			"updated_at": string
		}
	}}`)
	is.Equal(r.StatusCode, 201)
}

func TestAddAuthor_OptionalFields(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("legolas@example.com")
	r := u.Put("/author", `{"data": {
		"type": "author",
		"id": "lux",
		"attributes": {
			"name": "Lux",
			"links": {"home": "https://fireflyzero.com"},
			"short": "Home of bright ideas.",
			"details": null,
			"pronouns": null
		}
	}}`)
	c.EqBody(r, `{"data": {
		"id": "lux",
		"type": "author",
		"attributes": {
			"name": "Lux",
			"links": {"home": "https://fireflyzero.com"},
			"short": "Home of bright ideas.",
			"details": null,
			"pronouns": null,

			"moderation": "pending",
			"visibility": "public",
			"created_at": string,
			"updated_at": string
		}
	}}`)
	is.Equal(r.StatusCode, 201)
}
