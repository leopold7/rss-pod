## What this fork adds

Compared with the upstream project, this fork adds the following features:

- **Subscriptions**: you can now subscribe to someone else's rss-pod deployment
- **Dark mode**: light, dark, and follow-system themes
- **Swipe navigation**: swipe to switch between categories
- **Category view**: the page can be browsed grouped by category
- **Poll-only (manual download) mode**: poll articles first and show them on the
  page, then pick the ones to download and push through the rest of the pipeline.
  The upside is that you can follow a large number of feeds and decide for
  yourself which article you want to listen to
- **Listen later**: long-press an episode to add it to "Listen later", which is
  shown as its own category, can be removed automatically after playing, and can
  be cleared in one step
- **Bookmarks**: long-press an episode to bookmark it, kept as a second local
  category beside "Listen later" and marked with a star in the list; they open
  in a window of their own whose rows keep the usual row menu, including a link
  to the original article, and a bookmarked episode is cached and held even when
  the cache is swept or cleared
- **Dim listened episodes**: already-listened episodes can be dimmed by title to
  mark them as heard
- **Local cache**: automatically preload the next episode; episodes saved for later
  can be cached on the device too, with the missing ones fetched when the page is
  opened and a green tick shown beside the feed or date of what is held locally
- **Default category**: open the page directly in a specific category
- **First category**: choose whether the shared first category lists every feed,
  the episodes saved for later, or the bookmarked ones
- **Player**: marquee title, plus a collapsible drawer
- **Article filter**: whitelist or blacklist the articles of a source by title
  regular expression or body length
- **Topic research**: optionally run DeepSeek web search after content resolution
  and enrich the script prompt with a sourced topic summary
- **CLI**: additional delete and retry commands
- **Android app**: the player packaged as an APK, with a notification and lock
  screen transport that keeps playing with the screen off


## Docker Pull

```shell
docker pull ghcr.io/leopold7/rss-pod:latest
```

---

<div align="center">
  <img src="web/icons/apple-touch-icon.png" width="112" alt="rss-pod logo">
  <h1>rss-pod</h1>
  <p><strong>Turn what you do not have time to read into podcasts for the road.</strong></p>
  <p>
    <a href="README.zh-CN.md">简体中文</a>
    ·
    <a href="#quick-start">Quick start</a>
    ·
    <a href="#container-images">Container images</a>
    ·
    <a href="#android-app">Android app</a>
  </p>
  <p>
    <a href="https://github.com/synrise25/rss-pod/actions/workflows/ci.yml"><img src="https://github.com/synrise25/rss-pod/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
    <a href="https://github.com/synrise25/rss-pod/pkgs/container/rss-pod"><img src="https://img.shields.io/badge/container-ghcr.io-2496ED?logo=docker&logoColor=white" alt="GHCR container"></a>
    <a href="https://github.com/leopold7/rss-pod/releases/latest"><img src="https://img.shields.io/badge/Android-APK-3DDC84?logo=android&logoColor=white" alt="Android APK"></a>
    <img src="https://img.shields.io/badge/Go-1.26.2-00ADD8?logo=go&logoColor=white" alt="Go 1.26.2">
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-22c55e" alt="MIT license"></a>
  </p>
</div>

Information keeps piling up while the time to read keeps shrinking. rss-pod
turns the RSS feeds you care about into natural multi-speaker podcasts, making
your commute, drive, or walk an effortless way to stay informed.

No screen, no endless backlog—put on your headphones and let the road bring you
up to speed.

![rss-pod web player in English](docs/assets/player-en.png)

rss-pod is a Go application that turns RSS items into conversational podcast
episodes. It resolves source content, asks an OpenAI-compatible LLM for a
structured multi-speaker script, synthesizes audio with Edge TTS or Azure
Speech, publishes media to S3-compatible storage, and exposes both podcast
feeds and a lightweight web player.

The complete workflow is durable: business state and background jobs live in
PostgreSQL with River, so interrupted episodes can resume from completed stages
instead of starting over.

