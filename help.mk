.PHONY: help
help:
	@echo
	@echo Usage: yhp [args...]
	@echo
	$(eval doc_expanded := $(shell grep -E -h '^(.PHONY:|# TARGETDOC:) .* #' $(MAKEFILE_LIST) \
		| sed -E -n 's/(\.PHONY|# TARGETDOC): (.*) # (.*)/\\033[36m\2\\033[m:  \3\\n/'p | column -c2 -t -s :))
	@printf ' $(doc_expanded)'

