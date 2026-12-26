package publishing_test

import (
	"testing"

	"github.com/firefly-zero/api.fireflyzero.com/lib/apitest"
	"github.com/matryer/is"
)

func TestListApps_Empty(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	r := c.Get("/apps")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)
}

func TestGetApp_NotFound(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	r := c.Get("/app/whoever.whatever")
	c.EqBody(r, `{"errors": [{
		"detail": any,
		"code": "app-404"
	}]}`)
	is.Equal(r.StatusCode, 404)
}

func TestListMyApps_NoPublisher(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("aragorn@example.com")
	r := u.Get("/publisher/apps")
	is.Equal(r.StatusCode, 404)
	c.EqBody(r, `{"errors": [{
		"detail": string,
		"code": "publisher-404"
	}]}`)
}

func TestListMyApps_Empty(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("gandalf@example.com")
	u.Register()
	r := u.Get("/publisher/apps")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)
}

func TestAddApp_NotApproved(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("galadriel@example.com")
	u.Register()
	r := u.Put("/publisher/app", `{}`)
	is.Equal(r.StatusCode, 403)
	c.EqBody(r, `{"errors": [{
		"detail": string,
		"code": "publisher-blocked"
	}]}`)
}

func TestAddApp_EmptyRequest(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("sauron@example.com")
	u.Register()
	u.Approve()
	r := u.Put("/publisher/app", `{}`)
	is.Equal(r.StatusCode, 400)
	c.EqBody(r, `{"errors": [any]}`)
}

func TestAddApp(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	u := c.User("saruman@example.com")
	u.Register()
	u.Approve()
	r := u.Put("/publisher/app", `{"data": {
		"id": "saruman.orthanc",
		"type": "app",
		"attributes": {
			"name": "Orthanc",
			"short": "Produces orcs",
			"details": "I didn't make it but I gonna use it ;)",
			"players": 2,
			"visibility": "public",
			"copublisher": null,
			"download": "https://example.com/download/orthanc",
			"icon": "fa-solid fa-chess-rook",
			"links": {}
		}
	}}`)
	c.EqBody(r, `{"data": any}`)
	is.Equal(r.StatusCode, 201)
}
