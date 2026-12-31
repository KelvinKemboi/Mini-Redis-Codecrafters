[![progress-banner](https://backend.codecrafters.io/progress/redis/a599fb0c-ae99-4680-a796-ae99facefe8d)](https://app.codecrafters.io/users/KelvinKemboi?r=2qF)

# Redis in Go

A small Redis server written from scratch in Go, built while working through
the CodeCrafters ["Build Your Own Redis"](https://codecrafters.io/challenges/redis)
challenge. It speaks the Redis protocol (RESP), so standard clients like
`redis-cli` can talk to it.

## Supported commands

| Command | Reply |
| --- | --- |
| `PING` | `PONG` |
| `ECHO <message>` | `<message>` as a bulk string |
| `SET <key> <value> [PX <ms>]` | `OK`; stores the value in memory. With `PX`, the key expires after that many milliseconds |
| `GET <key>` | the stored value, or null if the key doesn't exist or has expired |
| `RPUSH <key> <element> [element ...]` | the list's new length as an integer; appends to the end of the list, creating it if needed |

Unknown commands and commands with missing arguments get a RESP error reply.
Using a command on a key of the wrong type, such as `GET` on a list, gets a
`WRONGTYPE` error, as in Redis.

## How it works

All the code is in [`app/main.go`](app/main.go).

- **Networking:** the server listens on TCP port 6379, the standard Redis
  port. Each client connection runs in its own goroutine, so many clients can
  be connected at once.
- **Protocol:** clients send each command as a RESP array of bulk strings,
  e.g. `ECHO hey` arrives as `*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n`. The server
  splits the message on `\r\n` and keeps the command name and its arguments,
  skipping the `$N` length lines.
- **Storage:** keys and values are kept in one in-memory map that all clients
  share. A `sync.Mutex` guards it, so only one goroutine reads or writes it at
  a time. Lists live in a second map under the same lock; a key is in one map
  or the other, never both, and `SET` replaces a list. Nothing is saved to disk: all data is lost when the server stops.
- **Expiry:** each value is stored with an optional expiry time. Expired keys
  are removed lazily: `GET` checks the time and deletes the key if it has
  expired. There is no background cleanup, so an expired key that is never
  read again stays in memory.

## Limitations

This is a learning project, not a replacement for Redis:

- Each read is treated as exactly one command, and reads are capped at
  1024 bytes. Large commands, or several commands arriving in one read
  (pipelining), aren't handled correctly yet.
- Only the commands above are supported. `PX` is the only `SET` option;
  others such as `EX`, `NX` and `XX` are not implemented.

## Running it

You need Go 1.27.

```sh
./your_program.sh
```

The server starts on port 6379. If you already have Redis installed and
running locally, stop it first (for example `brew services stop redis`), or
the port will already be in use.

Then, in another terminal:

```sh
redis-cli ping              # PONG
redis-cli set fruit apple   # OK
redis-cli get fruit         # "apple"
redis-cli echo hello        # "hello"
redis-cli set tmp x px 100  # OK; tmp is gone after 100 ms
redis-cli rpush list a b    # (integer) 2
```

## Testing

```sh
codecrafters test     # run the tests for the current stage without submitting
codecrafters submit   # commit, push, and move on to the next stage
```
