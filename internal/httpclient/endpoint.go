package httpclient

import (
	"errors"
	"fmt"
	"net/url"
)

// ErrUnsafePathSegment reports a path segment that url.JoinPath would resolve away instead of
// keeping as a resource name. It never carries the segment, which may be a session id.
var ErrUnsafePathSegment = errors.New("httpclient: unsafe path segment")

// Endpoint returns baseURL with segments appended, each escaped as exactly one path segment, and
// query encoded after it when non-empty. Escaping happens here, at the join, so a "/" or "?" in an
// id can never retarget the request. url.PathEscape leaves an empty, "." or ".." segment as it is
// and JoinPath would then clean it away or climb a level, so those are refused outright.
func Endpoint(baseURL string, segments []string, query url.Values) (string, error) {
	endpoint, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("httpclient: parse base url: %w", err)
	}

	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return "", ErrUnsafePathSegment
		}

		endpoint = endpoint.JoinPath(url.PathEscape(segment))
	}

	if len(query) > 0 {
		endpoint.RawQuery = query.Encode()
	}

	return endpoint.String(), nil
}
