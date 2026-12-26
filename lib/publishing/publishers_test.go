package publishing_test

import (
	"testing"

	"github.com/firefly-zero/api.fireflyzero.com/lib/apitest"
	"github.com/matryer/is"
)

func TestListPublishers_Empty(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	r := c.Get("/publishers")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)
}

func TestListPublishers(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("merry@example.com")

	r := c.Get("/publishers")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)

	u.Register()
	r = c.Get("/publishers")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)

	u.Approve()
	r = c.Get("/publishers")
	c.EqBody(r, `{"data": [{
		"id": "merry",
		"type": "publisher",
		"attributes": object
	}]}`)
	is.Equal(r.StatusCode, 200)
}

func TestGetPublisher_NotFound(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	r := c.Get("/publisher/whatever")
	is.Equal(r.StatusCode, 404)
	c.EqBody(r, `{"errors": [{
		"detail": string,
		"code": "publisher-404"
	}]}`)
}

func TestAddPublisher_EmptyRequest(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("frodo@example.com")
	r := u.Put("/publisher", `{"data": {}}`)
	c.EqBody(r, `{"errors": [{"detail": string}]}`)
	is.Equal(r.StatusCode, 400)
}

func TestAddPublisher(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("bilbo@example.com")
	r := u.Put("/publisher", `{"data": {
		"type": "publisher",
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
		"type": "publisher",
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

func TestAddPublisher_OptionalFields(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("legolas@example.com")
	r := u.Put("/publisher", `{"data": {
		"type": "publisher",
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
		"type": "publisher",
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
