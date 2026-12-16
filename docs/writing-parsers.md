# Writing a parser service

A parser service reads the events off a flyer. With one configured, the admin page **Add from flyer** offers its parsers under **Read with**. Each event it reads fills the add event form, and an admin checks it and adds it, or skips it. The service saves nothing and never posts events itself.

It can be written in any language, and can be the same service as your scrapers. For Go, [`packages/go-pkg/parser`](../packages/go-pkg/parser) has the types.

Bruttice has no real parsers built in. A parser is code for your own venues' flyers, so it lives with the service you run, such as in your deployment's repository, and adding one needs no change to Bruttice.

## The demo's Base Parser

`make up-demo` runs an example service, so the flyer page can be tried without writing one. To see it, sign in at `/admin`, open **Add from flyer**, pick **Base Parser** under **Read with** and choose any image. It reads nothing from the picture: every image gives one event titled "Base Parser", with the rest of the form left for you to fill in. An event you submit is saved in the demo's database like any other.

| File | What it does |
|---|---|
| [`packages/go-pkg/examples/parser/main.go`](../packages/go-pkg/examples/parser/main.go) | The service. `parse()` is where a real one reads the picture |
| [`demo/parser.Dockerfile`](../demo/parser.Dockerfile) | Builds it |
| [`demo/docker-compose.yaml`](../demo/docker-compose.yaml) | Runs it as `demo-parser` |
| [`demo/config.yaml`](../demo/config.yaml) | Points `parser-url` at it |

It is only for the demo: the published images don't run it.

## Adding a parser

To start a service of your own, copy `packages/go-pkg/examples/parser` into your project and replace `parse()`. The example offers a single parser. To offer several, such as one for each venue's flyer, list each in `GET /parsers` with its own `id`, and choose the code to run by the `id` in `POST /parsers/{id}`. Then run the service where the backend can reach it, and set `parser-url` as below.

## Setup

Set the service's address in `config.yaml`, without a trailing path such as `/parsers`:

```yaml
parser-url: "http://scrapers:8081"
```

The server calls it with `Authorization: Bearer <ingest-key>`. Refuse anything else with `401`.

## API

### `GET <parser-url>/parsers`

The kinds of flyer the service can read:

```json
{ "parsers": [{ "id": "example-hall", "name": "Example Hall weekly schedule" }] }
```

`id` is lowercase letters, digits and `-`.

### `POST <parser-url>/parsers/{id}`

The request holds the image as base64, at most 700 KB. A JPEG or PNG within that size is sent as the admin chose it, since re-compressing it loses detail that reading depends on. Anything else is first redrawn by the browser as a JPEG of at most 1600 pixels on its longest side. A file sent as chosen keeps its metadata, so a photo may need turning by its EXIF orientation.

```json
{ "image": "/9j/4AAQ..." }
```

Answer `200` with what was read:

```json
{
  "events": [
    {
      "title": "The Example Band",
      "link": "https://example.com/shows",
      "venue": "The Example Venue",
      "region": "central",
      "age": "21+",
      "start_at": "2030-01-10T19:00:00-06:00",
      "doors_at": "2030-01-10T18:00:00-06:00",
      "cover_cost": "$10",
      "tags": ["music"],
      "notes": ["the time is approximate"]
    }
  ],
  "problems": ["Thu 1/11: could not read a line"]
}
```

- An event has the fields of an [ingest event](writing-scrapers.md), plus `notes`: what the admin should check. The form uses `title`, `link`, `venue`, `region`, `age`, `start_at`, `doors_at`, `cover_cost` and `tags`, and ignores the rest.
- Leave out what the flyer doesn't say. The form keeps its default for a missing `link`, `venue`, `region` or `age`.
- `venue`, `region`, `age` and `tags` are matched to the site's names, ignoring case. An unknown venue, region or age is left for the admin to choose, an unknown tag is dropped. A venue has to be one people add events to, not one fed by scrapers.
- `problems` are things that were read but could not be turned into events.

Answer `422` for a picture that can't be read, or `404` for an unknown parser, with a message for the admin:

```json
{ "error": "no events found, is this an Example Hall schedule?" }
```

The server waits 45 seconds for an answer.
