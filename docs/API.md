# HTTP API

The frontend uses this API, and so can your own scripts. All paths start with `/api`. Requests and responses are JSON. Times are RFC 3339 in UTC, and dates such as `2026-12-18` are calendar days in the learner's timezone.

## Conventions

**Login.** Every endpoint except `health`, `session`, `login` and `logout` needs the `kana_session` cookie. Without a valid one the response is `401 unauthenticated`. The cookie is `HttpOnly` and `SameSite=Lax`, and `Secure` when Kana is served over HTTPS. A session ends 60 days after it was last used.

**Writes.** Send `Content-Type: application/json`. Unknown fields are refused. Bodies are limited to 1 MiB. Requests that a browser marks as coming from another site are refused.

**Caching.** Every response that can contain private data has `Cache-Control: no-store`, and the service worker does not store API responses.

**Errors** look like this. `field` is present only for invalid input.

```json
{ "error": { "code": "invalid", "message": "must be between 0 and 46", "field": "newPerDay" } }
```

| Status | Code | Meaning |
| --- | --- | --- |
| 400 | `bad_json` | The body is not valid JSON or has unknown fields |
| 401 | `unauthenticated` | Not logged in, or the session has ended |
| 401 | `wrong_password` | Login failed |
| 403 | `cross_origin` | The request came from another site |
| 404 | `not_found` | No such endpoint or character |
| 413 | `too_large` | The body is over 1 MiB |
| 415 | `unsupported_media_type` | The body is not JSON |
| 422 | `invalid` | A value is out of range |
| 429 | `rate_limited` | Too many login attempts. `Retry-After` gives the seconds to wait |
| 500 | `internal` | A fault on the server. Details are in its log |

## Example

```sh
curl -c cookies -H 'Content-Type: application/json' -d '{"password":"..."}' http://127.0.0.1:8080/api/login
curl -b cookies http://127.0.0.1:8080/api/dashboard
```

## Session

### `GET /api/health`

`{"status":"ok","version":"1.0.0"}`. No login needed.

### `GET /api/session`

Says whether you are logged in. Always answers `200`.

```json
{ "authenticated": true, "expiresAt": "2027-02-16T13:27:58.136Z", "serverTime": "2026-12-18T13:30:39.272Z", "version": "1.0.0" }
```

### `POST /api/login`

Body: `{"password": "..."}`. Answers like `GET /api/session` and sets the cookie. After 5 attempts without a success, a client waits 30 seconds, and each further attempt doubles the wait, up to 15 minutes.

### `POST /api/logout`

Ends the session on the server and clears the cookie. Answers `204`.

## Types

### Character

`{"id":"shi","hiragana":"し","katakana":"シ","romaji":"shi","accepts":["shi","si"],"row":"sa","column":1,"sound":"shi"}`

`sound` names the recording and the listening card. を has the sound `o`, so it has no listening card of its own.

### Card

One item to remember. Its id is `<track>:<character id>`, where the track is `hiragana`, `katakana` or `listening`.

| Field | Meaning |
| --- | --- |
| `status` | `new`, `fresh` (learned), `due` (needs review today) or `strong` (stability of 21 days or more) |
| `slippery` | At least 3 of the last 10 answers were wrong |
| `state` | FSRS state: `new`, `learning`, `review` or `relearning` |
| `recall` | FSRS estimate of the chance of remembering it now, 0 to 1. `null` if it was never answered |
| `stability` | Days until `recall` falls to 90% |
| `difficulty` | FSRS difficulty, 1 to 10 |
| `remainingSteps` | Short learning steps left |
| `reviews`, `successes`, `lapses` | Counts |
| `lastReviewAt`, `dueAt` | Times, or `null` |
| `version` | Increases with every scheduled review |

### Plan

`{"due":8,"new":2,"newHeld":0,"newBeyondLimit":37,"estimateSeconds":43}`

`newHeld` is how many new cards were held back because of a backlog. `newBeyondLimit` is how many more could be learned by ignoring the daily limit.

### Curve

`{"decay":-0.1542,"factor":0.98035,"retention":0.9}`

The forgetting curve is `recall(t) = (1 + factor × t / stability) ^ decay`, with `t` in days.

## Learning

### `GET /api/dashboard`

The data behind the Today page.

| Field | Meaning |
| --- | --- |
| `generatedAt`, `date` | When this was calculated, and today's date |
| `phase` | `fresh` (nothing learned yet), `ready`, `resting`, `complete` (everything introduced, nothing due) or `mastered` (everything well retained) |
| `plans` | A plan for each of `mixed`, `hiragana`, `katakana` and `listening` |
| `tracks` | For each track: `total`, `introduced`, `strong` and `cells` (`kanaId`, `status`, `recall`) |
| `reviewedToday`, `correctToday` | Answers given today |
| `nextDue` | `{date, count}` for the next day with reviews after today, or `null` |
| `upcoming` | `{date, count}` per day, starting today |

