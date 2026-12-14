# Schnapp for scripts and agents

Schnapp can be driven from scripts, AI agents and local models through its command line. This page lists what a
non-interactive caller needs: the calls, the JSON they print, the exit codes and the limits. The design decision behind
it is ADR-0030 (`docs/adr/0030-agenten-schnittstelle.md`, German).

Schnapp runs on Linux with Wayland. It captures through KWin on KDE Plasma, through the Wayland protocols on wlroots-based compositors (Sway, Hyprland, labwc and others) and through the desktop portal elsewhere, for example on GNOME (`[capture] backend`). Nothing goes over the network.

## Calls

| Call | What it does |
|---|---|
| `schnapp --screen=NAME --output=shot.png` | Captures monitor NAME into `shot.png`, without a window and without the library |
| `schnapp --screen --output=shot.png` | Captures the monitor chosen by the setting `[capture] screen` (`pointer`, `all`; `pick` needs a click) |
| `schnapp --repeat --output=shot.png` | Captures the last area selected with `--region` again |
| `schnapp --window --output=shot.png` | Lets the user click a window, then captures it |
| `schnapp --region --output=shot.png` | Lets the user drag an area (interactive) |
| `schnapp --scroll --output=long.png` | Lets the user drag an area, then scrolls its content and joins the parts into one long image (interactive, see below) |
| `schnapp --list-screens --json` | Lists the monitors |
| `schnapp --export=out.png FILE` | Renders FILE (a Schnapp working file, PNG or JPEG) with its crop, annotations and redactions into `out.png`, without a window; FILE stays unchanged |
| `schnapp --annotate=list.json FILE` | Adds the arrows, highlighter and freehand strokes, rectangles, ellipses, polygons, text, step numbers, stamps, spotlights and redactions from `list.json` (`-` reads standard input) to FILE and saves as the editor does — see [Annotating and redacting](#annotating-and-redacting) |
| `schnapp --version --json` | Prints the version |

Without `--output`, a capture is stored in the library (`~/Pictures/schnapp/YYYY-MM/…` unless `[library] folder` and `name` say otherwise, see the [user guide](guide.md)); like a
capture from the MCP server, it gets `[general] author` and `copyright` from `settings.ini` as its author and copyright
(they stay inside the working file; `--export` and the MCP export write no metadata). The
editor opens unless `--no-editor` is given or the setting `[capture] open-editor` is off. `--cursor`/`--no-cursor` include the mouse pointer or not (`[capture] cursor`). `--delay=SEC` (0 to 60) waits
before capturing. With `--region`, `--repeat`, `--screen=NAME` and `--screen` with `pick`, the area or monitor is chosen
first; the countdown then runs visibly on top of it (a badge with the remaining seconds, plus a frame around the area),
and the monitor is captured fresh when it ends. Clicking the badge ends the capture with exit code 3. If the compositor
offers no layer-shell overlay, and for `--window` and `--screen` with `all`/`pointer`, the countdown is a notification
before the capture instead; *Cancel* on it also ends with exit code 3. `[capture] delay` does the same for every capture.

`--scroll` (interactive) first asks the desktop portal for remote control (pointer only; the dialog comes once, before
the area is selected), then works like `--region`; with `--delay` the countdown runs over the chosen area, and Schnapp
then does not move the pointer but scrolls wherever it is. Schnapp captures the area after every step until the page
ends, a size limit is reached or the user clicks the badge or presses Esc; the parts are joined into one image, never
with the mouse pointer. If permission is refused, there is no portal, or `[capture] scroll-input = manual` is set, the
user scrolls themselves, slowly. The result goes where any capture goes (`--output`, `--json` with the joined size, or
the library). A run that stops early keeps the result so far and says so on standard error. SIGTERM, SIGINT or SIGHUP
during the run ends it like Esc: the result so far is stored and its path printed, standard error says it was
interrupted, no editor opens, and the exit code is 1, as for `--output` (if Schnapp had fallen back to you scrolling and nothing
was scrolled yet, nothing is stored and the exit code is 3). A remote-control call that does not answer within 5 seconds ends the run the same way, with exit code 0. If nothing scrolls, one
image is captured (exit code 0) with a note on standard error — compare the height in `--json` with the area. If
Schnapp fell back to the user scrolling (refused permission, no portal) and nothing was scrolled, nothing is captured
(exit code 3).

Rules:

- Options with a value take it after an equals sign only: `--output=FILE`, `--export=TARGET`, `--screen=NAME`,
  `--annotate=LIST`. `--output FILE` (with a space) is rejected with a hint.
- `--export` to PNG or PDF keeps transparency: where a working file has a squeeze seam, the gap is transparent (alpha 0, with a soft shadow; in a PDF as a soft mask); JPEG fills it with white.
- The format follows the file name: `.png`, `.jpg`/`.jpeg`, `.svg`, `.pdf` (one page with the rendered image, no
  metadata) or `.gif` (at most 256 colors from a median-cut palette, no dithering; pixels below 50 % opacity become
  transparent) or `.webp` (lossless, transparency kept; at most 16383 pixels per side and 8 megapixels; the command line writes WebP lossless only and has no other way out — for a larger screen or region use `.png`). Any other ending is rejected before capturing.
- `--output` and `--export` replace an existing file. The image is first rendered completely in memory, then written to
  a temporary file `.schnapp-export-…` next to the target and renamed over it: the target never holds a half-written
  file, and on an error an existing target stays as it was. Two exceptions:
  - While the short write itself runs, Schnapp catches `SIGTERM`, `SIGINT` and `SIGHUP` (not one the process already
    ignores, such as `SIGHUP` under `nohup`). A signal before the first byte is written removes the temporary file,
    leaves the target untouched and ends with exit code 1. A signal after the write has begun cannot undo it: the
    target is then replaced completely. The call still ends with exit code 1, but says "Interrupted by a signal after
    … was written completely" and prints the result line (path, or the JSON line with `--json`) on standard output, so
    a script can tell this case from a failure (an ordinary failure prints no result line). If the write hangs, a second
    signal removes the temporary file and ends the call with exit code 1, and says what state it left: the file was
    already complete, or the temporary file could not be removed. In the direct write below there is no temporary
    file: a second signal then ends the call with exit code 1 and the message "Interrupted again while writing
    directly to the target; it may be incomplete." (Schnapp does not touch the hanging write, so the target may be
    truncated; check it before using it). Being signalled while rendering leaves
    nothing either. Only `SIGKILL` (or a crash of the machine) during the write can leave a temporary file behind.
  - If the folder does not allow a new file but the existing target is writable, Schnapp writes the target directly
    and restores the old content if that fails. Only if restoring fails too, the call ends with exit code 1 and the
    message that the target file is incomplete.
