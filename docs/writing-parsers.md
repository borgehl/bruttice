# Writing a parser service

A parser service reads the events off a flyer. With one configured, the admin page **Add from flyer** offers its parsers under **Read with**. Each event it reads fills the add event form, and an admin checks it and adds it, or skips it. The service saves nothing and never posts events itself.

It can be written in any language, and can be the same service as your scrapers. For Go, [`packages/go-pkg/parser`](../packages/go-pkg/parser) has the types, and [`packages/go-pkg/examples/parser`](../packages/go-pkg/examples/parser/main.go) is a complete service to copy. It answers one event titled "Base Parser" for any picture, and `make up-demo` runs it.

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

The request holds the image as base64. It is the JPEG the admin's browser made from their file, at most 1600 pixels on its longest side and 700 KB.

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
