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
	r := c.DoAnon("GET", "/publishers", "")
	c.EqBody(r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)
}

func TestGetPublisher_NotFound(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)
	r := c.DoAnon("GET", "/publisher/whatever", "")
	is.Equal(r.StatusCode, 404)
	c.EqBody(r, `{"errors": [{
		"detail": string,
		"code": "publisher-404"
	}]}`)
}