- `--export` refuses a target that is FILE itself, also through a symbolic or hard link (exit code 1; nothing is
  written): it would replace the working file, with its original and annotations, by the flat image.
- A new file written by `--output` gets the permissions `0600` (it shows the screen, like the library). `--export`
  creates files with the usual permissions (umask), like the export from the editor. An existing target keeps its
  permissions in both cases.
- With `--json`, the file names for `--output` and `--export` must be valid UTF-8 (otherwise exit code 2): JSON could not
  report such a path faithfully. If a path that Schnapp itself chooses (the library folder, the current folder for a
  relative name) is not valid UTF-8, no JSON line is printed; the file exists and the exit code is 0, a message on
  standard error says why.
- Exported files carry no metadata: no paths, no program or host names.

## Output

With `--json`, a successful call prints exactly one line of JSON on standard output. The keys are English and do not
depend on the language of the system.

```json
{"path":"/data/shots/shot.png","width":1920,"height":1080}
```

for a capture (with or without `--output`) and for `--export`. `path` is absolute; `width` and `height` are the size of
the image in pixels — for `--export` the size of the written file, which follows the output scale of the screenshot
(*Image → Image size…* in the editor); the line then also carries `"scale"`, the output scale in percent, possibly with up to four decimals such as `66.67` (not the
monitor factor of `--list-screens`). If the screenshot has image effects (*Image → Border* or *Drop shadow*), the
written file is larger than the view and the line carries `"offset":[x,y]`: where the view starts in the file, in
pixels at 100 %, and `"effect_size":[w,h]`, the size of the picture with effects at 100 %.

