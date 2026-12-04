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
