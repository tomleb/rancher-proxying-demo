EXAMPLE_DIRS := $(sort $(patsubst %/,%,$(dir $(wildcard cmd/example*/main.go))))
EXAMPLE_TARGETS := $(foreach d,$(EXAMPLE_DIRS),$(firstword $(subst -, ,$(notdir $(d)))))

.PHONY: help list

.DEFAULT_GOAL := help

help:
	@echo "Run an example with: make exampleN"
	@echo "Available examples:"
	@for t in $(EXAMPLE_TARGETS); do echo "  $$t"; done

list: help

example%:
	@dir="$(firstword $(wildcard cmd/$@-*/))"; \
	if [ -z "$$dir" ]; then \
		echo "No directory found for target '$@' (expected cmd/$@-<name>/)." >&2; \
		exit 1; \
	fi; \
	go run ./$$dir
