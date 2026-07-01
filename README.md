# templUI copybutton bug repro

Minimal reproduction for a bug in templUI's `copybutton` component (v1.12.1)
when used inside a native modal `<dialog>` (i.e. any `dialog.Dialog()` that
doesn't set `DisableModal`).

## Run

```sh
make run
```

The server listens on all interfaces at port 18082.

## Repro steps

This bug only reproduces when `navigator.clipboard` is unavailable, which
browsers restrict to secure contexts (`https://`, or `http://` on
`localhost`/`127.0.0.1`). So the repro must be loaded over `http://` on a
host other than `localhost`/`127.0.0.1` -- e.g. the machine's LAN IP address:

1. Open `http://<your-lan-ip>:18082` (not `localhost`) in a browser.
2. Click "Open dialog".
3. Click the copy button next to the text field inside the dialog.
4. Paste the clipboard contents somewhere (e.g. your browser's address bar).

## Expected

The pasted text is `hello world` (the value of the field being copied).

## Actual

Nothing meaningful is copied. No error appears in the browser console.

## Test Fix

1. Uncomment the `replace` line in go.mod
2. `go mod tidy`
3. `make run`
