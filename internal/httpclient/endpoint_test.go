package httpclient_test

import (
	"net/url"

	"github.com/stretchr/testify/suite"

	"github.com/Toshik1978/firefly-jar/internal/httpclient"
)

// EndpointSuite covers httpclient.Endpoint: every segment is escaped as exactly one path segment,
// and a segment that url.JoinPath would resolve away (empty, "." or "..") is refused, so no id can
// move a request to another endpoint.
type EndpointSuite struct {
	suite.Suite
}

func (s *EndpointSuite) TestJoinsSegmentsOntoTheBasePath() {
	got, err := httpclient.Endpoint("https://example.com/api/v1/", []string{"accounts", "42", "transactions"}, nil)

	s.Require().NoError(err)
	s.Equal("https://example.com/api/v1/accounts/42/transactions", got)
}

func (s *EndpointSuite) TestEscapesEachSegmentAsOneSegment() {
	got, err := httpclient.Endpoint("https://example.com", []string{"sessions", "a/b?c#d"}, nil)

	s.Require().NoError(err)
	s.Equal("https://example.com/sessions/a%2Fb%3Fc%23d", got)
}

func (s *EndpointSuite) TestAppendsTheEncodedQuery() {
	got, err := httpclient.Endpoint("https://example.com", []string{"aspsps"}, url.Values{"country": {"LT"}})

	s.Require().NoError(err)
	s.Equal("https://example.com/aspsps?country=LT", got)
}

func (s *EndpointSuite) TestRejectsSegmentsThatJoinPathWouldResolve() {
	for _, segment := range []string{"", ".", ".."} {
		s.Run("segment "+segment, func() {
			got, err := httpclient.Endpoint("https://example.com", []string{"sessions", segment}, nil)

			s.Require().ErrorIs(err, httpclient.ErrUnsafePathSegment)
			s.Empty(got)
		})
	}
}

func (s *EndpointSuite) TestRejectsAnUnparsableBaseURL() {
	_, err := httpclient.Endpoint("://missing-scheme", []string{"accounts"}, nil)

	s.Require().Error(err)
}
