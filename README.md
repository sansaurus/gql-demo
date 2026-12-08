# Angular + Go + GraphQL + PostgreSQL

The Angular app submits a GraphQL mutation to the Go backend. The backend uses
GORM to save people to PostgreSQL and automatically creates the `people` table
on startup.

## 1. Start PostgreSQL

Copy `.env.example` to `.env` and set a local database password:

```sh
cp .env.example .env
```

Start the database with Docker Compose:

```sh
docker compose up -d
```

Open pgAdmin at `http://localhost:5050` and sign in with
`PGADMIN_DEFAULT_EMAIL` and `PGADMIN_DEFAULT_PASSWORD` from `.env`. Register a
server using host `postgres`, port `5432`, database `gql_demo`, and the
`POSTGRES_USER` / `POSTGRES_PASSWORD` values from `.env`.

## 2. Start the Go backend

In a new terminal from the project root:

```sh
cd backend
set -a
. ../.env
set +a
export DATABASE_URL="host=localhost user=$POSTGRES_USER password=$POSTGRES_PASSWORD dbname=$POSTGRES_DB port=5432 sslmode=disable"
go run .
```

The GraphQL endpoint is `http://localhost:8090/graphql`. The backend connects to
PostgreSQL and runs GORM auto-migrations at startup. Database connection or
migration errors stop the server with a clear message.

## 3. Start the Angular app

In another terminal:

```sh
cd frontend
npm install
npm start
```

Open `http://localhost:4300`, fill in the form, and submit. The `createPerson`
GraphQL mutation inserts the record into PostgreSQL; the `people` query reads
saved records back from the database. Use the **Delete** button beside a person
to remove that record after confirming. Data remains after restarting the Go
backend or PostgreSQL container.

## Test the GraphQL endpoint

```sh
curl -X POST http://localhost:8090/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"{ people { id name phone address email createdAt } }"}'
```

Stop PostgreSQL with `docker compose down`. The named volume preserves data;
to intentionally remove the local database and its data, use
`docker compose down -v`.