> [!NOTE]
> rss-pod is an early-stage self-hosted project. Configuration and migrations
> are explicit, and the default example keeps every feed disabled.

## Inspiration

rss-pod was inspired by [Zenfeed](https://github.com/glidea/zenfeed), a
powerful and feature-rich RSS + AI project. I wanted a smaller,
operations-focused system shaped around my own self-hosted podcast workflow:
some of Zenfeed's broader capabilities were outside my needs, while jobs orchestration and the listening experience called for a different 
set of choices. That narrower focus led to rss-pod.

## Highlights

- RSS, derived RSS, Jina-backed, and Crawl4AI-backed content expansion
- OpenAI-compatible LLM providers with ordered fallback
- Reusable two-speaker dialogue profiles and strict script validation
- Edge TTS, Azure Speech, and Azure MultiTalker support
- Durable PostgreSQL + River job orchestration with retries and resumability
- S3/MinIO storage for source material, intermediate artifacts, and media
- Read-only public player separated from the loopback-only management API
- One static Go binary and one multi-platform container image

## How it works

```mermaid
flowchart LR
    RSS[RSS feeds] --> Source[source]
    Source --> Content[content]
    Content --> LLM[LLM script]
    LLM --> TTS[TTS segments]
    TTS --> Media[media publish]
    Media --> Player[web player]
    Media --> Feed[podcast RSS]

    DB[(PostgreSQL + River)] --- Source
    DB --- Content
    DB --- LLM
    DB --- TTS
    DB --- Media
    S3[(S3 / MinIO)] --- Content
    S3 --- TTS
    S3 --- Media
```

## Quick start

### Prerequisites

- Go 1.26.2 or a compatible newer toolchain
- PostgreSQL
- S3-compatible object storage such as MinIO
- At least one OpenAI-compatible LLM endpoint
- Edge TTS and/or Azure Speech

Need an OpenAI-compatible LLM provider? [SiliconFlow](https://cloud.siliconflow.cn/i/eMg5g29e)
offers a broad model catalog and works with rss-pod's provider configuration.
Register through this referral link and complete identity verification, and you
and the project maintainer can each receive ¥16 in platform credit—enough for
plenty of personal testing and light use.

Create local configuration files:

```bash
cp config.example.yaml config.yaml
cp .env.example .env
```

Edit both files for your services, then validate and start the application:

```bash
go test ./...
go run ./cmd/rss-pod check
go run ./cmd/rss-pod migrate
go run ./cmd/rss-pod run
```

The public player listens on `:8080`. Health checks and management endpoints
listen on `127.0.0.1:8081` and are intentionally unavailable on the public
listener. `/` redirects from the browser's preferred language to the stable
English route at `/en` or Simplified Chinese at `/zh-cn`; the language switcher
keeps the current query string.

### Admin page and episode visibility

The optional admin page shares the player port: `/admin` opens in Chinese, with
explicit `/admin/en` and `/admin/zh-cn` routes also available. All admin pages and
`/api/v1/admin/*` endpoints are disabled when no secret is configured. All three
page routes redirect trailing-slash URLs to their canonical paths while preserving
query parameters. They do not expose operational configuration or job retry controls.

After upgrading, run `rss-pod migrate`, then inject this environment variable
into `serve` or `run` and restart:

```dotenv
RSS_POD_ADMIN_TOTP_SECRET=<your generated Base32 secret>
```

No public URL configuration is needed: a site at `https://example.com` has its
admin page at `https://example.com/admin`. The service checks that write requests
come from the current site's origin and also requires a CSRF token. Use HTTPS in
production; loopback HTTP is allowed for local development. Reverse proxies must
preserve the original `Host` and forward `/admin`, `/admin/*` and `/api/v1/admin/*`
to the player port.

Generate a secret locally and store it in the ignored `.env` or a secret manager:

```bash
python3 -c 'import base64, secrets; print(base64.b32encode(secrets.token_bytes(20)).decode())'
```

Add the same secret manually to your authenticator, using time-based **SHA-1,
six digits and 30 seconds**. This is TOTP single-factor login, not a password plus
a second factor. Sessions last 30 days and use HttpOnly, SameSite cookies
with Secure enabled on HTTPS. Write operations check the origin and a CSRF token.
Each secret permits up to five login attempts per minute; successful codes
cannot be reused. Rate limits, replay protection and sessions are stored in
PostgreSQL and shared across instances. Keep server clocks synchronized.
If you lose your authenticator, replace the environment secret and restart all
server instances; old sessions become invalid.

The admin page reuses the player's date filters, source filters and playback
cards, adding a **Hide / Restore** button to each episode:

- Hidden episodes disappear from the public player and Podcast RSS. Admins can
  still see the hidden state and restore them.
- Source content, scripts, audio and RSS deduplication records remain, preventing
  ordinary repeat polling from regenerating the episode while records are retained.
- Hiding does not extend retention: the current database cleanup threshold is
  ten days, and audio follows the object store lifecycle.
- Visibility is reversible moderation, not file access control. Existing audio
  links, downloads and client caches are not revoked.

### Player notice

The player can show a Markdown notice between the page heading and the date
tabs. Copy the example and edit it as needed:

```bash
cp notice.example.md notice.md
```

Then set the file path in `config.yaml`:

```yaml
runtime:
  http:
    notice_file: notice.md
```

The notice stays hidden when `notice_file` is empty, the configured file is
missing, or the file is empty. The service reads the file on every page load, so
edits to `notice.md` appear after a refresh without rebuilding the image.
CommonMark and GitHub Flavored Markdown features such as tables, strikethrough,
and task lists are supported. Raw HTML in Markdown is not executed for security.
Notice files are limited to 64 KiB.

The notice can be hidden with its dismiss button. The player stores a fingerprint
of the notice content in browser storage for the current site, so the same notice
stays hidden on later visits. An updated notice, cleared site data, or a page load
that observes the notice as removed or empty clears the dismissal. This preference
is local to each browser and device. If browser storage is unavailable, dismissal
lasts only for the current page.

### Player theme

The player follows the device color scheme by default. A switch between the
language switcher and the repository link cycles through following the device,
light and dark, and the choice is stored in the browser for the current site, so
clearing site data or using another browser returns to the device default. The
resolved theme is applied before the first paint. A phone-width header drops the
switch and leaves the same choice in the settings panel. The switch is hidden
entirely when the deployment sets:

```yaml
runtime:
  http:
    theme_toggle: false
```

### Player settings

A settings button left of the language switcher opens a panel that holds the
player preferences, all of which live in the current browser unless noted
otherwise:

- **Color theme**: follow the device, light, or dark. The panel and the header
  switch drive the same stored choice, and `theme_toggle: false` hides both.
- **Layout**: group the list by date, which is the default, or by feed. The
  category mode lists one tab per feed instead of one tab per day and shows the
  publish date of each article in place of the feed name, because the list only
  ever covers three days. Whichever layout is on, the feeds share a single row,
  the header tabs in category mode and the row of sources in date mode; once
  that row outgrows the screen it scrolls, its tail fades out as it goes, and a
  button joins it that opens every category at once, each entry counted, next to
  "All", "Listen later" and "Bookmarks". The button is shown by default and can
  be turned off again in the same panel, in which case the row is left plain.
- **Home page**: offered inside the Android app alone, because the address is
  what the app is pointed at rather than what this browser is. The section on the
  app below describes what it accepts.

The player dock is a drawer as well. The handle in its top-right corner folds it
down to a slim bar that keeps the play control and the current title, which hands
the rest of the screen to the episode list. Like the other preferences, the
state is stored in the current browser.

The episode list pages sideways, one page per header control: a swipe walks the
feeds of the current day before it hands over to the next day, while a click on a
tab jumps straight to its page. Swiper does the paging; it ships inside the
embedded UI instead of loading from a CDN (see `web/vendor/swiper/NOTICE.md`).

### Poll-only sources

A source can be left to discovery only. Polling then stores new entries without
generating anything, the player lists their titles with a download control, and
generation starts per episode when a listener selects it. The row shows the
current stage while it runs, and the state survives a page reload:

```yaml
sources:
  - id: zhihu-daily
    poll_only: true
```

The default keeps the automatic pipeline. Because the player only shows the last
three days, waiting entries older than that are started with
`rss-pod start --sources all`.

### Article filter

A source can pick the articles it wants out of a feed that carries more. Under
`filter`, declare either a `whitelist` or a `blacklist`, never both, because
validation rejects a source that declares rules in the two at once. An item
matching at least one rule counts as a match: a whitelist keeps the matching
items, a blacklist drops them. Two rule types are available:

- `title`: `regex` is matched unanchored against the title, so `财新|独家`
  matches every title that contains either word.
- `length`: compares the rune count of the article body (the item's `content`,
  falling back to `description`, with HTML markup removed) against `min`
  (strictly greater) and `max` (at most).

```yaml
sources:
  - id: caixinwang
    filter:
      # Keep only the articles whose title mentions 财新 or 独家
      whitelist:
        - type: title
          regex: "财新|独家"
```

```yaml
sources:
  - id: caixinwang
    filter:
      # Drop the articles whose title mentions 人事观察
      blacklist:
        - type: title
          regex: "人事观察"
```

Length rule example:

```yaml
sources:
  - id: caixinwang
    filter:
      whitelist:
        - type: length
          min: 100
          max: 5000
```

A source without a `filter`, and a filter whose declared list carries no rules,
processes every item the feed returns, so filtering stays opt-in. The filter
runs before the per-run limit `max_feed_items_per_run`, so that budget is spent
on the articles the source wants only. `check` reports an unsupported rule type,
an invalid regular expression or length bound, and a source that uses the
whitelist and the blacklist together.

### Topic research

When a source resolves content and before the script is generated, rss-pod can
ask DeepSeek to search the web for background on the article's topic and store a
concise supplementary analysis as prompt material; cited sources are recorded
separately with the result. Mark the LLM service that
supports DeepSeek's server-side web search tool with `web_search: true`; the
stage is enabled by default and can be disabled globally under
`defaults.topic_research.enabled` or per source under
`topic_research.enabled`. At least one effective LLM service of every enabled
source must set `web_search: true` when topic research is enabled. The search
result is stored per episode and reused, so retrying a failed script does not
search again.

```yaml
services:
  llm:
    deepseek:
      # ...
      web_search: true
defaults:
  topic_research:
    enabled: true
sources:
  - id: caixinwang
    topic_research:
      enabled: false
```

### Source badges

A source can label the episodes it produces, so a row says what it is before it
is played. `tag_texts` is a shared dictionary of badge texts, written in every
language the player serves; a rule references one entry by key, which lets
several sources reuse the same wording.

`defaults.tag` gives every source a rule, and a source replaces that block as a
whole with a `tag` of its own. An empty `tag:` block shows no badge on that
source. The only rule type today is `length`, which measures the article the
episode was generated from in characters:

```yaml
tag_texts:
  long_article:
    en: Long read
    zh-CN: 长文章

defaults:
  tag:
    type: length
    # From 500 characters on, the badge says the article is a long read.
    value: 500
    text: long_article

sources:
  - id: jikeai
    # This source replaces the default rule: from 1000 characters on.
    tag:
      type: length
      value: 1000
      text: long_article
```

The badge follows the language of the page: the player takes the entry that
matches the page it renders (`en`, `zh-CN`), then the base language of that page
(`zh`), then English, and finally any text the dictionary holds. A deployment
that sets neither `defaults.tag` nor a source `tag` shows no badge at all and
behaves exactly as before. `check` reports an unknown rule type, a length that
is not positive, a `text` that does not name a `tag_texts` entry, and a
`tag_texts` entry that carries no text.

The character count comes from the article as it was stored at poll time: the
feed content, falling back to the feed description when the feed carries no
content, with its HTML markup removed, so the threshold compares characters a
reader would see. An episode of a mirrored subscription carries no article of
its own and is never labelled.

### Subscriptions

A subscription mirrors another rss-pod deployment. It reads no feed: on its own
schedule it pulls that deployment's public player API for the episodes published
since the previous run and republishes them here, so this deployment's player,
source filter, and podcast RSS carry someone else's podcast as well:

```yaml
subscriptions:
  - id: peer-podcast
    name: 朋友的播客
    enabled: true
    # Origin of the other deployment; the API path is appended automatically.
    base_url: https://pod.example.com
    # One source of that deployment; empty mirrors every source it serves.
    source_id: zhihu-daily
    # Pull window: ends at the run time, starts where the previous run ended.
    schedule:
      cron: "0 8 * * *"
    lookback: 72h
    limit: 200
```

The first pull covers `lookback`; every later pull continues from the last
successful run with a one hour overlap, so a run only repeats the tail of the
previous window. `id` becomes the `source_id` of the mirrored episodes and the
name the player filter shows, it cannot repeat a source id, and `check` pulls
one page from every enabled subscription to report a broken remote origin.

Mirroring references the remote audio URL instead of copying it: nothing is
downloaded, no generation runs locally, and a mirrored episode is playable as
soon as it appears. A mirrored entry keeps the article date of the remote
episode, so the date layout groups it on the day that article belongs to. Only
remote episodes that already carry audio are mirrored; entries the other
deployment has not finished generating are picked up by a later pull. Because
the audio lives on the other deployment, that deployment stays in charge of it:
deleting the remote object or hiding the remote episode does not remove an
already mirrored copy here, and its retention is the remote deployment's window,
not this one.

The player's source filter lists the enabled sources and then the enabled
subscriptions, in configuration order, and paging follows that same sequence.
`order` pins an entry to a position in that one list: `1` comes first, an entry
without an order keeps the configuration sequence and fills the positions the
ordered entries leave open, and an `order` beyond the last entry moves towards
the end. Sources and subscriptions share the filter, so two of them asking for
the same position is fine: the second one moves to the next free position, and a
number that is skipped simply leaves the slot to an entry without an order, so
the filter never shows an empty entry. A disabled entry keeps its value without
joining the list.

The main commands are:

| Command | Purpose |
| --- | --- |
| `check` | Validate configuration and external services |
| `migrate` | Apply application and River database migrations |
| `poll` | Explicitly enqueue one or more source or subscription pulls |
| `start` | Start episodes a poll-only source left waiting |
| `retry` | Re-queue failed episodes at the stage that failed |
| `stop` | Cancel every in-flight job and stop its work |
| `delete` | Purge failed episodes, their content, and poll records (`--include-waiting` also purges poll-only episodes waiting for a start) |
| `serve` | Run only the HTTP player and management listeners |
| `worker` | Run selected River queues |
| `run` | Run the HTTP service, scheduler, and every queue |

## Android app

`android/` holds a small WebView shell that turns a deployment into an
installable app. It is a client rather than a copy: the page, its API and its
audio all stay on the address you point it at, so the APK does not go stale when
the service is updated. What the shell adds is what a browser tab on a phone
cannot offer — a media session in the notification shade and on the lock screen,
transport buttons on a headset, and playback that survives the screen going off.

The address is injected at build time and is not stored in the repository:

| Where | Name | Purpose |
| --- | --- | --- |
| Repository variable | `RSS_POD_WEB_URL` | The deployment the APK opens |
| Repository secrets | `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` | Release signing |

Generate the signing key once, and keep it out of the repository: losing it means
every installed user has to uninstall before they can upgrade again.

```bash
keytool -genkeypair -v -keystore rsspod-release.jks -alias rsspod \
  -keyalg RSA -keysize 4096 -validity 10000 -storetype PKCS12 \
  -storepass "$STORE_PASSWORD" -keypass "$STORE_PASSWORD" \
  -dname "CN=rss-pod, OU=Mobile, O=rss-pod, C=CN" -noprompt

# The secret holds the whole file as a single base64 line.
base64 -w0 rsspod-release.jks > keystore.b64
```

PKCS12 keeps no separate key password, so `ANDROID_KEYSTORE_PASSWORD` and
`ANDROID_KEY_PASSWORD` hold the same value. Without the signing secrets the
workflow still builds, signs with the debug key and says so in the log, which
keeps the build usable from a fork.

The build steps live in the reusable
[`.github/workflows/android-apk.yml`](.github/workflows/android-apk.yml), which CI
and the release flow both call. The APK is built three ways:

- on every push to `main` and on every pull request, leaving
  `rss-pod-<version>-<commit>.apk` in that run's Artifacts, which is what puts a
  test build for any commit one download away;
- for a release tag, called by
  [`release.yml`](.github/workflows/release.yml) after the image is pushed and the
  release exists, attaching `rss-pod-<version>.apk` to it. The call has to be
  explicit: the release is created with `GITHUB_TOKEN`, and GitHub does not start
  workflow runs for events triggered by `GITHUB_TOKEN`, so a `release: published`
  trigger never fires and the release would keep only the generated source
  archives;
- by hand (`workflow_dispatch`), which takes an optional URL override.

`RSS_POD_WEB_URL` is a repository **variable**, not a secret: `vars` reads the
Variables page of *Settings → Secrets and variables → Actions* and nothing else.
The job also accepts the value from a secret and always prints which of the two
it found, so a value in the wrong place shows up in the log instead of quietly
building against the placeholder address.

When the signing secrets are present, a test build is signed with the same key as
a release, so the two install over each other. Point the build step at
`assembleDebug` for the non-release runs if the release key should stay out of
everyday commits.

To build it locally you need JDK 17 and Android SDK platform 35 with build-tools
35.0.0. The repository carries no Gradle wrapper, so run Gradle 8.13 or newer:

```bash
gradle -p android -Prsspod.baseUrl=https://pod.example.com assembleRelease
# android/app/build/outputs/apk/release/app-release.apk
```

Worth knowing:

- the deployment has to be reachable from the phone, and `https://` is strongly
  preferred: the page's local episode cache (the Cache API) only works in a
  secure context
- the app installs as `com.rsspod.app`, labelled *Commute Podcasts*
- Android 13 and newer asks for the notification permission on first launch.
  Without it the episode still plays, but the card in the shade is missing
- that card carries the episode title, the feed name and the launcher icon as
  artwork; the transport covers play, pause, previous, next and seek
- playback behind the screen relies on a foreground service keeping the process
  and its WebView alive. Some manufacturer ROMs still kill it, and the app has to
  be allowed to run in the background there
- the app opens the address its build carries, and the settings panel in the page
  can point it at another page of the same deployment, such as `/admin`. The app
  keeps the choice and opens it from the next launch on. An address is only
  accepted when it names the deployment the build was made for, which is also the
  only place the field can be reached from; a page that fails to load falls back
  to the build's own address
- `versionCode` is the workflow run number, so Android refuses to install an
  older build over a newer one: uninstall first when going back to an earlier one

## Docker

Build the image locally:

```bash
docker build -t rss-pod:dev .
```

Run migrations and then start the combined service with your local secrets and
configuration mounted read-only:

```bash
docker run --rm \
  --env-file .env \
  --volume "$PWD/config.yaml:/app/config.yaml:ro" \
  rss-pod:dev migrate --config /app/config.yaml

docker run --detach \
  --name rss-pod \
  --restart unless-stopped \
  --publish 127.0.0.1:8080:8080 \
  --env-file .env \
  --volume "$PWD/config.yaml:/app/config.yaml:ro" \
  rss-pod:dev run --config /app/config.yaml
```

When `notice_file: notice.md` is configured, add this read-only mount to the
startup command:

```bash
--volume "$PWD/notice.md:/app/notice.md:ro" \
```

Mount `prompts/` as well when you maintain a deployment-specific prompt.

## Container images

GitHub Actions validates the Docker build on every pull request and push to
`main`. Version tags matching `v*.*.*` publish `linux/amd64` and `linux/arm64`
images to:

```text
ghcr.io/synrise25/rss-pod
```

Published tags include the full semantic version, the major/minor version, and
`latest`. After the container publish succeeds, the workflow also creates a
GitHub Release with automatically generated release notes. The same workflow then
calls the reusable
[`android-apk.yml`](.github/workflows/android-apk.yml) itself to build the APK and
attach it to that release; see [Android app](#android-app).

## Configuration

- [`config.example.yaml`](config.example.yaml) — publishable configuration
  reference with bilingual comments; copy it to ignored `config.yaml` before use
- [`notice.example.md`](notice.example.md) — Markdown player notice example;
  copy it to ignored `notice.md` before use
- [`.env.example`](.env.example) — environment variables referenced by the
  configuration
- [`CONTRIBUTING.md`](CONTRIBUTING.md) — development and pull request guidance

Real credentials belong in environment variables or a secret manager. Never
commit `.env` or a deployment-specific `config.yaml`.

Crawl4AI supports `md` mode (the default, using `/md`) and `crawl` mode (using
`/crawl`). `filter` selects `raw` or `fit` only in `md` mode; `crawl` mode
requires a transform so unprocessed HTML is never sent directly to the LLM.
`services.content.jina` and `services.content.crawl4ai` provide global defaults.
`services.content.jina.base_url` falls back to the built-in default
`https://r.jina.ai` when it is unset or empty; point `JINA_BASE_URL` at your own
Jina deployment to replace it without editing the config file.
A source may override any corresponding service field under
`content.jina` or `content.crawl4ai`, including an explicit empty proxy. Keep
credential overrides in `env://` references.

V2EX topics can use `crawl` mode with the built-in `v2ex-topic` transform:

```yaml
content:
  type: crawl4ai
  url:
    from: item.link
  crawl4ai:
    mode: crawl
  transform:
    type: v2ex-topic
```

The transform extracts the title, topic body, every paginated reply, and reply
thanks visible in the page HTML, deduplicating everything into one Markdown
Document without relying on the V2EX API. `max_documents_per_item` limits only
Documents produced by derived RSS; it does not limit replies inside this
Document. Source material is truncated at rss-pod's 120,000-character LLM
prompt limit, with a warning log that excludes content and URLs.

Edge TTS speaks to Microsoft's v2 Read Aloud endpoint through
[`github.com/leopold7/edge-tts-go`](https://github.com/leopold7/edge-tts-go)
(LGPL-3.0), which targets v2 and signs requests with the v2 `Sec-MS-GEC` token;
the released `github.com/foresturquhart/edge-tts` still uses the legacy v1
endpoint that Microsoft rejects with HTTP 403 in an increasing number of regions.
Rejected WebSocket handshakes are retried with backoff before an episode attempt
fails. Set `EDGE_TTS_PROXY` only when the service itself is unreachable:
requests never go through a proxy unless it is configured.

## Security model

The public listener serves the player and its `/api/v1/player/*` routes. Those
routes only read data, except for `POST /api/v1/player/episodes/{id}/start`,
which starts generation for an episode a poll-only source left waiting. That
route is deliberately unauthenticated, so anyone who can reach the player can
spend content and TTS calls: keep poll-only deployments on a trusted network.
Configuring the admin environment variables additionally enables TOTP-protected
`/admin` and `/api/v1/admin/*` routes for hiding and restoring episodes. Health
checks, polling, retries, database-backed queries, and podcast management routes
are bound to a loopback-only listener. Do not publish the management port from a
container or reverse proxy it to the internet.

## License

Released under the [MIT License](LICENSE).
