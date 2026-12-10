define docker_compose
    docker compose -f projects/demo-wordpress/docker-compose.yml --project-directory . $(1)
endef

define status
	go run ./cmd/status $(1) projects/demo-wordpress/status.yml 
endef

ifdef services
  SERVICES=$(services)
else
  SERVICES=
endif 

bold := $(shell tput bold)
green := $(shell tput setaf 2)
reset := $(shell tput sgr0)

.PHONY: start [services=] # Start services
start:
	@$(call docker_compose,up -d $(SERVICES))
	@echo
	@$(call status,-exit)

.PHONY: watch [services=] # Watch services
watch:
	@$(call docker_compose,watch $(SERVICES))

.PHONY: watchi [services=] # Watch services interactively
watchi:
	@$(call docker_compose,up --watch $(SERVICES))

.PHONY: starti [services=] # Start interactively
starti:
	@$(call docker_compose,up $(SERVICES))

.PHONY: status # Get local network status
status:
	@$(call status)

.PHONY: logs [services=] # Follow service logs
logs:
	@$(call docker_compose,logs -f $(SERVICES))

.PHONY: restart # Restart services
restart: stop start
	@$(call docker_compose,restart $(SERVICES))

.PHONY: stop # Stop all running all services
stop:
	@$(call docker_compose,down)

.PHONY: pull-images # Pull all docker images
pull-images:
	@$(call docker_compose,pull)

.PHONY: rebuild [services=] # Rebuild docker compose images
rebuild:
	$(call docker_compose, build $(SERVICES))
