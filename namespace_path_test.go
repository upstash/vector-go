package vector

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type captureTransport struct {
	urls []string
}

func (c *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.urls = append(c.urls, r.URL.String())
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"result": null}`)),
		Request:    r,
	}, nil
}

func newCaptureIndex() (*Index, *captureTransport) {
	transport := &captureTransport{}
	index := NewIndexWith(Options{
		Url:    "https://example.com",
		Token:  "token",
		Client: &http.Client{Transport: transport},
	})
	return index, transport
}

// namespaceOperations has every operation that has the namespace in its path.
var namespaceOperations = []struct {
	path string
	run  func(ns *Namespace) error
}{
	{"upsert", func(ns *Namespace) error { return ns.Upsert(Upsert{}) }},
	{"upsert", func(ns *Namespace) error { return ns.UpsertMany([]Upsert{{}}) }},
	{"upsert-data", func(ns *Namespace) error { return ns.UpsertData(UpsertData{}) }},
	{"upsert-data", func(ns *Namespace) error { return ns.UpsertDataMany([]UpsertData{{}}) }},
	{"fetch", func(ns *Namespace) error { _, err := ns.Fetch(Fetch{}); return err }},
	{"query", func(ns *Namespace) error { _, err := ns.Query(Query{}); return err }},
	{"query-data", func(ns *Namespace) error { _, err := ns.QueryData(QueryData{}); return err }},
	{"range", func(ns *Namespace) error { _, err := ns.Range(Range{}); return err }},
	{"delete", func(ns *Namespace) error { _, err := ns.Delete("1"); return err }},
	{"delete", func(ns *Namespace) error { _, err := ns.DeleteMany([]string{"1"}); return err }},
	{"update", func(ns *Namespace) error { _, err := ns.Update(Update{}); return err }},
	{"resumable-query", func(ns *Namespace) error { _, _, err := ns.ResumableQuery(ResumableQuery{}); return err }},
	{"resumable-query-data", func(ns *Namespace) error { _, _, err := ns.ResumableQueryData(ResumableQueryData{}); return err }},
	{"reset", func(ns *Namespace) error { return ns.Reset() }},
	{"delete-namespace", func(ns *Namespace) error { return ns.DeleteNamespace() }},
}

func TestNamespacePath(t *testing.T) {
	accepted := map[string]string{
		"":                   "",
		"my-namespace_1":     "/my-namespace_1",
		"tenant.a":           "/tenant.a",
		"a..b":               "/a..b",
		"a?b":                "/a%3Fb",
		"a#b":                "/a%23b",
		"a b":                "/a%20b",
		"user:1@example.com": "/user:1@example.com",
		"a+b=c":              "/a+b=c",
		"é":                  "/%C3%A9",
	}
	for ns, suffix := range accepted {
		t.Run("accepts "+ns, func(t *testing.T) {
			index, transport := newCaptureIndex()
			var expected []string
			for _, op := range namespaceOperations {
				require.NoError(t, op.run(index.Namespace(ns)))
				expected = append(expected, "https://example.com/"+op.path+suffix)
			}
			require.Equal(t, expected, transport.urls)
		})
	}

	rejected := map[string]string{
		".":      `cannot be "." or ".."`,
		"..":     `cannot be "." or ".."`,
		"a/b":    `cannot contain "/" or "\"`,
		`a\b`:    `cannot contain "/" or "\"`,
		"100%":   "without percent-encoding",
		"a%20b":  "without percent-encoding",
		"a\tb":   "control characters",
		"a\nb":   "control characters",
		"a\x00b": "control characters",
		"a\x7fb": "control characters",
	}
	for ns, message := range rejected {
		t.Run("rejects "+ns, func(t *testing.T) {
			index, transport := newCaptureIndex()
			for _, op := range namespaceOperations {
				require.ErrorContains(t, op.run(index.Namespace(ns)), message, op.path)
			}
			require.Empty(t, transport.urls)
		})
	}
}
