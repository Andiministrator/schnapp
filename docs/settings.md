# Settings files

Schnapp keeps its settings in `$XDG_CONFIG_HOME/schnapp/` (usually `~/.config/schnapp/`):

| File | Content | Written by |
|---|---|---|
| `settings.ini` | language, capture, library, agent permissions (`[agents]`), tool bar (`[toolbar]`) | *File → Settings…*, the menu switches *Recent captures*, *Include mouse pointer* and *Tool names*, the tool bar (« / », ▾/▸), or by hand |
| `tools.ini` | the style of each tool | the editor, when a window closes |
| `styles.ini` | your own quick styles | the editor (“+” in the sidebar) |
| `colors.ini` | your own colour palettes | the editor (“⋯” and “+” below the hex field) |

The section `[toolbar]` remembers the tool bar: `names = yes` shows it with tool names and shortcuts (default `no`),
`open-select`, `open-lines`, `open-shapes`, `open-text`, `open-magnifier`, `open-redact` and `open-crop` say
whether that group is open there (default `yes`).

## Keys in `settings.ini`

Every key Schnapp reads, in the order of *File → Settings…*. A missing or invalid value means the default; an
invalid line is reported once and ignored. `yes`/`no` also accept `true`/`false`.

| Section | Key | Values | Default | Meaning |
|---|---|---|---|---|
| `[general]` | `language` | `auto` or a language code such as `de`, `pt_BR` | `auto` | language of the interface; `auto` follows the system, otherwise English |
| `[general]` | `author` | text, one line, at most 200 characters | empty | author of each new capture (*File → Properties…*); never taken from the user or login name |
| `[general]` | `copyright` | text, one line, at most 200 characters | empty | copyright notice of each new capture (*File → Properties…*) |
| `[capture]` | `screen` | `pick`, `pointer`, `all` | `pick` | `schnapp --screen`: click a monitor, take the one under the pointer, or all monitors as one image |
| `[capture]` | `open-editor` | `true`, `false` | `true` | open the editor after a capture |
| `[capture]` | `seam` | `tear`, `wave`, `zigzag` | `tear` | edge of a squeezed seam in new images |
| `[capture]` | `delay` | `0` to `60` (seconds) | `0` | wait before every capture; with a region or monitor the countdown shows after choosing it |
| `[capture]` | `cursor` | `yes`, `no` | `no` | include the mouse pointer (also *File → Include mouse pointer*) |
| `[capture]` | `scroll-input` | `portal`, `manual` | `portal` | scrolling capture (`--scroll`): Schnapp scrolls through the desktop's remote control (asks once), or you scroll yourself while Schnapp keeps capturing; without the remote control permission Schnapp falls back to `manual` |
| `[capture]` | `backend` | `auto`, `kwin`, `wlroots`, `portal` | `auto` | how Schnapp takes screenshots: `auto` picks what the desktop offers — KWin first, then the wlroots protocols, then the desktop portal. A forced backend that is missing is an error, with no fallback. This version captures through KWin, the wlroots protocols (`wlroots`: Sway, Hyprland, Labwc and others, tested with Sway; ext-image-copy-capture, otherwise wlr-screencopy; no window capture and no color picker there) or the desktop portal (`portal`: GNOME and other desktops without KWin; you choose area or window in the dialog of the desktop, and the portal leaves a copy of each screenshot in your Pictures folder, see `portal-copy`). The settings panel offers `auto` and the backends this version supports (`kwin`, `wlroots`, `portal`); a value from the file it does not support stays selectable, marked "not supported yet". `schnapp mcp` reads this key too. Features the backend lacks are greyed out (for example the scrolling capture without silent capture or layer-shell); the shortcut of a greyed out entry shows the reason in the status bar |
| `[capture]` | `portal-copy` | `ask`, `delete`, `keep` | `ask` | the desktop portal saves its own copy of every screenshot in your Pictures folder, unredacted. `ask` shows a notification with **Delete copy** and **Keep** that names the file and its folder (closing it keeps the copy; after 30 minutes the question is withdrawn and the copy stays; `schnapp mcp` keeps at most one such question open and asks again after its next capture); `delete` removes the copy right away; `keep` leaves it. Schnapp deletes only the very file the portal handed over (same file, unchanged, outside the library), and deletes it for good, not to the trash. Without a notification service Schnapp prints the path instead; if the service shows no buttons, Schnapp does not ask and names the file instead (on the command line on stderr, and as a notification when no terminal is attached; `schnapp mcp` as a notification). If `delete` cannot remove a copy, Schnapp names the copies that are left the same way. If *Delete copy* in the notification fails, the notification turns into *Copy not deleted* and names the copies that are left and their folder; `schnapp mcp` withdraws it before its next capture, like the question. Applies to `schnapp mcp` too |
| `[capture]` | `sound` | `yes`, `no` | `yes` | shutter sound for every capture into the library (needs `canberra-gtk-play`, or `pw-play`/`paplay` and a sound theme) |
| `[library]` | `bar` | `yes`, `no` | `yes` | the bar of recent captures below the image (also *View → Recent captures*) |
| `[library]` | `cleanup` | `true`, `false` | `true` | once a day, at a capture, move old captures to the trash — only captures without tags that were never edited; nothing is deleted |
| `[library]` | `cleanup-days` | `1` to `36500` | `90` | age in days from which `cleanup` moves a capture |
| `[library]` | `folder` | a folder, absolute or starting with `~/` | empty: `schnapp` in your Pictures folder | where captures are saved. Not your home folder or anything above it, not Schnapp's own data and cache folders, not the trash, also not through a symbolic link or a link without target; Schnapp checks this before the countdown or area selection, does not capture with such a folder and says why. `schnapp FILE` still opens the editor so you can fix the folder in *Settings → Library*, but without the recent captures bar, and saving fails until the folder is valid and Schnapp has been restarted (exporting and copying work). Missing folders are created for you only; an existing folder keeps its permissions. In the Flatpak the folder has to lie in an existing folder shared with Schnapp for writing (for example `flatpak override --user --filesystem=~/Documents io.github.andiministrator.Schnapp`; below a shared folder Schnapp may create it); otherwise Schnapp says so instead of saving into the sandbox, where captures would be lost. By default only `schnapp` in your Pictures folder is shared, not the Pictures folder itself. On another disk or partition than your home folder, moving to the trash and `cleanup` use the trash of that disk (`.Trash/<uid>` at its top folder if it exists with the sticky bit, otherwise `.Trash-<uid>`, created for you only), as file managers do (if the folder is itself the top folder of that disk, the trash lies inside it and the library ignores it); in the Flatpak moving to the trash and `cleanup` go through the desktop's trash portal (`org.freedesktop.portal.Trash`); if it is missing or refuses, the capture stays where it is and Schnapp says so. The portal refuses every file while `~/.local/share/Trash` is not private to you (permissions 0700; fix with `chmod 700 ~/.local/share/Trash`). In the Flatpak a capture you cannot write to (permissions 0444, or a folder shared read-only with `:ro`) cannot be moved to the trash, because the portal needs the file open for writing; it stays where it is and Schnapp says so. If the portal is missing, does not answer or refuses, `cleanup` stops asking it for the rest of that run. Without write access to its top folder (for example a network share mounted as root), or if that top folder or its trash is writable for other users (some mount options, such as `umask=000` or ntfs without `uid`/`umask`, show every folder as writable for all), a capture cannot be moved to the trash and stays where it is; Schnapp says why. Each folder has its own library index: after a change the library shows the captures of the new folder, older captures stay where they are, and switching back brings them back. If the folder is your Pictures folder itself, `cleanup` also counts older Schnapp working files there that have no tags and were never edited, and Schnapp never deletes the copy of the desktop portal there (see `portal-copy`). Applies from the next capture; an editor that is already open keeps saving new captures to the old folder until Schnapp restarts |
| `[library]` | `name` | a pattern, see below | `{year}-{month}/{date}_{time}` | file name of a new capture, relative to `folder`. Placeholders: `{year}`, `{month}`, `{day}`, `{hour}`, `{minute}`, `{second}`, `{date}` (`2026-12-11`), `{time}` (`14-35-12`), all in local time, and `{n}`, a counter (file name only). `{screen}` is the monitor (such as `DP-1`), `{window}` the window title and `{app}` the program of the window (the name of its desktop file without folder and `.desktop`, otherwise its window class). `{screen}` stays empty for window captures and for all monitors at once. `{window}` and `{app}` are filled only for window captures under KDE; elsewhere they are empty. Runs of spaces in the name become one space, in every pattern, also in older patterns with double or non-breaking spaces. An empty placeholder is left out: spaces at the edges and double spaces go, an empty folder level is dropped, and an empty file name becomes `capture`. In the inserted text, invisible format characters (such as a soft hyphen) are dropped; `/`, `\`, control characters, the characters `< > : " | ? *` that FAT, exFAT, NTFS and SMB refuse in names, `$` and the backtick become spaces; dots and spaces at the edges are dropped, and the text is cut to 32 bytes (`{screen}`), 60 (`{window}`) or 40 (`{app}`). No part of the name starts with a dot or a hyphen. A first folder that comes out as `agents`, in any letter case, gets a `_` in front, and so does a folder that would make the path the `agents` folder of the default library (`schnapp/agents/` when `folder` lies above it, in any letter case). Window titles can contain private text, such as the subject of a mail, and the file name shows it to anyone who sees the file; the title and program go only into the name, never into the metadata of the file. `/` makes subfolders; the pattern has at most four parts, subfolders and file name together, each at most 200 bytes and short enough that the file name stays at most 245 bytes (room for the trash). A trailing `.png` is dropped. Not allowed: unknown placeholders, a single `{` or `}`, `\`, control characters and invisible format characters (such as U+202E), text that is not valid UTF-8, `/` at the start or end, empty parts, parts that start or end with a space, parts starting with `.` or `-`, `agents` as the first folder (in any letter case). Without `{n}`, a name that exists gets `-2`, `-3` … up to `-10000`; after that a capture with the same name cannot be saved, so a fixed name without placeholders holds at most 10 000 captures per folder; `{n}` starts after the highest number already used in that folder, so gaps are not filled; after deleting the highest number it is used again, and with a time in the file name `{n}` counts only within that time (the preview in the settings panel shows 1). Agents save below `agents/` with the same pattern. Applies from the next capture. Example: `Screenshots {date}/{time}` |
| `[agents]` | `capture` | `yes`, `no` | `no` | agents may take captures (`schnapp mcp`, see [agents.md](agents.md)) |
| `[agents]` | `confirm` | `yes`, `no` | `yes` | ask before every capture by an agent |
| `[agents]` | `image` | `yes`, `no` | `yes` | agents get the image, not only its path |
| `[agents]` | `library` | `yes`, `no` | `no` | agents may search and read the library |
| `[agents]` | `edit` | `yes`, `no` | `no` | agents may annotate and redact |
| `[toolbar]` | `names` | `yes`, `no` | `no` | tool bar with names and shortcuts |
| `[toolbar]` | `open-select`, `open-lines`, `open-shapes`, `open-text`, `open-magnifier`, `open-redact`, `open-crop` | `yes`, `no` | `yes` | whether that group is open in the tool bar with names |

