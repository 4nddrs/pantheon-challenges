# Contributor tooling for pantheon-challenges.
# The tool itself lives in scripts/pch and is a separate Go module.

PCH_DIR      := scripts/pch
CATALOG_VER  ?= 0.1.0

.PHONY: help validate test catalog fmt clean

help:
	@echo "make validate   Validate every challenge against the specification"
	@echo "make test       Run the tooling tests (includes a whole-repository check)"
	@echo "make catalog    Rebuild packages into dist/ and regenerate catalog.json"
	@echo "make fmt        Format the tooling"
	@echo "make clean      Remove generated distribution artifacts"

validate:
	cd $(PCH_DIR) && go run . validate -root ../..

test:
	cd $(PCH_DIR) && go test ./...

catalog:
	cd $(PCH_DIR) && go run . catalog -root ../.. \
		-out ../../dist/catalog.json \
		-packages ../../dist \
		-catalog-version $(CATALOG_VER)
	cp dist/catalog.json catalog.json

fmt:
	cd $(PCH_DIR) && gofmt -w .

clean:
	rm -rf dist

# Reproducible generation: fix the timestamp and compare two runs byte for byte.
.PHONY: catalog-reproducible
catalog-reproducible:
	cd $(PCH_DIR) && SOURCE_DATE_EPOCH=1795737600 go run . catalog -root ../.. \
		-out ../../dist/a/catalog.json -packages ../../dist/a -catalog-version $(CATALOG_VER)
	cd $(PCH_DIR) && SOURCE_DATE_EPOCH=1795737600 go run . catalog -root ../.. \
		-out ../../dist/b/catalog.json -packages ../../dist/b -catalog-version $(CATALOG_VER)
	@cmp dist/a/catalog.json dist/b/catalog.json && echo "catalog is deterministic"
