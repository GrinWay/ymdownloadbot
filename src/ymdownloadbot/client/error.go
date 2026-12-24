package client

import "errors"

var UrlParseErr = errors.New("URL parsing error")
var NotHttpAndHttpsSchemeErr = errors.New("not http and https scheme error")
var EmptyHostErr = errors.New("empty host error")
