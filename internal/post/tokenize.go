package post

import "strings"

// maxTokens caps how many distinct search tokens a snip contributes, so
// document size and the array-contains-any fanout stay bounded.
const maxTokens = 30

// tokenize splits text into lowercased, deduped word tokens for the
// contentTokens search index. Tokens shorter than 2 characters are dropped
// as too noisy to be useful search terms.
func tokenize(text string) []string {
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})

	seen := make(map[string]bool, len(fields))
	tokens := make([]string, 0, len(fields))
	for _, f := range fields {
		if len(f) < 2 || seen[f] {
			continue
		}
		seen[f] = true
		tokens = append(tokens, f)
		if len(tokens) >= maxTokens {
			break
		}
	}
	return tokens
}

// normalizeTags lowercases, trims, and dedupes tags, capping at MaxTags.
func normalizeTags(tags []string) []string {
	seen := make(map[string]bool, len(tags))
	out := make([]string, 0, MaxTags)
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
		if len(out) >= MaxTags {
			break
		}
	}
	return out
}
