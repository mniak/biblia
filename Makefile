T ?= pt-exemplo
BOOK ?= RUT
SOURCE ?= Ruth.xml

GO_FILES := $(shell find cmd pkg internal -name '*.go')
BIBLIA := build/biblia
TOKENS := build/1-tokens/$(BOOK).tsv
GLOSSARY := translations/$(T)/glossary.tsv
GLOSSED := build/2-glossed/$(T)/$(BOOK).tsv
OUTPUT := output/$(T)/$(BOOK).txt

.PHONY: all glossary test clean

all: $(OUTPUT)

$(BIBLIA): $(GO_FILES) go.mod go.sum
	go build -o $@ ./cmd

$(TOKENS): third_party/morphhb/$(SOURCE) $(BIBLIA)
	$(BIBLIA) import $(BOOK)

glossary: $(TOKENS)
	$(BIBLIA) glossary -t $(T)

$(GLOSSED): $(TOKENS) $(GLOSSARY) $(BIBLIA)
	$(BIBLIA) gloss -t $(T) $(BOOK)

$(OUTPUT): $(GLOSSED) $(BIBLIA)
	$(BIBLIA) render -t $(T) $(BOOK)

test:
	go test ./pkg/morphhb/ ./pkg/pipeline/

clean:
	rm -rf build
