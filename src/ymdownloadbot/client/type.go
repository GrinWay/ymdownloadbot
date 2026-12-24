package client

import (
	"net/http"
	"net/url"
)

type client struct {
	URL    *url.URL
	Client *http.Client
}
