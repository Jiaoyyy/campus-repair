package app

import (
	"strings"
	"unicode"
)

// focusPassage narrows an indexed chunk only when a paragraph has lexical
// support. A vector-only match can use the entire original context.
func focusPassage(e Evidence, query string) Evidence {
	words := []rune(strings.ToLower(query))
	terms := map[string]bool{}
	for i := 1; i < len(words); i++ {
		if unicode.IsLetter(words[i-1]) && unicode.IsLetter(words[i]) {
			terms[string(words[i-1:i+1])] = true
		}
	}
	text := []rune(e.Text)
	bestStart, bestEnd, bestScore := 0, len(text), 1
	ambiguous := false
	consider := func(start, end int) {
		for start < end && unicode.IsSpace(text[start]) {
			start++
		}
		for end > start && unicode.IsSpace(text[end-1]) {
			end--
		}
		if end-start < 10 || text[start] == '#' {
			return
		}
		part := strings.ToLower(string(text[start:end]))
		score := 0
		for term := range terms {
			if strings.Contains(part, term) {
				score++
			}
		}
		if score > bestScore {
			bestStart, bestEnd, bestScore = start, end, score
			ambiguous = false
		} else if score == bestScore {
			ambiguous = true
		}
	}
	start := 0
	for i, ch := range text {
		if ch == '\n' || (i-start >= 140 && strings.ContainsRune("。！？.!?", ch)) {
			consider(start, i+1)
			start = i + 1
		}
	}
	consider(start, len(text))
	if ambiguous {
		return e
	}
	e.End = e.Start + bestEnd
	e.Start += bestStart
	e.Text = string(text[bestStart:bestEnd])
	return e
}

// Remove excerpts duplicated by the overlap between indexed chunks. Keep
// distinct passages and preserve their retrieval order.
func removeContainedPassages(hits []Evidence) []Evidence {
	selected := make([]Evidence, 0, len(hits))
	for i, hit := range hits {
		contained := false
		for j, other := range hits {
			if i == j || hit.MaterialID != other.MaterialID || hit.Generation != other.Generation {
				continue
			}
			if other.Start <= hit.Start && other.End >= hit.End &&
				(other.Start < hit.Start || other.End > hit.End || j < i) {
				contained = true
				break
			}
		}
		if !contained {
			selected = append(selected, hit)
		}
	}
	return selected
}
