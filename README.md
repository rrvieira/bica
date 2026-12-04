# Bica

Bica is a daily digest of the news, read on one web page with the morning coffee. It doesn't gather anything itself: populators, scripts or LLM agents of your own, send it each day's sections through its API, and it keeps them, with their images and videos, and shows them the way each source does.

## How it works

1. Every morning, each populator sends Bica its section of the day: the sports papers' front pages and news, a newspaper's articles, chosen Reddit posts with some of their comments, tweets, Instagram posts and stories.
2. Bica checks the section, fetches every image and video it shows and keeps them, so that the digests of past days don't lose them when the sources' links expire, as Instagram's and Reddit's do within days.
3. Its web page opens on today's digest, or on the latest one until today's arrives. Each section is laid out as its source lays it out:
   - **Newspapers**: the front pages side by side, shown larger when tapped, and the articles as a front page lists them.
   - **Reddit**: posts with their votes, images, galleries and links, and the comments chosen, threaded as on Reddit.
   - **X**: tweets with their media grids, quoted tweets, link cards and counts.
   - **Instagram**: posts with their carousels, and the row of stories, which play full screen.
4. Past days are a tap away, and kept for as long as set: 90 days unless changed.
5. The archive searches them all, today's included: articles, posts, captions and Reddit's comments, whatever the case and accents (`eleicoes` finds "Eleições"), each word by its start, every one needed, and "words in quotes" as a phrase. The results, newest first, show where the words are, and open the day at the item.

Also:

- **Safe to send again:** a section replaces the one of the same key on that day, so a populator that fails halfway just runs again.
- **Made for agents:** the API is described by its OpenAPI document, `GET /api/openapi.json`, which the server's code and the page's types are generated from, and shown on the page at `/docs`. A section with problems is refused with every one of them, by field.
- **Self-contained:** a single static binary, web page and SQLite database included, in a small distroless image that runs as non-root and checks its own health.

> [!IMPORTANT]
> Neither the web page nor the API has authentication: they are meant for your local network. To read it away from home, connect through a VPN rather than exposing it to the internet.

## Sending sections

```console
curl -X PUT http://<host>:7883/api/digests/today/sections/reddit \
  -H 'Content-Type: application/json' -d @reddit.json
```

The date is `YYYY-MM-DD`, or `today`, which is Bica's (its `TZ`). The key names the section: lowercase letters, digits and dashes. A section is a title, an `order` (lowest first), an optional `summary`, and its items, each of one of these types:

| `type`              | What                           | Shown as                                                                                              |
| ------------------- | ------------------------------ | ----------------------------------------------------------------------------------------------------- |
| `article`           | A news article                 | Kicker, title, summary, image, source, a padlock if for subscribers; its body, in Markdown, on demand |
| `cover`             | A newspaper's front page       | Consecutive covers in a row, larger when tapped                                                       |
| `reddit_post`       | A Reddit post                  | As on Reddit, with the comments chosen as threads                                                     |
| `tweet`             | A post on X                    | As on X: media, quoted tweet, link card, counts                                                       |
| `instagram_post`    | An Instagram post              | As on Instagram, a carousel when it has several media                                                 |
| `instagram_stories` | An Instagram account's stories | Consecutive accounts in the row of stories, played full screen                                        |

For example:

```json
{
  "title": "X",
  "order": 40,
  "items": [
    {
      "type": "tweet",
      "author": { "handle": "someone", "name": "Someone", "avatar": "https://…/avatar.jpg", "verified": true },
      "text": "Rain until Thursday. #weather",
      "media": [{ "url": "https://…/photo.jpg" }],
      "url": "https://x.com/someone/status/1",
      "createdAt": "2026-12-02T06:30:00Z",
      "likes": 1220
    }
  ]
}
```

[`cmd/sample/sections`](cmd/sample/sections) has a section of every kind, and `/docs` (or `GET /api/openapi.json`) every field. The answer is the section as kept, and `warnings` by field for the files that couldn't be fetched, which keep their address. A section with problems is refused with `422` and `problems` by field, e.g. `{"items[3].author.handle": "Required"}`.

