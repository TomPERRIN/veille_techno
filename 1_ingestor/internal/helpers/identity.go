package helpers

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

// ArticleNamespace
// The namespace of the article UUIDs (v5). Several services, potentially in
// several languages, have to agree on the identity of an article: its id is
// computed, not random, so it is always the same for a same article.
var ArticleNamespace = uuid.NewSHA1(uuid.NameSpaceDNS, []byte("veille.edu.forestier.re"))

// trackingParameters are removed as they change from one link to another without changing the article.
var trackingParameters = []string{
	"utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content",
	"fbclid", "gclid", "mc_cid", "mc_eid",
	"ref", "ref_src", "source",
	"at_medium", "at_campaign",
}

// ArticleId
// Returns the id of an article: the UUID v5 of its canonical URL.
// Deterministic: the same article always gets the same id, in the database,
// in the NATS messages and in the API.
func ArticleId(canonicalUrl string) uuid.UUID {
	return uuid.NewSHA1(ArticleNamespace, []byte(canonicalUrl))
}

// CanonicalUrl
// The same article always gives the same canonical URL:
// scheme://host/path, plus the query without its tracking parameters
// The fragment (#...) is a separate field of the parsed URL: it is simply not used.
func CanonicalUrl(rawUrl string) (string, error) {
	parsedUrl, err := url.Parse(strings.TrimSpace(rawUrl))
	if err != nil {
		return "", err
	}
	if parsedUrl.Scheme == "" || parsedUrl.Host == "" {
		return "", fmt.Errorf("%q is not an absolute URL", rawUrl)
	}

	query := parsedUrl.Query()
	for _, trackingParameter := range trackingParameters {
		query.Del(trackingParameter)
	}

	canonicalUrl := parsedUrl.Scheme + "://" + strings.ToLower(parsedUrl.Host) + parsedUrl.Path
	if len(query) > 0 {
		canonicalUrl += "?" + query.Encode() // Encode also sorts the parameters by name
	}
	return canonicalUrl, nil
}
