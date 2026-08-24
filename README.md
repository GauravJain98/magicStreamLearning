# Magic Streaming Learning

following a [tutorial](https://www.youtube.com/watch?v=jBf7of9JTV8) to learn react and work on golang in a full stack app with mongo

## Backend

### Setup Database

docker compose up -d

cd server/magicstreamserver
go run ./cmd/seed

### Run backend

cd server/magicstreamserver
go run .

Things Done in this

- middleware connection
- authentication jwt
- setup sub routers
- error handles for errors in utils

### Run frontend

cd client/magicstreamserver
npm run dev


