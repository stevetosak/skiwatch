#!/usr/bin/env bash
# Local and CI database for skiwatch, on the same image as the live cluster.
#
#   scripts/db.sh up       start an empty PostgreSQL and create the app's role
#   scripts/db.sh migrate  apply the migrations
#   scripts/db.sh gen      regenerate the jet code from the migrated database
#                          and the Go code of the templates
#   scripts/db.sh serve    run the service against it
#   scripts/db.sh psql     open psql as the app's role
#   scripts/db.sh down     stop and remove the database
#   scripts/db.sh check    format, migrate from empty, gen, vet and test, and
#                          fail if the committed generated code differs
#
# check uses a database of its own, so it never touches the one from `up`.
# The app's role owns its database but is not a superuser, as on the cluster.
set -euo pipefail

IMAGE="ghcr.io/cloudnative-pg/postgresql:18.6-system-trixie@sha256:48a0038fdd9672d12853d5300666b2592f97f9d34a993ea42e3ecb5a9a5e43e3"
CONTAINER=skiwatch-db
PORT=55433
ROLE=skiwatch
DATABASE=skiwatch
GEN_DIR=db/gen
VIEWS_DIR=internal/views

if [ "${1:-}" = check ]; then
	CONTAINER=skiwatch-check
	PORT=55434
fi

cd "$(dirname "$0")/.."

export DATABASE_URL="postgres://${ROLE}@127.0.0.1:${PORT}/${DATABASE}?sslmode=disable"

as_superuser() {
	docker exec -i "$CONTAINER" psql -X -q -v ON_ERROR_STOP=1 -U postgres "$@"
}

up() {
	if docker container inspect "$CONTAINER" >/dev/null 2>&1; then
		echo "db: $CONTAINER runs already; 'scripts/db.sh down' removes it" >&2
		exit 1
	fi
	# The image has no entrypoint and runs as uid 26; the cluster uses
	# locale C, so the local database does too. The port is published on
	# the loopback address only, so trusting every host is local only.
	docker run -d --rm --name "$CONTAINER" -p "127.0.0.1:${PORT}:5432" "$IMAGE" \
		sh -c 'initdb -D /tmp/pgdata --locale=C --encoding=UTF8 -A trust -U postgres >/dev/null \
			&& echo "host all all all trust" >>/tmp/pgdata/pg_hba.conf \
			&& exec postgres -D /tmp/pgdata -c listen_addresses=*' >/dev/null
	for _ in $(seq 1 120); do
		if docker exec "$CONTAINER" pg_isready -q -U postgres 2>/dev/null; then
			as_superuser <<-SQL
				CREATE ROLE ${ROLE} LOGIN;
				CREATE DATABASE ${DATABASE} OWNER ${ROLE};
			SQL
			echo "db: up at ${DATABASE_URL}"
			return
		fi
		sleep 0.25
	done
	echo "db: PostgreSQL did not become ready" >&2
	docker logs "$CONTAINER" >&2 || true
	exit 1
}

down() {
	docker rm -f "$CONTAINER" >/dev/null 2>&1 || true
}

migrate() {
	go run ./cmd/skiwatch migrate
}

gen() {
	rm -rf "$GEN_DIR"
	go run ./cmd/dbgen -out "$GEN_DIR"
	go tool templ generate -path "$VIEWS_DIR" >/dev/null
}

check() {
	local unformatted
	unformatted="$(gofmt -l cmd db internal)"
	if [ -n "$unformatted" ]; then
		echo "db: gofmt has changes for:" "$unformatted" >&2
		exit 1
	fi
	down
	trap down EXIT
	up
	migrate
	gen
	go vet ./...
	go test -count=1 ./...
	if [ -n "$(git status --porcelain -- "$GEN_DIR" "$VIEWS_DIR")" ]; then
		echo "db: the committed generated code differs from its sources (jet: the schema; templ: the .templ files):" >&2
		git status --porcelain -- "$GEN_DIR" "$VIEWS_DIR" >&2
		exit 1
	fi
	echo "db: check passed"
}

case "${1:-}" in
up) up ;;
down) down ;;
migrate) migrate ;;
gen) gen ;;
serve) go run ./cmd/skiwatch serve ;;
check) check ;;
psql) docker exec -it "$CONTAINER" psql -X -U "$ROLE" -d "$DATABASE" ;;
*)
	sed -n '2,16p' "$0" >&2
	exit 2
	;;
esac
