# Kana

Kana is a self-hosted web app for memorising hiragana and katakana. You see or hear a character, type its reading, and [FSRS](https://github.com/open-spaced-repetition/go-fsrs) decides when you see it again.

- 46 hiragana, 46 katakana and 45 sounds for listening practice (お and を sound the same)
- Works offline, including practice. Answers are sent when you reconnect
- Installs on a phone or a computer as an app
- One user, one password
- One binary. The frontend, fonts, recordings and database engine are all inside it

## Build and run

You need Go 1.26 or newer, Node.js 24 (24.15 or newer) or 26 with npm, and `make`. Node is only needed to build.

```sh
make build
./kana
```

Open <http://127.0.0.1:8080>. On the first start Kana creates `./data/kana.db` and prints a generated password once. To choose the password yourself:

```sh
KANA_PASSWORD='a long password' ./kana serve --data-dir ./data
```

The binary is statically linked. Copy it to any machine with the same operating system and processor type and it runs there. To build for another one, set `GOOS` and `GOARCH`:

```sh
GOOS=linux GOARCH=arm64 make build
```

## Configuration

A flag wins over its environment variable.

| Flag | Variable | Default | Meaning |
| --- | --- | --- | --- |
| `--data-dir` | `KANA_DATA_DIR` | `data` | Folder for the database |
| `--database` | `KANA_DATABASE` | `<data-dir>/kana.db` | Database file |
| `--host` | `KANA_HOST` | `127.0.0.1` | Address to listen on |
| `--port` | `KANA_PORT` | `8080` | Port to listen on |
| `--public-url` | `KANA_PUBLIC_URL` | none | The address you open in the browser, such as `https://kana.example.com` |
| `--trust-proxy` | `KANA_TRUST_PROXY` | `false` | Trust `X-Forwarded-For` and `X-Forwarded-Proto` |

The password has no flag, because other users of the machine can read flags. Set at most one of these:

| Variable | Meaning |
| --- | --- |
| `KANA_PASSWORD` | The password, up to 72 bytes |
| `KANA_PASSWORD_FILE` | A file that contains the password |
| `KANA_PASSWORD_HASH` | A bcrypt hash made by `kana hash-password` |

The database stores only a bcrypt hash. If you later start Kana without any of these variables, the last password still works. Changing the password logs out every device.

Lost a generated password? Start Kana once with `KANA_PASSWORD` set.

## Deploy to a server

Browsers only allow offline use and installation over HTTPS (or on `localhost`), so put Kana behind a reverse proxy that provides it.

1. Copy the binary and create a user for it:

   ```sh
   sudo install -m 755 kana /usr/local/bin/kana
   sudo useradd --system --shell /usr/sbin/nologin kana
   ```

2. Store the password hash where only root can read it. `kana hash-password` reads the password from standard input:

   ```sh
   sudo install -d -m 700 /etc/kana
   read -rs PW && printf 'KANA_PASSWORD_HASH=%s\n' "$(printf %s "$PW" | kana hash-password)" | sudo tee /etc/kana/env >/dev/null; unset PW
   sudo chmod 600 /etc/kana/env
   ```

3. Create `/etc/systemd/system/kana.service`:

   ```ini
   [Unit]
   Description=Kana
   After=network.target

   [Service]
   User=kana
   StateDirectory=kana
   StateDirectoryMode=0700
   EnvironmentFile=/etc/kana/env
   Environment=KANA_DATA_DIR=/var/lib/kana
   Environment=KANA_PUBLIC_URL=https://kana.example.com
   Environment=KANA_TRUST_PROXY=true
   ExecStart=/usr/local/bin/kana
   Restart=on-failure
   NoNewPrivileges=true
   ProtectSystem=strict
   ProtectHome=true
   PrivateTmp=true

   [Install]
   WantedBy=multi-user.target
   ```

   ```sh
   sudo systemctl daemon-reload
   sudo systemctl enable --now kana
   ```

4. Point the proxy at it. With Caddy, which also obtains the certificate:

   ```
   kana.example.com {
       reverse_proxy 127.0.0.1:8080
   }
   ```

   With nginx, inside a `server` block that already has a certificate:

   ```nginx
   location / {
       proxy_pass http://127.0.0.1:8080;
       proxy_set_header Host $host;
       proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
       proxy_set_header X-Forwarded-Proto $scheme;
   }
   ```

Kana must run at the root of a host name, not under a path.

Use `--trust-proxy` only when every request comes through your proxy. Otherwise a visitor can forge their address and avoid the login limit. With several proxies in a row, Kana uses the last address in `X-Forwarded-For`.

`GET /api/health` needs no login and suits a monitoring check.

### Run in a container

The `Dockerfile` puts the same binary into an otherwise empty image. Keep `/data` on a volume:

```sh
docker build -t kana .
docker run -d --name kana --restart unless-stopped -p 127.0.0.1:8080:8080 -v kana-data:/data \
  -e KANA_PASSWORD='a long password' -e KANA_PUBLIC_URL=https://kana.example.com kana
```

To back up: `docker exec kana /kana backup /data/backup.db`.

### Back up and restore

```sh
sudo -u kana kana backup --data-dir /var/lib/kana /var/lib/kana/backup-$(date +%F).db
```

This is safe while the server runs. It refuses to overwrite a file. Do not copy `kana.db` by itself while Kana is running, because recent changes may still be in `kana.db-wal`.

To restore, stop Kana, delete `kana.db-wal` and `kana.db-shm`, put the backup in place of `kana.db`, and start Kana.

### Upgrade

Make a backup, replace the binary, and restart. Schema changes are applied on start. Open browsers download the new version in the background and offer it under the navigation. They never switch by themselves, and the offer does not appear during a session.

## How it works

**Learning.** Reading and listening are separate cards with separate memory states. New characters arrive in gojūon order, 5 a day by default. A sound unlocks for listening the day after you first practise its character. When more than 20 reviews are waiting, Kana introduces fewer new cards.

**Answers.** You type romaji. Kana accepts the common alternatives, such as `si` for し and `hu` for ふ. If you type something that is no kana reading at all, it asks you to check your typing and does not count it.

**Keyboard.** <kbd>Enter</kbd> checks and continues, <kbd>?</kbd> means "I don't know", <kbd>Space</kbd> plays the sound again, <kbd>1</kbd> <kbd>2</kbd> <kbd>3</kbd> rate a correct answer Hard, Good or Easy, and <kbd>Esc</kbd> leaves. Your progress is kept.

**Scheduling.** Kana uses the default FSRS parameters and a target recall of 90%. A wrong answer is rated Again and a right one Good, unless you choose Hard or Easy. Your answer time is recorded for the statistics but never affects the schedule. The server is the only place that schedules: the browser sends what you typed, and the server judges it.

**Offline.** The browser keeps the next session of each mode, the chart and all recordings. An answer and the progress of the session are stored together before they are sent, and sending an answer twice has no effect. If you used two devices, Kana keeps every answer in the history. An answer that is older than the last review of its card does not change the schedule. You need a connection to log in, log out or change settings.

**Privacy.** The only requests go to your own server. Logging out deletes the learning data from that browser. If unsent answers would be lost, Kana asks first.

The statistics separate what was *measured* (your answers) from what FSRS *estimates* (your chance of remembering something now).

## Recordings

Kana has two voices. You can compare them under Settings → Sound.

- **Clear** is the default and the easier one to understand. The speaker does not say publicly whether Japanese is their first language.
- **Archive** is by a speaker who states that it is. The recordings are from 2009, short and noisy.

They were checked by measurement and by speech recognition, not by a listener. [AUDIO_CREDITS.md](AUDIO_CREDITS.md) has the sources, licences, results and instructions for replacing a recording.

If a recording cannot play, Kana uses the browser's synthetic voice and says so.

## Development

```sh
make dev     # frontend with live reload on :5173, API on :8080, password "dev"
make test    # go vet, Go tests, type checks, frontend tests
make e2e     # browser tests against the real binary, needs Google Chrome
```

| Path | Content |
| --- | --- |
| `cmd/kana` | Command line and server start |
| `internal/kana` | The characters, their readings and the answer check |
| `internal/review` | Scheduling, queue, statistics and settings |
| `internal/auth` | Password, sessions and login limit |
| `internal/database` | SQLite setup, migrations and backup |
| `internal/httpserver` | HTTP API and static files |
| `web` | Svelte frontend, service worker and browser tests |
| `Dockerfile` | Optional container image |
| `tools` | Scripts that made the recordings, fonts and icons, and a demo data generator |

`internal/kana/kana.json` is the single list of characters, used by both the server and the frontend. To change the database, add a numbered file to `internal/database/migrations`.

To look at the app with a simulated history, in a database separate from your own:

```sh
go run ./tools/seed -days 40 /tmp/kana-demo/kana.db
KANA_PASSWORD=demo ./kana --data-dir /tmp/kana-demo
```

More documentation: [HTTP API](docs/API.md), [design](DESIGN.md), [recordings](AUDIO_CREDITS.md).

## Licences of included material

- Recordings: CC BY 4.0 and public domain, see [AUDIO_CREDITS.md](AUDIO_CREDITS.md)
- Fonts: Klee One, Zen Kaku Gothic New, Shippori Mincho and Instrument Sans, all SIL Open Font License 1.1, see [OFL.txt](web/src/fonts/OFL.txt)
- Icons: [Lucide](https://lucide.dev/license), ISC