## Export and import

*File → Settings…* has two buttons at the bottom of the tab column (they are left out in a very low window): **Export…** writes all four files into one settings archive,
**Import…** reads one back. Use it to move to another computer or to pass on your palettes and styles.

The archive is a JSON file (suggested name `schnapp-settings.json`, at most 1 MiB):

```json
{
  "format": "schnapp-settings",
  "version": 1,
  "files": {
    "settings.ini": "…",
    "tools.ini": "…",
    "styles.ini": "…",
    "colors.ini": "…"
  }
}
```

Each file is stored as text, exactly as it is on disk; a missing file is left out. The archive holds no paths, user or
computer names (the settings files contain none). The export includes the agent permissions of `settings.ini`. It is
not written into the settings folder itself or into the library. If the chosen name has no extension, `.json` is
added, and an existing file of that name is not replaced silently.

**Import** checks the whole archive first: every file must be accepted by its reader without a warning (an unknown key, an
invalid value — so an archive from a newer version with new keys is refused as a whole), otherwise nothing is imported and the panel names the file and the reason. Names in `files` that this
version does not know are skipped, and the preview says so. Before anything is written, the panel shows for each file
whether it is *replaced*, *unchanged* or *not in the archive* (then it stays as it is).

**Agent permissions** (`[agents]`) are never taken over silently: if the archive's permissions differ from yours, the
preview lists them key by key (old → new) with a box *Also import agent permissions*, off by default. Without it your
own permissions stay, also in the imported `settings.ini`. With the box ticked, **Import** reacts only to a mouse click,
and only after a short pause that starts again when you tick the box or the window gets the focus (like the agent
dialog); without it, Enter works as well. The box only works when the whole list of permissions is visible; in a
small window, make it larger. Esc closes the preview. If the settings file that `schnapp mcp` reads lies elsewhere,
the preview says that it is written as well.

The export first saves the tool styles of the open window (otherwise `tools.ini` is only written when a window
closes). A settings file of yours that its reader warns about (an unknown key, an invalid value) is not exported: the
panel names it, fix it first. An import replaces such a file of yours (and keeps the old one as a backup); invalid
agent permissions of yours count as the defaults (off, except `confirm` and `image`). If another window changes the
settings while the preview is open, *Import*
shows the new preview instead of writing, with the agent box switched off again. Other open windows may later write their own tool styles or quick styles
again.

Every replaced file is first copied to `<file>.vor-import` next to it (an older copy is overwritten; for a symbolic
link, next to its target). If writing one
file fails, the files already replaced are restored. Palettes, quick styles and tool styles take effect in the open
window at once; the language and the values that are read at start-up apply from the next window.

Import and export are only available in the settings panel: neither the MCP server (`schnapp mcp`) nor the command
line can write settings.
