package bible

type Transliterator interface {
	TransliterateWord(word string) string
}

// ChunkTransliterator reads a word split in segments and spells only the segments from "from" up to "to",
// so that the sound of each one still depends on the whole word.
type ChunkTransliterator interface {
	TransliterateChunk(segments []string, from, to int) string
}