Populators written in Go can use the client generated from the contract, `github.com/rrvieira/bica/api` (`api.NewClientWithResponses`), as [`cmd/sample`](cmd/sample) does. For other languages, `openapi.json` generates one with the usual tools.

Images and videos are fetched from their `http(s)://` addresses: JPEG, PNG, GIF, WebP, AVIF, MP4, WebM and QuickTime, up to 500 MB each, as `GET /api/status` tells (`media.maxFileSize`), so that a populator choosing among a video's sizes takes one under it. A file Bica can't fetch itself, one behind a sign-in say, is sent to `POST /api/media` first, its type as `Content-Type`; the `url` it answers with goes in the section.

The rest of the API:

| Request                                     | What                                                                |
| ------------------------------------------- | ------------------------------------------------------------------- |
| `GET /api/digests/{date}`                   | A day's digest: its sections, none before any arrives               |
| `GET /api/digests/{date}/sections/{key}`    | A section                                                           |
| `DELETE /api/digests/{date}/sections/{key}` | Deletes a section                                                   |
| `GET /api/digests`                          | The days kept, latest first, with their sections' titles            |
| `GET /api/search?q=…`                       | The items of the days kept that have some words, newest first       |
| `GET /api/status`                           | Today, the latest day, how many are kept, their media and its limit |
| `GET /api/settings`, `PUT /api/settings`    | How many days are kept                                              |
| `GET /api/openapi.json`                     | The API's description, which `/docs` shows                          |
| `GET /api/health`                           | `ok` while Bica runs                                                |

## Getting started

### Docker Compose

```yaml
services:
  bica:
    image: rrvieir4/bica:latest
    container_name: bica
    restart: unless-stopped
    user: "1000:1000"
    ports:
      - "7883:7883"
    environment:
      - TZ=Europe/Lisbon
    volumes:
      - ./bica:/data
    read_only: true
    cap_drop:
      - ALL
    security_opt:
      - no-new-privileges:true
```

The `./bica` folder must exist and be writable by the `user` set, which owns the database and the media. Then open `http://<host>:7883`, and have the populators send their sections.

### Configuration

The number of days kept is set on the settings page, and kept in the database: 90 by default, today's included, and 0 keeps them all. Older digests are deleted, and the images and videos no digest shows any longer.

Only how Bica runs is set with environment variables:

| Variable        | Default   | What                                                               |
| --------------- | --------- | ------------------------------------------------------------------ |
| `TZ`            | UTC       | The time zone of the days: when today starts.                      |
| `DATABASE_PATH` | `bica.db` | The SQLite database. The image sets `/data/bica.db`.               |
| `MEDIA_PATH`    | `media`   | The folder of the images and videos. The image sets `/data/media`. |
| `LOG_LEVEL`     | `info`    | `debug`, `info`, `warn` or `error`.                                |

## Development

It needs Go and Node. `make` lists the tasks:

```console
make run        # build and run at http://localhost:7883, configured by .env (see .env.example)
make dev        # the same, with a live-reloading UI at http://localhost:5173
make sample     # fill today's digest of the Bica running at :7883 with made-up sections
make generate   # regenerate the code of the contract, api/openapi.json
make check      # that check, the Go tests, go vet, gofmt, golangci-lint, and the UI's type check and lint
make image      # the Docker image, into the local Docker
go test -v -run TestEndToEnd ./cmd/bica    # the whole app against a fake CDN
```

The API is spec-first: [`api/openapi.json`](api/openapi.json) is the contract, and `make generate` makes from it the server's routes and types and a Go client ([oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)), and the page's types ([swagger-typescript-api](https://github.com/acacode/swagger-typescript-api)). The generated files are committed, and `make check` fails when they aren't the contract's. A change to the API starts in `openapi.json`.

## License

[MIT](LICENSE)
