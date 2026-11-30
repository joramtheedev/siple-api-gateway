package gateway

import (
	"net/url"
	"sync/atomic"
)

type backend struct {
	url   *url.URL
	alive atomic.Bool
}