```json
{"screens":[{"name":"DP-1","width":2560,"height":1440,"scale":1.25},{"name":"HDMI-A-1","width":1920,"height":1080,"scale":1}]}
```

for `--list-screens --json`. `name` is exactly the value for `--screen=NAME`; the size is the current mode in physical
pixels, as the monitor shows it: for a monitor rotated by 90 or 270 degrees, width and height are swapped, so the size
matches the image of `--screen=NAME`. `scale` is the effective (possibly fractional) scale of the monitor, rounded
to hundredths; it is missing if the compositor does not report the logical size (xdg-output). `list_screens` over MCP
returns the same JSON.

```json
{"version":"0.6.0"}
```

for `--version --json`.

Without `--json`, a capture or export prints only the absolute path. Messages and errors go to standard error, in the
language of the system; do not parse them.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Error (capture failed, file not readable or not writable, …); details on standard error. Also when the desktop offers no capture backend this version supports, or when it cannot do what the call needs (`--scroll` without silent capture or layer-shell, `--window` without window picking, `--screen` with all screens without capturing them as one image). With `--json` or `--output` this message goes to standard error only, never as a desktop notification. `schnapp mcp` follows `[capture] backend` as well: `capture_screen` and `capture_repeat` return the same reason as an error result, before the confirmation dialog. Through the desktop portal (GNOME and other desktops without KWin) agents capture the whole desktop or a named screen; with several monitors and no screen named, name one or set `all`. The desktop may ask once whether Schnapp may take screenshots, and the portal keeps its own copy of each screenshot in the Pictures folder, also when Schnapp discards its own file. `[capture] portal-copy` decides what happens to it (`ask`: a notification asks the user, not the agent; `delete`; `keep`), and every result of `capture_screen` and `capture_repeat` ends with a sentence that names the copy (without its path) and what happened to it. Scripts that call `schnapp --output` or `--json` through the portal get that notification too; set `portal-copy` to `delete` or `keep` for unattended use |
| 2 | Wrong call (unknown option, options that do not combine); nothing was captured or written |
| 3 | Cancelled by the user (Esc in the area or window selection, or a click on the countdown badge / *Cancel* on the countdown notification of `--delay`, or `--scroll` without any scrolling after falling back to the user scrolling) |

## Limits and privacy

- Every capture shows what is on the screen, including mail, chats and passwords that happen to be visible. Capture
  only what the task needs, and prefer `--screen=NAME` over all monitors.
- `--output` bypasses the library on purpose: such captures are not indexed, not shown in the library and not cleaned
  up. Delete them yourself when they are no longer needed.
- Cropping hides but does not remove: a Schnapp working file keeps the uncropped original. Exports (`--output`,
  `--export`) contain only the visible part. Redaction (black out, pixelate, blur) is final in every saved file;
  blurred text can sometimes be guessed back, so black out what is secret.
- `--export` refuses files that would be too costly to render (crafted files); `--ignore-limit` skips this check — use
  it only for files you trust.
- Redacting with `--annotate` or the MCP tool `annotate` is as final as in the editor: a library screenshot is
  overwritten, its old content is gone. A file from outside the library stays unchanged and still shows what was
  redacted in the new copy (`"warning": true`).

## Annotating and redacting

`schnapp --annotate=LIST FILE` reads a JSON list and applies it to FILE without a window, then saves like the editor:
a Schnapp working file in the library is updated in place; any other file (PNG, JPEG, a working file elsewhere)
stays unchanged and the result becomes a new screenshot in the library. `LIST` is a file or `-` for standard input
(at most 1 MiB).

