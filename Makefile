OUTPUT_DIR := gen/output
PUBLICATION_DIR ?= ../biblia_ptbr

.PHONY: build publish

build:
	go run ./tools/biblia build

publish: build
	mkdir -p "$(PUBLICATION_DIR)/plaintext" "$(PUBLICATION_DIR)/usfm"
	cp "$(OUTPUT_DIR)"/plaintext/* "$(PUBLICATION_DIR)/plaintext/"
	cp "$(OUTPUT_DIR)"/usfm/* "$(PUBLICATION_DIR)/usfm/"
