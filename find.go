package zet

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

type FindCmd struct {
	Query   []string  `arg:"" optional:"" help:"Terms to search for. Quote a phrase to match it exactly. Omit to list every zet that passes the filters"`
	Body    bool      `short:"b" help:"Search the body as well as the title, showing matching lines"`
	Any     bool      `help:"Match zets with any term instead of all terms"`
	Regex   bool      `short:"e" help:"Treat each term as a regular expression"`
	Context int       `short:"C" help:"Lines to show around each matching line"`
	Tag     []string  `short:"t" help:"Only zets with this tag. Repeat to require several"`
	Since   time.Time `format:"2006-01-02" placeholder:"YYYY-MM-DD" help:"Only zets created on or after this date (UTC)"`
	Until   time.Time `format:"2006-01-02" placeholder:"YYYY-MM-DD" help:"Only zets created on or before this date (UTC)"`
	Sort    string    `enum:"oldest,newest,relevance" default:"oldest" help:"Order of results: oldest, newest or relevance"`
	Limit   int       `short:"n" help:"Maximum number of zets, applied after sorting. 0 means no limit"`
	JSON    bool      `name:"json" help:"Print JSON"`
	Content bool      `help:"Include the full text of each zet. Needs --json"`
}

func (c *FindCmd) Help() string {
	return `Searches ignore case. Results are printed as "<isosec> <title>", followed by
"<line>:<text>" for each matching line when --body is set.

With --json the output is an array of objects with the fields id, title, date,
tags, path, matches (line, text, before, after) and content. No results prints [].

Examples:
  zet find nats jetstream --body --sort relevance --limit 10 --json
  zet find "connection refused" --body --context 2
  zet find --tag golang --tag testing --since 2024-01-01
  zet find --regex 'go(lang)?:'`
}

func (c *FindCmd) Validate() error {
	if c.Content && !c.JSON {
		return errors.New("--content needs --json")
	}
	if c.Limit < 0 || c.Context < 0 {
		return errors.New("--limit and --context cannot be negative")
	}
	return nil
}

func (c *FindCmd) Run() error {
	notes, err := loadNotes()
	if err != nil {
		return err
	}
	results, err := c.search(notes)
	if err != nil {
		return err
	}
	return printNotes(results, c.JSON)
}

func (c *FindCmd) search(notes []Note) ([]Note, error) {
	terms, err := compileTerms(c.Query, c.Regex)
	if err != nil {
		return nil, err
	}
	var results []Note
	for _, n := range notes {
		if !c.passesFilters(n) || !c.match(&n, terms) {
			continue
		}
		if c.Content {
			n.Content = n.text
		}
		results = append(results, n)
	}
	slices.SortStableFunc(results, func(a, b Note) int {
		switch {
		case c.Sort == "relevance" && a.score != b.score:
			return b.score - a.score
		case c.Sort == "relevance" || c.Sort == "newest":
			return strings.Compare(b.ID, a.ID)
		default:
			return strings.Compare(a.ID, b.ID)
		}
	})
	if c.Limit > 0 && len(results) > c.Limit {
		results = results[:c.Limit]
	}
	return results, nil
}

func (c *FindCmd) passesFilters(n Note) bool {
	for _, tag := range c.Tag {
		if !hasTag(n.Tags, tag) {
			return false
		}
	}
	if !c.Since.IsZero() && n.created.Before(c.Since) {
		return false
	}
	if !c.Until.IsZero() && (n.created.IsZero() || !n.created.Before(c.Until.AddDate(0, 0, 1))) {
		return false
	}
	return true
}

func (c *FindCmd) match(n *Note, terms []*regexp.Regexp) bool {
	if len(terms) == 0 {
		return true
	}
	const titleWeight, maxBodyScore = 10, 9
	lines := strings.Split(n.text, "\n")
	hitLines := map[int]bool{}
	hits := 0
	for _, term := range terms {
		hit := term.MatchString(n.Title)
		if hit {
			n.score += titleWeight
		}
		if c.Body {
			bodyHits := 0
			for i, line := range lines[1:] {
				if term.MatchString(line) {
					hit = true
					hitLines[i+1] = true
					bodyHits++
				}
			}
			n.score += min(bodyHits, maxBodyScore)
		}
		if hit {
			hits++
		}
	}
	if hits == 0 || (!c.Any && hits < len(terms)) {
		return false
	}
	for i := range lines {
		if hitLines[i] {
			n.Matches = append(n.Matches, Match{
				Line:   i + 1,
				Text:   strings.TrimRight(lines[i], "\r"),
				Before: lines[max(0, i-c.Context):i],
				After:  lines[i+1 : min(len(lines), i+1+c.Context)],
			})
		}
	}
	return true
}

func compileTerms(query []string, isRegex bool) ([]*regexp.Regexp, error) {
	terms := make([]*regexp.Regexp, 0, len(query))
	for _, q := range query {
		pattern := q
		if !isRegex {
			pattern = regexp.QuoteMeta(q)
		}
		term, err := regexp.Compile("(?i)" + pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid regular expression %q: %w", q, err)
		}
		terms = append(terms, term)
	}
	return terms, nil
}
