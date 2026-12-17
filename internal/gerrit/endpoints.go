package gerrit

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
)

const DocsBaseURL = "https://gerrit-review.googlesource.com/Documentation/"

// Endpoint describes one documented Gerrit REST endpoint.
type Endpoint struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Method     string   `json:"method"`
	Path       string   `json:"path"`
	Query      []string `json:"query,omitempty"`
	Raw        bool     `json:"raw,omitempty"`
	Requires   string   `json:"requires,omitempty"`
	Since      string   `json:"since,omitempty"`
	Deprecated string   `json:"deprecated,omitempty"`
	Sensitive  bool     `json:"sensitive,omitempty"`
	// Anonymous endpoints are served outside /a/; Gerrit 404s them there.
	Anonymous bool   `json:"anonymous,omitempty"`
	Doc       string `json:"doc"`
}

var paramPattern = regexp.MustCompile(`\{([^}]+)\}`)

func (e Endpoint) Group() string {
	group, _, _ := strings.Cut(e.ID, ".")
	return group
}

func (e Endpoint) Params() []string {
	var names []string
	for _, m := range paramPattern.FindAllStringSubmatch(e.Path, -1) {
		names = append(names, m[1])
	}
	return names
}

func (e Endpoint) DocURL() string { return DocsBaseURL + e.Doc }

func (e Endpoint) Writes() bool { return e.Method != "GET" }

// Expand fills the path template. Every value is escaped as one path segment.
func (e Endpoint) Expand(params map[string]string) (string, error) {
	var missing []string
	path := paramPattern.ReplaceAllStringFunc(e.Path, func(m string) string {
		name := m[1 : len(m)-1]
		v, ok := params[name]
		if !ok || v == "" {
			missing = append(missing, name)
			return m
		}
		return url.PathEscape(v)
	})
	if len(missing) > 0 {
		return "", apperr.Usage("%s needs %s", e.ID, strings.Join(missing, ", "))
	}
	return strings.TrimPrefix(path, "/"), nil
}

func FindEndpoint(id string) (Endpoint, bool) {
	for _, e := range Endpoints {
		if e.ID == id {
			return e, true
		}
	}
	return Endpoint{}, false
}

func EndpointGroups() []string {
	seen := map[string]bool{}
	var groups []string
	for _, e := range Endpoints {
		if g := e.Group(); !seen[g] {
			seen[g] = true
			groups = append(groups, g)
		}
	}
	return groups
}

// SuggestEndpoints returns IDs that contain every word of q, for "did you mean".
func SuggestEndpoints(q string) []string {
	words := strings.FieldsFunc(strings.ToLower(q), func(r rune) bool { return r == '.' || r == '-' || r == ' ' })
	var out []string
	for _, e := range Endpoints {
		hay := strings.ToLower(e.ID + " " + e.Title)
		ok := len(words) > 0
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, e.ID)
		}
	}
	sort.Strings(out)
	return out
}

func (e Endpoint) String() string { return fmt.Sprintf("%s %s", e.Method, e.Path) }

// MatchEndpoint finds the registry row whose template matches a concrete
// method and path, such as one passed to gerry api.
func MatchEndpoint(method, path string) (Endpoint, bool) {
	path = "/" + strings.Trim(strings.SplitN(path, "?", 2)[0], "/")
	var best Endpoint
	bestLiteral := -1
	for _, e := range Endpoints {
		if !strings.EqualFold(e.Method, method) {
			continue
		}
		tmpl := strings.TrimRight(e.Path, "/")
		if ok, _ := regexp.MatchString(paramPattern.ReplaceAllString(regexpQuoteTemplate(tmpl), `[^/]+`), path); ok {
			literal := len(paramPattern.ReplaceAllString(tmpl, ""))
			if literal > bestLiteral {
				best, bestLiteral = e, literal
			}
		}
	}
	return best, bestLiteral >= 0
}

func regexpQuoteTemplate(tmpl string) string {
	var b strings.Builder
	b.WriteString("^")
	last := 0
	for _, loc := range paramPattern.FindAllStringIndex(tmpl, -1) {
		b.WriteString(regexp.QuoteMeta(tmpl[last:loc[0]]))
		b.WriteString(tmpl[loc[0]:loc[1]])
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(tmpl[last:]))
	b.WriteString("/?$")
	return b.String()
}
