T ?= pt-literal
BOOK ?= RUT
SOURCE ?= Ruth.xml

GO_FILES := $(shell find tools -name '*.go')
BIBLIA := tools/biblia
TOKENS := intermediate/1-tokens/$(BOOK).tsv
GLOSSARY := translations/$(T)/glossary.tsv
GLOSSED := intermediate/2-glossed/$(T)/$(BOOK).tsv
OUTPUT := output/$(T)/$(BOOK).txt

.PHONY: all glossary test clean

all: $(OUTPUT)

$(BIBLIA): $(GO_FILES) tools/go.mod tools/go.sum
	go -C tools build -o biblia ./cmd

$(TOKENS): assets/morphhb/$(SOURCE) $(BIBLIA)
	$(BIBLIA) import $(BOOK)

glossary: $(TOKENS)
	$(BIBLIA) glossary -t $(T)

$(GLOSSED): $(TOKENS) $(GLOSSARY) $(BIBLIA)
	$(BIBLIA) gloss -t $(T) $(BOOK)

$(OUTPUT): $(GLOSSED) $(BIBLIA)
	$(BIBLIA) render -t $(T) $(BOOK)

test:
	go -C tools test ./pkg/morphhb/ ./pkg/pipeline/

clean:
	rm -rf intermediate $(BIBLIA)
