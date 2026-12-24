package client

import (
	"fmt"
	"net/http"
	"net/url"
)

func NewClient(rawURL string, httpClient *http.Client) (*client, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", UrlParseErr, err)
	}

	if "http" != u.Scheme && "https" != u.Scheme {
		return nil, NotHttpAndHttpsSchemeErr
	}

	if "" == u.Host {
		return nil, EmptyHostErr
	}

	if nil == httpClient {
		httpClient = http.DefaultClient
	}

	return new(client{
		URL:    u,
		Client: httpClient,
	}), nil
}
