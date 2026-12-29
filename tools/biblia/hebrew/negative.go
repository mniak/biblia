package hebrew

import (
	"strconv"
	"strings"
)

func NegativeJussive(current, negative SourceSegment, beforeNegative *SourceSegment, negativePause bool) bool {
	if current.Lang != "H" || negative.Lang != "H" || negative.Lemma != "408" || negative.Morph != "Tn" || negativePause {
		return false
	}
	morph := current.Morph
	if len(morph) != 6 || morph[0] != 'V' || !strings.ContainsRune(verbStems, rune(morph[1])) || morph[2] != 'j' ||
		(morph[3] != '2' && morph[3] != '3') || (morph[4] != 'm' && morph[4] != 'f') || (morph[5] != 's' && morph[5] != 'p') {
		return false
	}
	currentParts, currentSegment, currentOK := segmentReference(current.Ref)
	negativeParts, negativeSegment, negativeOK := segmentReference(negative.Ref)
	if !currentOK || !negativeOK || currentSegment != 1 || negativeSegment != 1 {
		return false
	}
	for i := 0; i < 3; i++ {
		if currentParts[i] != negativeParts[i] {
			return false
		}
	}
	currentWord, _ := strconv.Atoi(currentParts[3])
	negativeWord, _ := strconv.Atoi(negativeParts[3])
	if currentWord-negativeWord != 1 {
		return false
	}
	if beforeNegative != nil {
		beforeParts, _, ok := segmentReference(beforeNegative.Ref)
		if !ok || strings.Join(beforeParts[:4], ".") == strings.Join(negativeParts[:4], ".") {
			return false
		}
	}
	return true
}
