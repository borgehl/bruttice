# Bruttice

Bruttice is an open-source calendar supporting an API for adding scrapers and feeds as events. It's a claude assisted rebuild of a
previous manual calendar I built but tied scrapers too tightly to open source.

## Overview

Bruttice runs four Docker services:

| Service             | Role                               |
| ------------------- | ---------------------------------- |
| `bruttice-backend`  | Go HTTP API                        |
| `bruttice-frontend` | React SPA                          |
| `bruttice-db`       | PostgreSQL                         |
| `bruttice-nginx`    | Reverse proxy (public entry point) |

Nginx exposes `/api/` and `/` to the public. The `/internal/` path — used by scrapers — is blocked at nginx and only reachable from within the Docker network.

## Quick start

### 1. Pull images

Pre-built images are published to the GitHub Container Registry on each GitHub Release. `latest` is the newest release that is not a pre-release; nothing is published for a plain push to `main`.

```
ghcr.io/borgehl/bruttice-backend:latest
ghcr.io/borgehl/bruttice-frontend:latest
```

A third image, `ghcr.io/borgehl/bruttice-demo-seed` (same tags), loads the example venues and events of `make up-demo` through the ingest API and exits. It is only for demos and development, not for production.

Pinning to a release tag is recommended for production:

```
ghcr.io/borgehl/bruttice-backend:v1.2.3
ghcr.io/borgehl/bruttice-frontend:v1.2.3
```

The Go library scrapers build against is versioned with the same number: `go get github.com/borgehl/bruttice/packages/go-pkg@v1.2.3`.

### Releasing

The whole repo has one version. To release, create a GitHub Release with a semver tag:

```bash
scripts/bump-version.sh patch|minor|major   # --dry-run to only show the next version
```

The script takes the latest `vX.Y.Z` tag and adds one to the part you name (patch for a fix, minor for something new, major for a breaking change; while the major is 0, a breaking change is a minor). It must run on an up to date `main`, asks before it acts, and creates the GitHub Release with `gh release create`. You can also create the release by hand with any `vX.Y.Z` tag.

CI then publishes the images tagged `v0.1.0`, `0.1.0` and `0.1`, and tags `packages/go-pkg/v0.1.0` so the Go module resolves at that version. Go caches a version permanently, so never move or delete a `packages/go-pkg/v*` tag: fix a bad release with the next version. The Python package (`packages/py-ingest`) takes the same version from the tag through setuptools-scm, so there is no version to bump by hand. It isn't published to PyPI yet, install it from the tag: `pip install "git+https://github.com/borgehl/bruttice@v0.1.0#subdirectory=packages/py-ingest"`. A release that only fixes Python still bumps everything, the images and the Go module get the new number with no change.

### 2. Configure

Copy the env file and edit it:

```bash
cp .env.example .env
```

Key values to set:

