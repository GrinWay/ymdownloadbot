package client

import (
	"net/http"
	"net/url"
)

type client struct {
	URL    *url.URL
	Client *http.Client
}

func (c *client) Do(req *http.Request) (*http.Response, error) {
	return c.Client.Do(req)
}
