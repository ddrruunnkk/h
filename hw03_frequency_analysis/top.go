package hw03frequencyanalysis

import (
	"sort"
	"strings"
)

func Top10(text string) []string {
	if text == "" {
		return []string{}
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{}
	}
	freq := make(map[string]int)
	for _, word := range words {
		freq[word]++
	}
	type pair struct {
		word  string
		count int
	}
	pairs := make([]pair, 0, len(freq))
	for word, count := range freq {
		pairs = append(pairs, pair{word: word, count: count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].word < pairs[j].word
	})
	result := make([]string, 0, 10)
	for i := 0; i < len(pairs) && i < 10; i++ {
		result = append(result, pairs[i].word)
	}

	return result
}
