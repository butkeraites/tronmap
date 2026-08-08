
## Building

```bash
go build -trimpath -ldflags='-s -w' -o tronmap .
```

`-trimpath` keeps build-machine paths out of the binary; `-ldflags='-s -w'`
drops the symbol and debug tables. The compiled binary is not committed.
