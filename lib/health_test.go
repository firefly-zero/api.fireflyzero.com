package lib_test

import (
	"testing"

	"github.com/firefly-zero/api.fireflyzero.com/lib/apitest"
	"github.com/matryer/is"
)

func TestHealthz(t *testing.T) {
	t.Parallel()
	is := is.New(t)
	c := apitest.NewClient(t)

	{
		r := c.DoAnon("GET", "/healthz/ready", "")
		is.Equal(r.StatusCode, 200)
	}

	{
		r := c.DoAnon("GET", "/healthz/live", "")
		is.Equal(r.StatusCode, 200)
	}

	{
		r := c.DoAnon("GET", "/healthz/start", "")
		is.Equal(r.StatusCode, 200)
	}
}
