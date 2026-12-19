# passfish

A local, single-binary command-line password manager written in Go. Passwords
are encrypted with a key derived from your passphrase and stored in a SQLite
file on your machine. Nothing leaves your computer.

## Install

Requires Go 1.27 or newer and a C compiler (the SQLite driver uses cgo).

```sh
git clone https://github.com/kentonvp/go-passfish
cd go-passfish
go build -o passfish .
```

Move the `passfish` binary somewhere on your `PATH`.

## Quick start

```sh
passfish init                  # create the config and set your passphrase
passfish add                   # add a login (prompts for anything missing)
passfish go github             # copy a password to the clipboard
passfish list                  # show all logins
```

## Commands

| Command | What it does |
| --- | --- |
| `passfish` | Print the config and database paths in use |
| `passfish init` | Create the config file and set the passphrase (8+ characters) |
| `passfish add` | Add a login: name, username, password |
| `passfish go [login]` | Copy a login's password to the clipboard |
| `passfish list` | Show logins in a table |
| `passfish search <terms>` | Find logins matching the terms |
| `passfish remove [login]` | Remove a login |

`go` and `remove` open an interactive picker. Pass a name to pre-fill the
filter, and mistyped names with a single typo still match.

### `add` flags

| Flag | Description |
| --- | --- |
| `-l`, `--login` | Login name |
| `-u`, `--username` | Username |
| `-c`, `--create` | Generate a password instead of prompting for one |
| `-N`, `--password-length` | Length of the generated password (default 16) |

If you leave the password prompt empty, passfish generates one and copies it to
the clipboard.

### `remove` flags

| Flag | Description |
| --- | --- |
| `-l`, `--login` | Login to remove |

### Global flags

| Flag | Description |
| --- | --- |
| `--config` | Config file (default `~/.config/passfish/passfish.yaml`) |
| `--version` | Print the version |

Prompts and the picker are drawn on stderr, so command output stays clean to
pipe.

## Configuration

`passfish init` writes the config file with mode `0600`:

```yaml
dbPath: /Users/you/.config/passfish/passfish.db
```

Point `dbPath` somewhere else to keep the vault elsewhere. Older versions also
stored `dbPassphrase` here in plain text. passfish no longer reads it, and
`init` warns you to delete the line.

## Security

- **Key derivation:** Argon2id (3 passes, 64 MiB, 4 threads) with a random
  16-byte salt. The cost parameters are stored with the vault, so the defaults
  can be raised later.
- **Encryption:** AES-256-GCM with a random nonce per password. The key is never
  stored. A key-check value in the database tells passfish whether your
  passphrase was right.
- **Generated passwords** use `crypto/rand`.
- **File permissions:** the vault file is created and kept at `0600`.

What it doesn't protect:

- Only passwords are encrypted. Login names and usernames are stored in
  plaintext in the SQLite file.
- Clipboard contents are not cleared after copying.
- There is no password strength checker yet.
- Anyone who can run code as you while the vault is unlocked can read it.

## Platform support

Everything works on any platform Go and SQLite support. Copying to the
clipboard uses the system clipboard tool: `pbcopy` on macOS, `xclip`, `xsel` or
`wl-copy` on Linux, and the Win32 clipboard on Windows.

## Development

```sh
go build ./...
go test ./...
gofmt -l .        # must print nothing; CI fails on unformatted files
```

CI (`.github/workflows/go.yml`) checks formatting, builds, and runs the tests on
every push and pull request to `main`.

| Path | Purpose |
| --- | --- |
| `cmd/` | Cobra commands |
| `internal/vault` | Business logic: unlocking, adding, finding, removing logins |
| `internal/database` | SQLite storage |
| `internal/passwords` | Password generation, Argon2id, AES-GCM |
| `internal/config` | YAML config file |
| `internal/ui` | Prompts, picker, table and styled output (Bubble Tea, huh, lipgloss) |
| `internal/clipboard` | Clipboard access |

## Roadmap

- [ ] Password strength checker
- [ ] Clear the clipboard after a timeout
- [ ] Update an existing login (add currently refuses duplicates)
- [ ] Prebuilt release binaries
- [ ] Encrypt login names and usernames

## License

See [LICENSE](LICENSE).
