
# ----- make build-up/up/down/ps/migrate/ with .env.local file -----

# docker compose up --build("app" and "db" container except "db-migrator")
build-up:
	docker compose --env-file .env.local up --build

# docker compose up("app" and "db" container)
up:
	docker compose --env-file .env.local up

# docker compose down
down:
	docker compose --env-file .env.local down

# docker compose ps
ps:
	docker compose --env-file .env.local ps

# docker compose --env-file .env.local run --rm --build db-migrator --mode up
build-migrate: .check-mode
	docker compose --env-file .env.local run --rm --build db-migrator --mode ${MIGRATE_MODE}

# docker compose --env-file .env.local run --rm db-migrator --mode up
migrate: .check-mode
	docker compose --env-file .env.local run --rm db-migrator --mode ${MIGRATE_MODE}

db-login:
	docker compose --env-file .env.local exec db psql -U postgres -d userdb

# ----- migrate create -----

new: .check-file-name
	migrate create -ext sql -dir ops/db-migrator/migrations/ ${FILE_NAME}

# ----- make seeds -----

seeds:
	docker compose --env-file .env.local exec db psql -U postgres -d userdb -f /db/seeds/users.sql

.PHONY: build-up up down ps new build-migrate migrate seeds db-login

.check-file-name:
	@if [ -z "$(FILE_NAME)" ]; then \
		echo "FILE_NAME is required"; \
		exit 1; \
	fi

.check-mode:
	@if [ -z "$(MIGRATE_MODE)" ]; then \
		echo "MIGRATE_MODE is required(up/down/state)"; \
		exit 1; \
	fi