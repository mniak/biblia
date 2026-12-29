package hebrew

import (
	"strconv"
	"strings"
)

type Marker uint8

const (
	NoMarker Marker = iota
	ObjectMarker
	ParagogicHe
)

type SourceSegment struct {
	Ref   string
	Lang  string
	Lemma string
	Morph string
}

func MarkerOf(current, previous SourceSegment) Marker {
	if current.Lang != "H" {
		return NoMarker
	}
	if current.Lemma == "853" && current.Morph == "To" {
		return ObjectMarker
	}
	if current.Lemma == "1886j" && current.Morph == "Sh" && previous.Lang == "H" &&
		imperative(previous.Morph) && consecutiveSegments(current.Ref, previous.Ref) {
		return ParagogicHe
	}
	return NoMarker
}

const verbStems = "qNpPhHtQoOrmMkKilLfDjucvz"

func imperative(morph string) bool {
	return len(morph) == 6 && morph[0] == 'V' && strings.ContainsRune(verbStems, rune(morph[1])) &&
		morph[2] == 'v' && morph[3] == '2' &&
		(morph[4] == 'm' || morph[4] == 'f') && (morph[5] == 's' || morph[5] == 'p')
}

func consecutiveSegments(current, previous string) bool {
	currentParts, currentNumber, currentOK := segmentReference(current)
	previousParts, previousNumber, previousOK := segmentReference(previous)
	if !currentOK || !previousOK || currentNumber-previousNumber != 1 {
		return false
	}
	for i := 0; i < 4; i++ {
		if currentParts[i] != previousParts[i] {
			return false
		}
	}
	return true
}

func segmentReference(ref string) ([]string, int, bool) {
	parts := strings.Split(ref, ".")
	if len(parts) != 5 || parts[0] == "" {
		return nil, 0, false
	}
	var number int
	for _, part := range parts[1:] {
		if part == "" {
			return nil, 0, false
		}
		for _, digit := range part {
			if digit < '0' || digit > '9' {
				return nil, 0, false
			}
		}
		var err error
		number, err = strconv.Atoi(part)
		if err != nil || number <= 0 {
			return nil, 0, false
		}
	}
	return parts, number, true
}
