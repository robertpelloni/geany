# Deployment Instructions

*This file will contain the latest detailed deployment and build instructions.*

## Current Geany (C/GTK)
Standard Autotools or Meson build.
```bash
./autogen.sh
./configure
make
sudo make install
```
Or via meson:
```bash
meson setup build
ninja -C build
```

## Upcoming Architectures
- **C++ Refactor**: Instructions will be updated as the build system is modified to support modern C++.
- **Go Port (`geany-go`)**: `go build` / `go run`.
- **Submodule UIs**: Specific build instructions for Qt6, Qt4, and custom GTK builds will be added here once integrated.

## Native UI Submodule Build Instructions

### bobgui (GTK)
```bash
cd subprojects/bobgui
./autogen.sh
make -j$(nproc)
```

### bobui (Qt6)
```bash
cd subprojects/bobui
cmake -S . -B build -G "Ninja"
cmake --build build
```

### btk (Qt4/CopperSpice)
```bash
cd subprojects/btk
cmake -S . -B build -G "Ninja"
cmake --build build
## bobui (Qt6) Signal Bridge Mapping
The native Qt6 layer owns the QObjects and emits; `geany-go/ui/bobui`
owns the routing through `Window.DispatchSignal`, so each Qt signal
lands on exactly one tested model op. The C++ side forwards only — it
never mutates document state directly.

| Qt6 signal | Forwarded as | Model op |
|---|---|---|
| `QTabWidget::currentChanged` | `SignalTabChanged` + tab index | `SetActiveDocument` (fail-closed on bad index, strip syncs) |
| `QTextDocument::contentsChanged` | `SignalTextChanged` | `RefreshSummary` + `RefreshSelection` + `RefreshPosition` |
| `QTextCursor::positionChanged` | `SignalCursorMoved` + byte offset | clamped `SetCursorPos` + `RefreshPosition` |

Unknown kinds, nil windows, missing documents, and backend-less
buffers report `false` with nothing changed; cursor offsets clamp into
the buffer. A scripted mock emitter (`ui/bobui/signals_session_test.go`)
replays native sessions through the bridge to prove model convergence.
All three toolkits implement this contract in their own
bridge file (`ui/bobui/signals.go`, `ui/bobgui/signals.go`,
`ui/btk/signals.go`) with per-toolkit source signals: Qt6
`currentChanged`/`contentsChanged`/`positionChanged` on bobui,
GTK `switch-page`/`changed`/`mark-set` on bobgui, CopperSpice
`currentChanged`/`contentsChanged`/`positionChanged` on btk.
## Submodule Dependencies
Before building, ensure all UI submodules are pulled and initialized correctly:
```bash
git submodule update --init --recursive
```

## Dashboard `[dashboard]` Config Keys
The single unified dashboard (`geany-go/ui/dashboard.go`) reads one key per
control from the `[dashboard]` section through `ApplyConfigMetrics`, which
accepts the same `GetString(section, key, fallback)` shape as
`config.Manager`. Each key is the control's item ID; the value is
`enabled` by default. Any of `disabled`, `off`, `0`, or `false`
(case-insensitive, surrounding whitespace ignored) withholds that control,
and the dashboard reports it as disabled with the exact key to re-enable.

```ini
[dashboard]
# Withhold two secondary Tools controls; everything else stays enabled.
hex-view=disabled
plugin-list=off
# Re-enable with any non-withholding value (or delete the key):
# hex-view=enabled
```

## `[shortcuts]` Config Keys
The Shortcut Mapper backend (`geany-go/keybindings`) persists one key
per action ID under the `[shortcuts]` section through
`SaveToConfig`/`LoadFromConfig`, which accept the same
`SetString`/`GetString` shape as `config.Manager`. Values use the same
spelling rules as the mapper (`Ctrl+Shift+F` and `shift+ctrl+f` are the
same shortcut); an empty value unbinds the action. Unknown keys are
ignored and missing keys keep their current shortcut, so partial files
never wipe the table.

```ini
[shortcuts]
# Rebind Find in Files; unbind Go to Line:
find-in-files=Ctrl+Alt+F
goto-line=
```

Key inventory (action ID → command): `find-next`, `find-prev`, `find-next-selected`, `find-prev-selected`,
`find-dialog`, `replace-dialog`, `find-in-files`, `mark-all`,
`goto-line`, `goto-matching-brace`, `save`, `save-copy-as`, `compare-documents`,
`toggle-bookmark`, `next-bookmark`, `prev-bookmark`, `clear-bookmarks`, `remove-bookmarked-lines`,
`copy-bookmarked-lines`, `cut-bookmarked-lines`, `paste-bookmarked-lines`, `toggle-document-map`, `show-whitespace`, `show-end-of-line`, `show-indent-guide`, `show-line-numbers`, `toggle-word-wrap`, `zoom-in`, `zoom-out`, `restore-zoom`, `toggle-full-screen`, `always-on-top`, `save-all`, `save-as`, `close`,
`close-all`, `close-others`, `close-left`, `close-right`, `clear-recent-files`, `reload`, `replace-all`, `hide-lines`, `show-all-lines`, `start-macro-recording`,
`stop-macro-recording`, `play-macro`, `inverse-bookmark`, `compare-next-change`,
`compare-prev-change`, `clear-compare`, `synchronize-scrolling`, `next-tab`,
`previous-tab`, `hex-view`. Delete the section to restore
shipped defaults via `ResetAll`.

Key inventory (item ID → control): `line-sort`, `line-duplicate`,
`line-delete`, `blank-trim`, `line-join`, `line-split` (Edit);
`find-next`, `replace-all`, `mark-all`, `bookmark-marked` (Search);
`multiline-tabs`, `document-map`, `sync-scroll`, `style-configurator`
(View); `recent-restore`, `recent-open-all`, `save-copy-as`,
`session-restore` (Session); `find-in-files`, `compare-diff`, `hex-view`,
`encoding-detect`, `plugin-list` (Tools); `config-metrics`,
`reset-theme` (Settings). Unknown keys are ignored; missing keys default
to `enabled`.
