# skiwatch

A page that tells a group of friends which ski resort is worth the trip. A
Claude scheduled task reads the resorts' news, forecasts and road reports twice
a day and posts a structured report to this service. The service checks and
stores the report, shows the latest one on the watch's page, and emails the
subscribers when something changed.

The design and its parts are in the
[Plan for v1](docs/plans/skiwatch-v1-friends-see-where-to-ski.md).

## Run it on your machine

Go (the version in `go.mod`) and Docker are needed.

```sh
scripts/db.sh up        # an empty PostgreSQL on 127.0.0.1:55433
scripts/db.sh migrate   # apply the migrations
scripts/db.sh serve     # the service on http://localhost:8080
scripts/db.sh check     # everything CI checks, from an empty database
```

## How it ships

A merge to `main` runs the checks, pushes the image `stevetosak/skiwatch` to
Docker Hub and opens a pull request on
[the infrastructure repository](https://github.com/stevetosak/hetzner-cloud-infra)
that sets the new tag; the cluster rolls when that one is merged. The image
serves on port 8080 and needs `DATABASE_URL`. The same image applies the
migrations with the argument `migrate`, which runs before the service starts.
