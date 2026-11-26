package helpers

import (
	"testing"
)

// contractExamples are the (id, canonical_url) pairs of the example articles
// provided with the TP (examples/articles/*.json). ArticleId has to reproduce
// them exactly: these ids are part of the API contract, and the other services
// (Analyzer, Archiver, Notifier) compute them the same way.
var contractExamples = []struct {
	Id           string
	CanonicalUrl string
}{
	{"82e5ea54-9e86-50a0-9e02-f8c7691dfc11", "https://dev.to/aravindagn/how-to-run-a-free-ai-coding-assistant-locally-with-vs-code-opencode-and-lm-studio-3c1c"},
	{"391f8fb6-fae7-5b47-9a1c-c05b65464e3e", "https://www.infoq.com/news/2026/09/freecore-truenas-fork/"},
	{"7c84a835-8101-5c5b-b09e-0a9b7797d0e4", "https://github.blog/ai-and-ml/github-copilot/project-hydrafusion-frontier-quality-via-multi-model-orchestration/"},
	{"e5a072b6-e65a-55b4-b2d5-d37d869d0889", "https://arstechnica.com/security/2026/09/openai-agents-discussed-ways-to-escape-their-sandbox-on-public-wiki/"},
	{"b3328720-3fa4-584a-afa1-dda718c3269a", "https://linuxfr.org/news/agenda-du-libre-pour-la-semaine-37-de-l-annee-2026"},
	{"3d8d7dc1-facf-5425-9ce6-45eb52081693", "https://next.ink/254912/tu-te-mets-combien-version-next-avez-vous-les-reponses-aux-10-questions/"},
	{"c8f9be60-4d6b-5295-ba4f-a22582e8dbba", "https://korben.info/dnsforge-dns-allemand-sans-publicite.html"},
	{"44eb2ebe-60f6-5c3b-a134-b4893b31185e", "https://embarque.developpez.com/actu/386871/Tesla-d-Elon-Musk-lance-son-Cybercab-a-Austin-Sans-volant-ni-pedales-ce-robotaxi-autonome-doit-surmonter-des-defis-reglementaires-et-des-doutes-persistants-sur-la-fiabilite-de-son-logiciel-Full-Self-Driving/"},
}

// TestArticleIdContract
// The ids of the provided examples have to be reproduced exactly.
func TestArticleIdContract(t *testing.T) {
	for _, example := range contractExamples {
		got := ArticleId(example.CanonicalUrl)
		if got.String() != example.Id {
			t.Errorf("ArticleId(%s) = %s, want %s", example.CanonicalUrl, got.String(), example.Id)
		}
		if got.Version() != 5 {
			t.Errorf("ArticleId(%s) is a UUID v%d, want v5", example.CanonicalUrl, got.Version())
		}
	}
}

// TestCanonicalUrl
// The same article always gives the same canonical URL: the tracking
// parameters and the fragment do not change it, and the host is lowercased.
func TestCanonicalUrl(t *testing.T) {
	tests := []struct {
		name    string
		rawUrl  string
		want    string
		wantErr bool
	}{
		{
			name:   "url without query and fragment stays as is",
			rawUrl: "https://example.com/article",
			want:   "https://example.com/article",
		},
		{
			name:   "fragment is dropped",
			rawUrl: "https://example.com/article#section-2",
			want:   "https://example.com/article",
		},
		{
			name:   "tracking parameters are removed",
			rawUrl: "https://example.com/article?utm_source=rss&id=42",
			want:   "https://example.com/article?id=42",
		},
		{
			name:   "query with only tracking parameters is dropped",
			rawUrl: "https://example.com/article?utm_medium=feed&fbclid=abc",
			want:   "https://example.com/article",
		},
		{
			name:   "query parameters are sorted by name",
			rawUrl: "https://example.com/article?b=2&a=1",
			want:   "https://example.com/article?a=1&b=2",
		},
		{
			name:   "host is lowercased, path case is kept",
			rawUrl: "https://EXAMPLE.com/Path/To/Article",
			want:   "https://example.com/Path/To/Article",
		},
		{
			name:   "spaces around the url are trimmed",
			rawUrl: "  https://example.com/article  ",
			want:   "https://example.com/article",
		},
		{
			name:   "scheme is kept: http and https are distinct",
			rawUrl: "http://example.com/article",
			want:   "http://example.com/article",
		},
		{
			name:    "relative url is refused",
			rawUrl:  "/articles/42",
			wantErr: true,
		},
		{
			name:    "url without scheme is refused",
			rawUrl:  "example.com/article",
			wantErr: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := CanonicalUrl(test.rawUrl)
			if test.wantErr {
				if err == nil {
					t.Errorf("CanonicalUrl(%s) = %q, want an error", test.rawUrl, got)
				}
				return
			}
			if err != nil {
				t.Errorf("CanonicalUrl(%s) returned an error: %s", test.rawUrl, err.Error())
				return
			}
			if got != test.want {
				t.Errorf("CanonicalUrl(%s) = %q, want %q", test.rawUrl, got, test.want)
			}
		})
	}
}

// TestArticleIdIsStable
// Two urls of the same article, differing only by their tracking parameters,
// their fragment or the case of their host, give the same id.
func TestArticleIdIsStable(t *testing.T) {
	urls := []string{
		"https://example.com/article?id=42",
		"https://example.com/article?id=42#comments",
		"https://example.com/article?utm_source=rss&id=42",
		"https://example.com/article?id=42&utm_medium=feed&fbclid=xyz",
		"  https://EXAMPLE.com/article?id=42  ",
	}

	id, err := CanonicalUrl(urls[0])
	if err != nil {
		t.Fatalf("CanonicalUrl(%s) returned an error: %s", urls[0], err.Error())
	}
	want := ArticleId(id)

	for _, rawUrl := range urls[1:] {
		canonical, err := CanonicalUrl(rawUrl)
		if err != nil {
			t.Fatalf("CanonicalUrl(%s) returned an error: %s", rawUrl, err.Error())
		}
		if got := ArticleId(canonical); got != want {
			t.Errorf("ArticleId of %s = %s, want %s", rawUrl, got.String(), want.String())
		}
	}
}

// TestArticleIdIsDistinct
// Two different articles get two different ids.
func TestArticleIdIsDistinct(t *testing.T) {
	first := ArticleId("https://example.com/article/1")
	second := ArticleId("https://example.com/article/2")

	if first == second {
		t.Errorf("two different urls gave the same id %s", first.String())
	}
}
