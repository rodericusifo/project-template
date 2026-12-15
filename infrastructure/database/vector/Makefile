SHELL := /bin/bash
PROJECT_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))../../..)
include $(PROJECT_ROOT)/colors.mk

# ENV VARIABLE
AVAILABLE_DATABASE_VECTOR := qdrant

.PHONY: check-vector
check-vector:
	@$(PRINTF_CMD) "$(call log_action,Check App Vector Database ($(NAME) | $(ENV)))"
	@for database_vector in $(DATABASE_VECTOR); do \
		if [[ ! " $(AVAILABLE_DATABASE_VECTOR) " =~ " $${database_vector} " ]]; then \
			$(PRINTF_CMD) "$(RED)ERROR: Vector database [$${database_vector}] is not available. Available Vector databases are: $(AVAILABLE_DATABASE_VECTOR)$(NOCOLOR)"; \
			exit 1; \
		fi; \
	done
	@$(PRINTF_CMD) "$(call log_action_end,All Vector Databases are available)"

.PHONY: run-vector
run-vector: check-vector
	@$(PRINTF_CMD) "$(call log_action,Start App Vector Database ($(NAME) | $(ENV)))"
	@set -e; \
	for database_vector in $(DATABASE_VECTOR); do \
		$(PRINTF_CMD) "$(call log_action,Generate App Vector Database Volumes [$${database_vector}] ($(NAME) | $(ENV)))"; \
		for node in 0 1 2; do \
			docker volume ls --format '{{.Name}}' | grep -Fxq "$(SLUG)_qdrant-$${node}_data_$(ENV)" || docker volume create --name "$(SLUG)_qdrant-$${node}_data_$(ENV)"; \
		done; \
		$(PRINTF_CMD) "$(call log_action,Start App Vector Database [$${database_vector}] ($(NAME) | $(ENV)))"; \
		ENV=$(ENV) SLUG=$(SLUG) docker compose -p $(NAME)_vector --env-file $${database_vector}/env/$(ENV).env -f $${database_vector}/docker-compose.yaml up --build -d; \
		if [ "$${database_vector}" = "qdrant" ]; then \
			ready=0; \
			for attempt in $$(seq 1 60); do \
				if curl -fsS --retry 2 --retry-connrefused --retry-delay 1 http://localhost:6339/healthz >/dev/null 2>&1; then \
					ready=1; \
					break; \
				fi; \
				sleep 1; \
			done; \
			if [ "$${ready}" -ne 1 ]; then \
				$(PRINTF_CMD) "$(RED)ERROR: Qdrant router did not become ready$(NOCOLOR)"; \
				exit 1; \
			fi; \
		fi; \
	done
	@$(PRINTF_CMD) "$(call log_action_end,Vector Databases started successfully)"

.PHONY: stop-vector
stop-vector: check-vector
	@$(PRINTF_CMD) "$(call log_action,Stop App Vector Database ($(NAME) | $(ENV)))"
	@set -e; \
	for database_vector in $(DATABASE_VECTOR); do \
		$(PRINTF_CMD) "$(call log_action,Stop App Vector Database [$${database_vector}] ($(NAME) | $(ENV)))"; \
		ENV=$(ENV) SLUG=$(SLUG) docker compose -p $(NAME)_vector --env-file $${database_vector}/env/$(ENV).env -f $${database_vector}/docker-compose.yaml down; \
	done
	@$(PRINTF_CMD) "$(call log_action_end,Vector Databases stopped successfully)"
