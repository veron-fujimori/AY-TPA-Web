# AY

AY is a web app for posting discussion threads, joining communities, and chatting in real time. You can reply to posts, bookmark threads to revisit, or find new discussions in Explore. Community moderators can manage members, and administrators have a separate dashboard.

## Run locally

Install Docker with Compose and Node.js with npm. The default setup uses port `80` for the frontend, `8000` for the HTTP API, `8080` for WebSocket chat, and `5432` for PostgreSQL.

Use a disposable local database for this project. Several services drop and recreate their tables on startup. Copy [`.env.example`](.env.example) to `.env` and fill in `POSTGRES_PASSWORD`, `AY_DB_PASSWORD`, and `JWT_SECRET` with separate random values. Compose reads `.env` automatically.

From the repository root, start PostgreSQL and open a SQL session.

```sh
docker compose up -d --wait postgres
docker compose exec postgres psql -U postgres -d postgres
```

For a fresh database volume, create the role and the four databases. At the password prompt, enter the value of `AY_DB_PASSWORD`.

```sql
CREATE ROLE ay_user LOGIN;
\password ay_user
CREATE DATABASE ay_user_db OWNER ay_user;
CREATE DATABASE ay_thread_db OWNER ay_user;
CREATE DATABASE ay_chat_db OWNER ay_user;
CREATE DATABASE ay_community_db OWNER ay_user;
\q
```

Start the backend, then launch the frontend with Vite.

```sh
docker compose up -d --build
cd frontend
npm ci
npm run dev -- --strictPort
```

Open [localhost](http://localhost) and confirm Vite is serving on port `80`. If you move it to another port, update the gateway's allowed origin and the OAuth and email redirect URLs in the Compose file. Set the optional OAuth and SMTP values in the root `.env` to try those flows. Premium verification also needs `NIK_ENCRYPTION_KEY`.

For uploads, copy [`frontend/.env.example`](frontend/.env.example) to `frontend/.env.local` before starting Vite and fill in the URL and publishable key for your development Supabase project.

Set `AY_DEMO_PASSWORD` before starting Compose if you want the local demo accounts, including demo administrators. Leave it blank to skip account seeding.

From `frontend/`, run `npm run build` to build the UI. The separate `npm run check` command currently reports Svelte and TypeScript errors.

## How it fits together

| Directory | What lives there |
| --- | --- |
| [`frontend/`](frontend/) | Svelte and TypeScript UI for threads, communities, profiles, and chat |
| [`api-gateway/`](api-gateway/) | Go HTTP API that forwards requests to the Go services over gRPC |
| [`services/`](services/) | User, thread, chat, and community services backed by PostgreSQL. Chat also exposes a WebSocket endpoint. |
| [`flask/`](flask/) | Python service that runs the saved Keras model for face verification |
| [`Diagram/`](Diagram/) | Visual Paradigm project for the system design |

The Compose stack also runs Redis for the backend services that use it.