Coordinates are pixels of the visible image. If the screenshot has a margin (*Image → Add margin* in the editor),
the margin is part of the visible image: annotations may lie in it, but `redact`, `pixelate` and `blur` only change
pixels of the screenshot — an area entirely in the margin is refused (“the area lies only in the margin”).
If the screenshot has an output scale (*Image → Image size…*), coordinates stay in pixels of the full view: the
`width` and `height` that `library_read`, `library_search` and `--annotate` report. `library_read`, `--annotate`,
`export` and `--export --json` then also report `scale` (the percentage). Exported, copied or printed pictures — and
the working file itself when opened as a plain picture — have the scaled size. `scale` is the stored percentage;
very large screenshots are limited to 32768 pixels per side and 2^28 pixels, so compute the factor as exported width
divided by the `width` of `library_read` (with image effects: divided by `effect_size[0]`), or simply read the
screenshot with `library_read` and annotate in its pixels.
Image effects (*Image → Border*, *Rounded corners*, *Drop shadow*) also apply only to the outside: `library_read`
returns the view without them, but an exported picture is larger by the border and the shadow. `export` and
`--export --json` then report `offset` `[x, y]` and `effect_size` `[w, h]` (both at 100 %), so a point of an exported
file maps to `x × effect_size[0] / width - offset[0]` and `y × effect_size[1] / height - offset[1]`, where `width` and
`height` are the size of the exported file (without a size limit this is about `point / (scale / 100) - offset`; each
axis is rounded on its own). Both fields appear whenever a border or shadow makes the file larger than the view, also
with `offset` `[0, 0]`. `annotate` sets no effects.

```json
{"annotations":[
  {"type":"arrow","from":[40,40],"to":[200,120]},
  {"type":"highlight","from":[20,60],"to":[180,60]},
  {"type":"rect","from":[220,100],"to":[420,180],"color":"#2F6FDB","fill":"#2F6FDB40","width":6},
  {"type":"text","at":[220,200],"text":"Click here","size":24},
  {"type":"step","at":[200,90]},
  {"type":"redact","from":[10,300],"to":[300,330]},
  {"type":"pixelate","from":[10,340],"to":[300,400]},
  {"type":"blur","from":[10,410],"to":[300,440]},
  {"type":"redact","from":[320,300],"to":[380,340],"shape":"ellipse"},
  {"type":"pixelate","points":[[400,300],[470,310],[450,380],[390,360]]}
]}
```

