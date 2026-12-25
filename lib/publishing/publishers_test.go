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
	apitest.EqBody(is, r, `{"data": []}`)
	is.Equal(r.StatusCode, 200)
}
