package apitest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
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

func (u *TestUser) GetUser(path string) *http.Response {
	return u.DoUser("GET", path, "")
}

// Send request using a test user.
func (u *TestUser) DoUser(method, path, body string) *http.Response {
	return u.DoUserReader(method, path, bytes.NewBufferString(body))
}

func (u *TestUser) DoUserReader(method, path string, body io.Reader) *http.Response {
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
	resp := c.DoAnon("GET", "/dev/token?email="+u.email, "")
	c.is.Equal(resp.StatusCode, 200)
	body := map[string]map[string]any{}
	err := json.NewDecoder(resp.Body).Decode(&body)
	c.is.NoErr(err)
	attrs := body["data"]["attributes"].(map[string]any)
	u.token = attrs["token"].(string)
}

// Register the user associated with this test client.
func (u *TestUser) Register() {
	c := u.client
	reqBody := `{"data": {
		"type": "me",
		"attributes": {
			"language": "en",
			"country": "NL",
			"timezone": "Europe/Amsterdam"
		}
	}}`
	r := u.DoUser("POST", "/users/me", reqBody)
	EqBody(c.is, r, `{"data": ANY}`)
	c.is.Equal(r.StatusCode, 201)
}

func (u *TestUser) GetMe() map[string]any {
	c := u.client
	r := u.DoUser("GET", "/users/me", ``)
	body := EqBody(u.client.is, r, `{"data": ANY}`)
	c.is.Equal(r.StatusCode, 200)
	return GetResource(body)
}