### `GET /api/kana`

Every character and card: `generatedAt`, `characters`, `cards`, `curve`.

### `GET /api/kana/{id}`

One character, such as `/api/kana/nu`: `character`, its `cards`, its `curve`, and `history`, newest first:

```json
{ "cardId": "hiragana:nu", "reviewedAt": "2026-12-18T13:30:39.296Z", "correct": false, "rating": "again", "answer": "me", "answeredKana": "me", "responseMs": 2100, "outcome": "applied", "scheduledDays": 0 }
```

`answeredKana` is the character that the wrong answer belongs to, or `null`.

### `GET /api/queue`

The cards of the next session.

| Parameter | Default | Meaning |
| --- | --- | --- |
| `mode` | `mixed` | `mixed`, `hiragana`, `katakana` or `listening` |
| `extra` | `0` | New cards beyond today's limit, up to 46 |

Answers with `mode`, `generatedAt`, `cards` and `plan`. The cards most at risk come first, new ones are spread between them, and cards for the same character are kept apart.

### `POST /api/reviews`

Records answers. Send 1 to 500 at a time, oldest first.

```json
{
  "events": [
    {
      "id": "0b7c1f52-8a35-4c55-9c0e-1f6f0f6a1d11",
      "cardId": "hiragana:nu",
      "baseVersion": 39,
      "answer": "me",
      "ease": "good",
      "responseMs": 2100,
      "reviewedAt": "2026-12-18T13:30:39Z"
    }
  ]
}
```

| Field | Meaning |
| --- | --- |
| `id` | A unique id you choose: 16 to 64 letters, digits or hyphens. Sending the same id again has no effect |
| `cardId` | The card that was answered |
| `baseVersion` | The `version` of the card that you saw |
| `answer` | What was typed, up to 32 bytes. Empty means "I don't know" |
| `ease` | Optional: `hard`, `good` or `easy`. Used only if the answer is right |
| `responseMs` | Optional. Kept for statistics, never used for scheduling |
| `reviewedAt` | When it was answered. Times in the future become now |

The server decides whether the answer is right and calculates the schedule. There is no way to set either.

The answer is `{"results": [...]}` with one result for each event, in the same order:

```json
{ "id": "0b7c1f52-8a35-4c55-9c0e-1f6f0f6a1d11", "outcome": "applied", "duplicate": false, "correct": false, "card": { "id": "hiragana:nu", "version": 40 } }
```

`card` is the whole card after the event (shortened here).

| Outcome | Meaning |
| --- | --- |
| `applied` | The card was as you last saw it, and is now rescheduled |
| `rebased` | Another device had reviewed the card earlier than this event. The event was applied on top |
| `superseded` | The card already has a later review. The answer is in the history, and the schedule did not change |
| `rejected` | The event is invalid and was not stored. `reason` says why |

Each event is stored in its own transaction, so a rejected one does not affect the others. `duplicate: true` means the event had been processed before, and `outcome` is the original one.

### `GET /api/stats`

`days` sets the period, 7 to 365, 30 by default.

| Field | Meaning |
| --- | --- |
| `generatedAt`, `days`, `timezone` | The period |
| `observed` | Measured: `reviews`, `correct`, `medianResponseMs`, and the first two for each track |
| `activity` | `{date, reviews, correct}` per day |
| `workload` | `{date, count}` of scheduled reviews for the next 14 days. Overdue cards count as today |
| `confusions` | `{track, kanaId, answeredKanaId, count}`, most frequent first |
| `memory` | Estimated by FSRS: `introduced`, `total`, `strong`, `averageRecall`, `curve` and `cards` |

## Settings

### `GET /api/settings` and `PATCH /api/settings`

`PATCH` changes only the fields you send and answers with all of them.

| Field | Values | Default |
| --- | --- | --- |
| `newPerDay` | 0 to 46 | 5 |
| `newListeningPerDay` | 0 to 45 | 5 |
| `sessionSize` | 5 to 200 | 30 |
| `desiredRetention` | 0.70 to 0.97 | 0.9 |
| `newOrder` | `hiragana-first`, `paired` | `hiragana-first` |
| `defaultMode` | `mixed`, `hiragana`, `katakana`, `listening` | `mixed` |
| `timezone` | An IANA name such as `Europe/Berlin` | `Asia/Taipei` |
| `autoAdvance`, `autoPlay` | `true`, `false` | `true` |
| `voice` | `clear`, `archive` | `clear` |
| `kanaFont` | `textbook`, `gothic`, `mincho` | `textbook` |
| `theme` | `system`, `light`, `dark` | `system` |

Until the first answer, the frontend sets `timezone` to that of the browser.
