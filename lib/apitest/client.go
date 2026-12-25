package apitest

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/firefly-zero/api.fireflyzero.com/lib"
	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jellydator/ttlcache/v3"
	"github.com/matryer/is"
	"github.com/orsinium-labs/josh"
	"github.com/stripe/stripe-go/v84"
)

type TestClock struct {
	now *time.Time
	loc *time.Location
}

func (c *TestClock) Now() time.Time {
	if c.now != nil {
		return *c.now
	}
	return time.Now()
}

// Test client that can be used to send anonimous API requests.
type TestClient struct {
	server   *httptest.Server
	is       *is.I
	t        *testing.T
	Validate bool
	clock    *TestClock
	queries  *db.Queries
}

func NewClient(t *testing.T) TestClient {
	t.Helper()
	is := is.New(t)

	conn0, err := pgx.Connect(t.Context(), os.Getenv("API_POSTGRES_URL"))
	is.NoErr(err)
	tx, err := conn0.BeginTx(t.Context(), pgx.TxOptions{})
	conn := NewBlockingDB(tx)
	is.NoErr(err)
	queries := db.New(conn)

	logger := slog.New(newTestLogHandler(t))
	clock := &TestClock{}
	config := shared.Config{
		AuthSecret: "TEST_SECRET",
		BuildTime:  "2023-12-31",
		Debug:      true,
		Color:      "blue",
	}
	server := lib.Server{
		Logger:  logger,
		Config:  config,
		Clock:   clock.Now,
		Stripe:  stripe.NewClient(os.Getenv("API_STRIPE_KEY")),
		Queries: queries,
		Cache:   ttlcache.New[string, any](),
		KeyFunc: shared.NewKeyFunc(context.Background(), config),
	}
	mux := http.NewServeMux()
	server.RegisterEndpoints(mux)
	client := TestClient{
		server:   httptest.NewServer(mux),
		is:       is,
		t:        t,
		Validate: true,
		clock:    clock,
		queries:  queries,
	}
	t.Cleanup(func() {
		conn.Map(func(db.DBTX) {
			ctx := context.Background()
			is.NoErr(tx.Rollback(ctx))
		})
		client.server.Close()
	})
	return client
}

func (c TestClient) User(email string) TestUser {
	return newUser(c, email)
}

func (c *TestClient) SetDate(d string) {
	now := josh.Must(time.ParseInLocation(time.DateOnly, d, c.clock.loc))
	c.clock.now = &now
}

func (c *TestClient) SetTimezone(tz string) {
	loc, err := time.LoadLocation(tz)
	c.is.NoErr(err)
	c.clock.loc = loc
}

func (c *TestClient) SetTime(d string) {
	now := josh.Must(time.Parse(time.TimeOnly, d))
	if c.clock.now == nil {
		now := time.Now()
		c.clock.now = &now
	}
	old := *c.clock.now
	now = time.Date(
		old.Year(), old.Month(), old.Day(),
		now.Hour(), now.Minute(), now.Second(),
		0, c.clock.loc,
	)
	c.clock.now = &now
}

func (c *TestClient) GetAnon(path string) *http.Response {
	return c.DoAnon("GET", path, "")
}

// Send anonymous request.
func (c *TestClient) DoAnon(method, path, body string) *http.Response {
	client := c.server.Client()
	req, err := http.NewRequest(method, c.server.URL+path, bytes.NewBufferString(body))
	req.Header.Set("Accept", "application/vnd.api+json")
	req.Header.Set("Content-Type", "application/vnd.api+json")
	req.Header.Set("X-Api-Version", "2025-06-09")
	req.Header.Set("X-App-Platform", "linux")
	req.Header.Set("X-App-Version", "1.2.3")
	c.is.NoErr(err)
	resp, err := client.Do(req)
	c.is.NoErr(err)
	req.Body = io.NopCloser(bytes.NewBufferString(body))
	c.t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}
