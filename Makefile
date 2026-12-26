T ?= pt-literal
BOOK ?= RUT
SOURCE ?= Ruth.xml

GO_FILES := $(shell find tools -name '*.go')
BIBLIA := tools/biblia
TOKENS := intermediate/1-tokens/$(BOOK).tsv
GLOSSARY := translations/$(T)/glossary.tsv
GLOSSED := intermediate/2-glossed/$(T)/$(BOOK).tsv
OUTPUT := output/$(T)/$(BOOK).txt
SOURCE_FILE := assets/morphhb/wlc/$(SOURCE)
SUBMODULES := $(addsuffix /.git,$(shell git config -f .gitmodules --get-regexp path | cut -d" " -f2))

.PHONY: all glossary test clean

all: $(SUBMODULES) $(OUTPUT)

$(SUBMODULES):
	git submodule update --init --depth 1 $(@D)

$(BIBLIA): $(GO_FILES) tools/go.mod tools/go.sum
	go -C tools build -o biblia ./cmd

$(SOURCE_FILE): | $(SUBMODULES)

$(TOKENS): $(SOURCE_FILE) $(BIBLIA)
	$(BIBLIA) import $(BOOK)

glossary: $(SUBMODULES) $(TOKENS)
	$(BIBLIA) glossary -t $(T)

$(GLOSSED): $(TOKENS) $(GLOSSARY) $(BIBLIA)
	$(BIBLIA) gloss -t $(T) $(BOOK)

$(OUTPUT): $(GLOSSED) $(BIBLIA)
	$(BIBLIA) render -t $(T) $(BOOK)

test: $(SUBMODULES)
	go -C tools test ./pkg/morphhb/ ./pkg/pipeline/

clean:
	rm -rf intermediate $(BIBLIA)
