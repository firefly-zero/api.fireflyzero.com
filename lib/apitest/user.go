package apitest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
)

// Test client that can be used to send authenticated API requests.
type TestUser struct {
	client TestClient
	email  string
	token  string
}

func newUser(client TestClient, email string) TestUser {
	return TestUser{client: client, email: email}
}

func (u *TestUser) Get(path string) *http.Response {
	return u.Do("GET", path, "")
}

func (u *TestUser) Post(path string, body string) *http.Response {
	return u.Do("POST", path, body)
}

func (u *TestUser) Put(path string, body string) *http.Response {
	return u.Do("PUT", path, body)
}

// Send request using a test user.
func (u *TestUser) Do(method, path, body string) *http.Response {
	return u.doReader(method, path, bytes.NewBufferString(body))
}

func (u *TestUser) doReader(method, path string, body io.Reader) *http.Response {
	c := u.client
	u.fetchToken()
	client := c.server.Client()
	req, err := http.NewRequest(method, c.server.URL+path, body)
	c.is.NoErr(err)
	req.Header.Set("Authorization", "Bearer "+u.token)
	req.Header.Set("Accept", "application/vnd.api+json")
	req.Header.Set("Content-Type", "application/vnd.api+json")
	req.Header.Set("X-Api-Version", "2025-06-09")
	resp, err := client.Do(req)
	c.is.NoErr(err)
	return resp
}

func (u *TestUser) fetchToken() {
	c := u.client
	c.t.Helper()
	if u.token != "" {
		return
	}
	if u.email == "" {
		c.t.Fatal("email is not provided")
	}
	resp := c.Get("/dev/token?email=" + u.email)
	c.is.Equal(resp.StatusCode, 200)
	body := map[string]map[string]any{}
	err := json.NewDecoder(resp.Body).Decode(&body)
	c.is.NoErr(err)
	attrs := body["data"]["attributes"].(map[string]any)
	u.token = attrs["token"].(string)
}

// Register the publisher associated with this test client.
func (u *TestUser) Register() {
	c := u.client
	name, _, _ := strings.Cut(u.email, "@")
	reqBody := `{"data": {
		"type": "publisher",
		"id": "` + name + `",
		"attributes": {
			"name": "` + strings.ToUpper(name[:1]) + name[1:] + `",
			"links": {"home": "https://fireflyzero.com"},
			"short": "Test publisher.",
			"details": "A test is a test, don't judge me.",
			"pronouns": "they/them"
		}
	}}`
	r := u.Put("/publisher", reqBody)
	c.EqBody(r, `{"data": any}`)
	c.is.Equal(r.StatusCode, 201)
}

func (u *TestUser) Approve() {
	c := u.client
	name, _, _ := strings.Cut(u.email, "@")
	params := db.SetPublisherModerationParams{
		Moderation: db.ModerationApproved,
		ID:         name,
	}
	_, err := u.client.Queries.SetPublisherModeration(c.t.Context(), params)
	c.is.NoErr(err)
}
