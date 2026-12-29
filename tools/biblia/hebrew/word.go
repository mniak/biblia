package hebrew

import (
	"strings"
	"unicode"
)

type wordBlock struct {
	start, end int
}

func uniqueWordBlocks(segments []SourceSegment) []wordBlock {
	type keyedBlock struct {
		key string
		wordBlock
	}
	var blocks []keyedBlock
	counts := map[string]int{}
	previousKey := ""
	for i, segment := range segments {
		parts := strings.Split(segment.Ref, ".")
		if len(parts) < 4 {
			previousKey = ""
			continue
		}
		key := strings.Join(parts[:4], ".")
		if key == previousKey {
			blocks[len(blocks)-1].end = i + 1
		} else {
			blocks = append(blocks, keyedBlock{key, wordBlock{i, i + 1}})
			counts[key]++
		}
		previousKey = key
	}
	var unique []wordBlock
	for _, b := range blocks {
		if counts[b.key] == 1 {
			unique = append(unique, b.wordBlock)
		}
	}
	return unique
}

func validHebrewWord(word []SourceSegment) bool {
	if len(word) == 0 {
		return false
	}
	var key string
	for i, segment := range word {
		parts, index, ok := segmentReference(segment.Ref)
		if !ok || index != i+1 || segment.Lang != "H" || strings.ContainsFunc(parts[0], unicode.IsSpace) {
			return false
		}
		currentKey := strings.Join(parts[:4], ".")
		if i > 0 && currentKey != key {
			return false
		}
		key = currentKey
	}
	return true
}