| Variable                                          | Description                                                                                                                                                                                                                              |
| ------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POSTGRES_PASSWORD`                               | Database password                                                                                                                                                                                                                        |
| `HOST`                                            | Public base URL, e.g. `https://events.example.com`                                                                                                                                                                                       |
| `PORT`                                            | Host port nginx binds on                                                                                                                                                                                                                 |
| `FEED_TITLE` / `FEED_DESCRIPTION` / `FEED_AUTHOR` | RSS/Atom/JSON feed metadata                                                                                                                                                                                                              |
| `RESEND_API_KEY`                                  | [Resend](https://resend.com) API key for outbound email: event verification, admin notifications, run reports and the contact form. Leave blank to disable all of them. Needs `site.contact-email` in `config.yaml`. See [Email](#email) |
| `RESEND_WEBHOOK_SECRET`                           | Signing secret of the Resend webhook that delivers received email to the admin inbox. Leave blank to turn receiving off                                                                                                                  |
| `IP_GEOLOCATION_IO_API_KEY`                       | Optional — enables geo lookup for analytics                                                                                                                                                                                              |

Create `apps/backend/config.yaml` from the example:

```bash
cp apps/backend/config.yaml.example apps/backend/config.yaml
```

Key fields:

| Key                  | Description                                                                                                                                                                                                                                                                                                 |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `timezone`           | Server timezone (any tz database name, e.g. `America/Chicago`)                                                                                                                                                                                                                                              |
| `cookie-salt`        | Random secret used to sign session cookies                                                                                                                                                                                                                                                                  |
| `ingest-key`         | Secret shared with scrapers posting events (see [docs/writing-scrapers.md](docs/writing-scrapers.md))                                                                                                                                                                                                       |
| `ingest-trigger-url` | Optional. Endpoint of your scraper service that starts a run, used by the admin dashboard's "run ingestion" button (see [Triggering a run](#triggering-a-run-from-the-admin-dashboard))                                                                                                                     |
| `parser-url`         | Optional. Address of your service that reads events off flyers, used by the admin page "Add from flyer" (see [docs/writing-parsers.md](docs/writing-parsers.md))                                                                                                                                            |
| `admin-accounts`     | `email;password` pairs. Order does not matter. The `ADMIN_ACCOUNTS` environment variable (`email1;pw1,email2;pw2`) replaces this list when set, so passwords need not be in the file; passwords can't contain `,` or `;` there. An existing admin's password is not changed by config                       |
| `site`               | What shows on the pages of your deployment: `name`, `region`, `contact-email` and `description`. All optional, see `GET /api/site`. `contact-email` is the address all mail is sent from and the contact form's messages go to. It is never shown to visitors, and has to be on a domain verified in Resend |
| `pages-dir`          | Optional. Directory of your own pages, as Markdown files (default `/app/pages`). See [docs/custom-pages.md](docs/custom-pages.md)                                                                                                                                                                           |
| `tags`               | Tags seeded into the database on first run                                                                                                                                                                                                                                                                  |
| `age-groups`         | Age restriction tiers (`name` + numeric `value`; 1 = all-ages, 255 = unknown)                                                                                                                                                                                                                               |
| `regions`            | Geographic regions available for events                                                                                                                                                                                                                                                                     |
| `venues`             | Venues seeded on first run — include `"Unlisted (see link)"` to enable that feature                                                                                                                                                                                                                         |

The seed data (`tags`, `age-groups`, `regions`, `venues`) is saved into the database on the first start only. After that the admin dashboard owns it (see [Admin dashboard](#admin-dashboard)), and editing these lists in the config has no effect: the backend logs a reminder at startup. This is so a region or tag an admin retired is not brought back by a restart. A database that was set up before this change gets one last save of the config on its next start.

### 3. Start

Update `docker-compose.yaml` to pull from ghcr.io instead of building locally:

```yaml
services:
  bruttice-backend:
    image: ghcr.io/borgehl/bruttice-backend:latest
    pull_policy: always
    # remove the build: block
    ...

  bruttice-frontend:
    image: ghcr.io/borgehl/bruttice-frontend:latest
    pull_policy: always
    # remove the build: block
    ...
```

Then:

```bash
docker compose up -d
```

The site is available at `http://localhost:${PORT}`.

The frontend image serves the built site with nginx. Give it `SITE_NAME` (and optionally `SITE_DESCRIPTION`) as environment variables to put your site's name in the browser tab title and in link previews. The app takes its name from `site.name` in `config.yaml`, but only once `/api/site` answers. The tab title, link previews (Slack, Discord, search engines) and the first paint of the header read the page as served, before that. With `SITE_NAME` set they show your name straight away, without it they say `Bruttice` until the app loads. Use the same text as `site.name` and `site.description` in `config.yaml`.

For your own icons and web manifest, mount a directory of files at `/usr/share/nginx/branding` in the frontend container: each file replaces the file of the same name in the site (`favicon.ico`, `apple-touch-icon.png`, `site.webmanifest`, ...). See [docs/branding.md](docs/branding.md).

## Development

| Command              | What it does                                                                                                                                                                                                                 |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `make up-demo`       | Builds and starts the stack with example venues and events at http://localhost:8080. Admin: `a@b.c` / `pass`. Uses `demo/env` and `demo/config.yaml`, so your own `.env` and `config.yaml` are not read. Edits under `apps/frontend/src` hot-reload |
| `make up`            | Builds and starts the stack from your own `.env` and `apps/backend/config.yaml`                                                                                                                                              |
| `make down-demo`     | Stops the demo and keeps its data                                                                                                                                                                                            |
| `make clean`         | Removes the containers and database volumes of the demo and of `make up`. Nothing else in Docker is touched                                                                                                                  |
| `make test-backend`  | Go tests for `apps/backend` and `packages/go-pkg`. No database needed                                                                                                                                                        |
| `make test-frontend` | Typecheck and tests for `apps/frontend`                                                                                                                                                                                      |
| `make test`          | Both                                                                                                                                                                                                                         |

The example data is loaded through the ingest API by `packages/go-pkg/examples/demo`, so it also shows what a scraper's payload looks like. It includes a venue whose events wait in the admin moderation queue, and one venue in a second region (`eastern`) so the region picker has something to switch between. Container names are fixed, so stop one stack before starting the other.

## Writing scrapers

Bruttice has no scrapers built in. Anything that can POST JSON to `/internal/ingest` can feed it, in any language, and the admin dashboard's "run ingestion" button can start yours through `ingest-trigger-url`.

See **[docs/writing-scrapers.md](docs/writing-scrapers.md)** for the API, the payload format and what the server does with it. For Go, [`packages/go-pkg/ingest`](packages/go-pkg/ingest) has the payload types and a reference client, and [`packages/go-pkg/examples/scraper`](packages/go-pkg/examples/scraper/main.go) is a complete working scraper to copy. For Python, [`packages/py-ingest`](packages/py-ingest) is a client with no dependencies, and [`examples/scraper.py`](packages/py-ingest/examples/scraper.py) is the same example scraper.

## Email

Email goes through [Resend](https://resend.com). `site.contact-email` is the address the site sends from, and `RESEND_API_KEY` lets it. The site also receives mail, which is how the contact form and replies work:

- A visitor writes through the contact form. The message lands in the **Inbox** tab of the admin dashboard, and the admins who turned on the inbox email in their settings get an email saying so. The visitor's address is never shown anywhere else.
- A conversation can be archived (it is hidden, and comes back if they write again) or **deleted** for good, in any state. With **Show archived** on, **Delete all archived** removes every archived conversation at once; a conversation that got a new message since it was archived is not archived and stays. Both ask for a second click. A late reply to a deleted conversation starts a new one.
- An admin replies from the inbox, or starts a conversation with **New email**. The message is emailed from `contact-email`, as `<admin name> (<site name>)` (just the site name if the admin has not set a name at `/admin/settings`), with a `Reply-To` of `reply-<conversation id>@<your domain>`.
- When the visitor answers, Resend receives it, posts it to `POST /api/webhooks/resend`, and it joins the same conversation. Mail sent to `contact-email` itself starts a new conversation.

To set it up:

1. Pick a subdomain for the site's mail, such as `mail.example.com`, and use an address on it as `contact-email` (`hello@mail.example.com`). Receiving needs an MX record for the domain, and a subdomain keeps your main domain's mail where it is.
2. In Resend, add that domain, add the DNS records it asks for (SPF and DKIM for sending), and turn on **Receiving** for it (the MX record).
3. Add a webhook in Resend for the events `email.received` and `email.delivered` with the URL `https://<your host>/api/webhooks/resend`, and put its signing secret in `RESEND_WEBHOOK_SECRET`. The second shows a "Delivered" time on the emails admins send, in the inbox.

The webhook is verified with that secret, requests older than five minutes are refused, and without the secret the endpoint is not served. Only mail to `contact-email` and to the conversation reply addresses is saved, other addresses on the domain are ignored. Messages are kept and shown as plain text.

## Admin dashboard

Log in at `/admin` with the credentials from `admin-accounts` in `config.yaml`. From there you can approve or reject submitted events, edit event details, and manage the moderation queue. **Add from flyer** keeps an uploaded flyer beside the form while you add its events, and can have them read off it first by a [parser service](docs/writing-parsers.md). The **Inbox** tab has the messages from the contact form and from email, with replies (see [Email](#email)). The **Site lists** page (`/admin/config`) manages regions, tags, age groups and venues: add, rename and delete them, and retire a region. A retired region's events either move to another region, together with the venues that default to it and the old name (a scraper that still sends it lands in the new region), or they are deleted; at least one region has to stay, and a region can't be retired by deleting its events while a venue still defaults to it. Naming a retired region again restores it. Deleting a tag removes it from its events; deleting an age group moves its events to another one. Scraped venues are kept up to date by their scraper and can't be edited, and a venue with events can't be deleted. Each admin can set their own name at `/admin/settings`; it is shown to the other admins, for example on replies in the inbox, and falls back to the email. There each admin also chooses which emails they get: new events awaiting approval (an hourly note), system errors (the report of an ingest run's errors, and database errors) and new inbox messages. Nothing is sent to an admin who has not turned it on, and a mail nobody chose is not sent (a log line says so).

## Event tags and flags

Event descriptions can embed structured flags. The helpers in `packages/go-pkg/platform/util` (`ParseTagsFromStr`, `ParseLocationFromStr`, `ParseAge`, `ParseURL`, `ParseFlyer`) read them, so a scraper turns them into tags, a region, an age group, a link and a flyer:

| Flag syntax                                  | Effect                                             |
| -------------------------------------------- | -------------------------------------------------- |
| `bruttice-tags:rock:live-music`              | Attaches tags `rock` and `live-music` to the event |
| `bruttice-loc:downtown`                      | Sets the event's region                            |
| `bruttice-ages:18+`                          | Sets the age restriction                           |
| `bruttice-url:https://example.com/show`      | Sets the event's link                              |
| `bruttice-flyer:https://example.com/art.jpg` | Sets the event's flyer, a direct link to an image  |

These are useful when scraping venues whose event pages embed this metadata in the description field.

## Feeds

The upcoming events are also available as a public feed, with no sign-in, at `/api/feeds`. It is RSS by default; add `?feedType=atom` or `?feedType=json` for the others. Each event is one item, linking to the event, and the feed takes the same filters as the calendar. The feed's title, description and author are set by `FEED_TITLE`, `FEED_DESCRIPTION` and `FEED_AUTHOR` in the backend's environment (`.env` here, or the deployment's config).