| `type` | Keys (required **bold**) |
|---|---|
| `arrow` | **`from`**, **`to`**, `color`, `width`, `start_head` (head at `from`, default `none`), `end_head` (head at `to`, default `triangle`); heads: `triangle`, `narrow`, `notched`, `open`, `half`, `dot`, `diamond`, `square`, `bar`, `none` (both `none`: a plain line); `line_style`: `solid` (default), `dashed`, `dotted` (heads stay solid) |
| `freehand` | **`points`** (2 to 4096 points `[x, y]`, taken as given and rounded to 1/100 pixel; at least two must differ after rounding), `color`, `width`, `line_style` — a free line with round ends and joins |
| `highlight` | **`from`**, **`to`** or **`points`** (a free highlighter; not both), `color` (default yellow `#FFE628`), `width` (default 20, larger on large screenshots), `line_style` — a highlighter stroke: the colour multiplies the image below, so dark text stays dark |
| `rect` | **`from`**, **`to`** (opposite corners), `color` (line), `fill`, `width`, `line_style` (`solid`, `dashed`, `dotted`) |
| `ellipse` | same keys as `rect`: the ellipse inside the rectangle `from`–`to` (equal sides: a circle) |
| `polygon` | **`points`** (3 to 1024 corners `[x, y]`, taken as given and rounded to 1/100 pixel; after rounding at least three must differ and not all lie on one straight line; the last joins the first), `color` (line; may be `none`, but not together with no `fill`), `fill`, `width`, `line_style` — a closed shape, filled by the nonzero winding rule (sides may cross), with mitred corners (bevelled where the mitre would reach more than 4 times half the line width); defaults as for `rect`; makes the file format version 13 |
| `text` | **`at`** (top left), **`text`** (`\n` for a new line), `size`, `color` (letters), `fill` (label), `font`, `bold`, `italic`, `underline`, `strikethrough`, `align` (`left`, `center`, `right`), `tip` (makes a speech bubble: a point the label points at, same coordinates as `at`), `width` (a text field of this fixed width: lines wrap at spaces and the height grows; without it the text is free and only `\n` breaks lines) |
| `step` | **`at`** (centre), `color`, `radius` — the number is the next free one |
| `spotlight` | **`from`**, **`to`** (corners of the bright area), `shape` (`rectangle`, `rounded`, `ellipse`; default `rectangle`), `fill` (darkens everything outside the area; default black at 50 %), `color`, `width`, `line_style` (outline of the area; default none, `width` and `line_style` need `color`; `color` may be `none`); the area needs a width and a height; no `shadow` |
| `stamp` | **`at`** (centre), **`stamp`** (`check`, `cross`, `warning`, `info`, `question`, `exclamation`, `star`, `plus`, `minus`, `heart`, `idea`, `flag`), `size` (edge length, default 48, larger on large screenshots), `color` (symbol), `fill` (badge; `none`: the symbol alone) — defaults are the symbol's own colours, e.g. a white check on green |
| `redact`, `pixelate`, `blur` | **`from`**, **`to`** with `shape` (`rect`, the default, or `ellipse` inside the rectangle; `rectangle` is the same as `rect`), or **`points`** instead (a closed polygon of 3 to 4096 points `[x, y]`, inside by the nonzero winding rule; not together with `from`, `to` or `shape`) — overwrites the pixels for good, with an ellipse every pixel whose centre lies inside it, with a polygon every pixel whose centre lies inside the polygon **after its points are rounded to 1/100 pixel** (a right edge at 20.5049 acts as 20.50; a centre exactly on the outline counts on left and top edges, not on right and bottom edges), exactly as the editor's *Area* tool does (also across a squeezed seam: the hidden strip between two visible parts of the shape is redacted too, a shape that only touches the seam leaves it alone). The minimum size is measured on the bounding rectangle: an area too narrow to pixelate or blur (under 8 pixels) is blacked out. A polygon that would need too many points in the original (many seams under a zigzag) is refused (“too complex”), so is a shape that holds no pixel centre (“contains no pixel centre”), and so is a list whose shapes together would cost too much work (“too costly”: each polygon edge counts the rows it spans, and for `pixelate` and `blur` every shape other than a plain rectangle also counts an eighth of the pixels of its bounding rectangle inside the image; a zigzag of 4096 points over the full height of a tall screenshot counts about 4096 × height, at most about 268 million in one list). `blur` uses only the pixels inside the area, but blurred text can sometimes be guessed back: use `redact` for secrets |

`arrow`, `highlight`, `freehand`, `rect`, `ellipse`, `polygon`, `text`, `step` and `stamp` also take `shadow`: `true` for the default drop shadow (light from the top left,
shadow down and to the right, soft, black), `false` for none, or an object with any of `angle` (direction the
light comes from, degrees, 0 = from the right, counter-clockwise, default 135), `distance` (0 to 1000, default 6),
`softness` (blur radius, 0 to 200, default 8; both in pixels and, like widths, larger on large screenshots) and `color`
(`#RRGGBB` or `#RRGGBBAA`).

