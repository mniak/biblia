package portuguese

import "github.com/mniak/biblia/tools/biblia/hebrew"

func OmitMarker(marker hebrew.Marker) bool {
	return marker == hebrew.ObjectMarker || marker == hebrew.ParagogicHe
}
