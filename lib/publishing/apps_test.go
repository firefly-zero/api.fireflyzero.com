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
	is.Equal(r.StatusCode, 404)
	c.EqBody(r, `{"errors": [{
		"detail": any,
		"code": "app-404"
	}]}`)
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
	u := c.User("aragorn@example.com")
	u.Register()
	r := u.Get("/publisher/apps")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)
}