`arrow` (also a plain line), `freehand`, `text` and `step` also take `border`: an outline of this colour around the
whole shape (line and heads, the label or speech bubble, the circle), below it; `border_width` sets its width in
pixels of the visible image (at least 0.01, at most 16, larger on large screenshots), without it the width is automatic
(a third of the line width, a twelfth of the text size, a sixteenth of the step's diameter, at least 1).
`border_width` needs `border`; a highlighter and the other types take no outline.

`rect`, `ellipse`, `text`, `step` and `stamp` also take `rotation`: degrees clockwise about the centre of the unrotated
shape (the rectangle from `from` to `to`, the text's label, the step's circle, the stamp's area); any finite number,
stored in (-180, 180] at 1/100 degree (`270` becomes `-90`). The other keys still describe the shape unrotated; the
`tip` of a speech bubble stays at the point given. Arrows, highlighter and freehand strokes and polygons take no `rotation`: give
their points already rotated. A rotated object makes the file format version 11.

Points are `[x, y]` in pixels of the **visible** image at 100 % (the `width` and `height` that `library_read` and
`--annotate --json` report; with an output scale, not the size of an exported file), origin top
left, and must lie inside it. Colours are `#RRGGBB` or `#RRGGBBAA`; `fill` may also be `"none"`. Missing values take
the defaults of the editor: red lines, rectangles without fill, text in white on a red label, sizes that grow with
large screenshots. Unknown keys or types, keys that do not belong to the type, keys in another spelling
(`"AT"`), keys given twice and an empty list are errors. All redacted, pixelated and blurred areas of one list together may
cover at most about 134 megapixels of the original (use several lists for more).

All or nothing: if one entry is invalid (exit code 2, the message names the entry by its index from 0) or the result
would be too costly to render (exit code 1; `--ignore-limit` skips this check and saves with a warning), nothing is
saved. A list that cannot be read is exit code 1. SIGTERM, SIGINT or SIGHUP before saving stops without saving
(exit code 1); once saving has started it finishes, the result is printed and the exit code is 1. A further signal
stops at once only before saving or when saving has made no progress for 15 seconds. With `--json`:

```json
{"path":"/home/user/Pictures/schnapp/2026-11/2026-11-23_10-00-00.png","width":1920,"height":1080,"annotations":4,"redactions":2,"warning":false}
```

`path` is the file that now holds the result. `warning: true` means saved, but with a note on standard error — for
example that the original file outside the library still shows what was redacted.

## MCP server

`schnapp mcp` runs Schnapp as a Model Context Protocol server over standard input and output (newline-delimited
JSON-RPC 2.0). It opens no network socket; it talks to the desktop only over the session D-Bus (capture,
notification) and Wayland (confirmation dialog). Register it in your agent like any stdio server, with the command
`schnapp` and the single argument `mcp`. It speaks protocol revision 2026-07-28 (`server/discover`, `_meta` on every
request) and the older handshake form (`initialize`, revisions 2024-11-05 to 2025-11-25); `ping` is answered in both.
Logs go to standard error only. Requests run one at a time; while a tool runs, at most 64 further messages (8 MiB) are
held, and a request beyond that fails with `-32600`. After SIGTERM, SIGINT or SIGHUP no further request starts; a
second signal stops the server at once — only a running `annotate` save is finished first (unless it makes no
progress for 15 seconds). Arguments of every tool must use the exact key names, each at most once.

Tools (names and JSON keys are stable):

| Tool | Arguments | Needs |
|---|---|---|
| `list_screens` | — | nothing |
| `capture_screen` | `screen` (a name from `list_screens`), `all` (bool), `output` (absolute path) — without `screen` and `all`: the active monitor, or all if `[capture] screen = all` | `capture` |
| `capture_repeat` | `output` | `capture` |
| `library_search` | `tag`, `from`, `to` (RFC 3339 or `YYYY-MM-DD`), `limit` (1–50, default 20), `agents` (default true) | `library` |
| `library_read` | `path` (absolute or relative to the library) | `library` |
| `export` | `file`, `target` (absolute paths) | `library` if `file` is in the library or its preview cache |
| `annotate` | `file` (absolute path), `annotations` (the list above) | `edit`; also `library` if `file` is in the library or its preview cache |

Captures and `library_read` return `structuredContent` `{"path","width","height"}` (plus `"scale"` in percent when the
screenshot has an output scale), the same JSON as text and — with `image = yes` — the visible image as a PNG (at most
8 MiB), always at 100 % so that its pixels are the coordinates of `annotate`. `export` reports the size of the written
file and, if not 100, `scale`, and with image effects `offset` and `effect_size`. There is no overlay over MCP: picking an area needs a person.

`output` and `target` must be new files: the server never replaces an existing file (the call fails with "already
exists") and refuses targets inside the Schnapp library or its preview cache, also through a symbolic link to the
folder. A new `output` file gets mode 0600, a new `target` follows the umask. If the location of the library cannot be
determined, `output` and `export` are refused. This differs from `--output` and `--export` on the command line, which
replace an existing file.

In the Flatpak the sandbox cannot see `~/.config/schnapp/settings.ini` yet, so every call that needs consent is refused
there. Use a package for agents for now.

Consent lives only in `settings.ini` under the user's real home directory (`~/.config/schnapp/settings.ini`, home taken
from the user database). The server ignores `HOME` and `XDG_*` from its environment — the agent's client sets that
environment — and takes the settings, the library and the last area from the real home directory instead; if the
environment points elsewhere, it says so on standard error. `[library] folder` and `name` come from this file too; if
your own `XDG_CONFIG_HOME` points to another file, the settings panel saves these two keys to both files. Save also aligns a differing value in the agents' file with the one shown, but only if that value is valid; the Agents tab announces this. With a folder
that is not allowed, the server refuses a capture into the library before the confirmation dialog and says why. It
reads the file on every call and never writes it:

```ini
[agents]
# yes: agents may take screenshots
capture = no
# yes: agents may search the library and read images from it
library = no
# ask in a dialog before every capture (Allow / Deny, 60 s, then denied)
confirm = yes
# send the image itself to the agent; no: only path and size
image = yes
# yes: agents may annotate and redact files (tool annotate); redaction cannot be undone
edit = no
```

A comment must stand on a line of its own. Text after a value belongs to the value: `image = no  # …` is not a valid
value, so the line is ignored (with a warning on standard error) and the default stays in force.

`annotate` on a file outside the library leaves that file unchanged and stores the result as a new capture under
`<Pictures>/schnapp/agents/`, like a capture by an agent. **`edit` and `library` together let an agent read any image
file you can read:** it annotates the file and then reads the result from the library. Allow both only for an agent you
would also let open your files.

A call without consent fails with `isError: true` and a sentence that names the missing switch. Every capture shows a
desktop notification (urgency critical); if the notification service does not accept it, the screenshot is discarded.
Right before the next capture of the same server (after the dialog, if any) the previous notification is closed, so it does not show up in the new image; if that capture then fails or is cancelled, the previous notification is shown again. The notification is only a hint: the server knows that the service took it, not that a person saw it, and a
do-not-disturb mode may hide it. If you want to see every capture, keep `confirm = yes`. Captures without `output` go
to the library under `<Pictures>/schnapp/agents/` and are cleaned up like any capture. A capture that is cancelled
(`notifications/cancelled`, end of input, first signal) is discarded even if the image was already taken or written: the
server removes the file it has just created (in the library together with its preview and index entry). Only if that
removal fails does the answer name the file. An `export` that a signal interrupts after the target was written
completely keeps the file and says so. An `annotate` that is cancelled before saving saves nothing (`Cancelled.`);
once saving has started it finishes, and the answer is the result. Error texts to the agent are always English and never contain the user's home directory (only paths the
agent gave or got); `export` gives one sentence for every source it cannot open (missing, unreadable, not an image).

The dialog answers only to a pointer (mouse, touch or pen): "Allow" counts only when it is pressed and released after a
short lock (0.6 s) once the dialog appears and again each time it gets the focus; no key ever allows (Return, Space
and Tab cannot reach the button). Esc, "Deny" and closing the window deny. The dialog closes itself shortly after the
60 s limit, even if the server is gone. The name the agent reports about itself is shown in the dialog as unverified;
the dialog speaks the language of the server (from the real home directory).

The dialog appears only on the compositor that also takes the screenshot: before showing it, the server connects to
the Wayland socket (`WAYLAND_DISPLAY`, relative to `XDG_RUNTIME_DIR`) and checks that the process serving it owns
`org.kde.KWin` on the session bus (`DBUS_SESSION_BUS_ADDRESS`) or is its parent (`kwin_wayland_wrapper` in Plasma).
The dialog gets exactly this checked connection. If they differ, or `WAYLAND_SOCKET` is already set, nothing is
captured. An environment that points both elsewhere can only capture that other desktop, never the real one.
