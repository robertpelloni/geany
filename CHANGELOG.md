# Changelog

All notable changes to this project will be documented in this file.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]
- C port: `utils.CommonPrefix` (faithful byte-wise `utils_strv_find_common_prefix` port with `TestCommonPrefix` incl. empty/singleton/mismatch rows). Implemented-unverified pending shell recovery.
- C port: `utils.Initials` (faithful `utils_get_initials` word-initial port with `TestInitials` incl. hyphen/whitespace/multibyte/invalid rows; NFC step documented as diverged). Implemented-unverified pending shell recovery.
- C port: `utils.MiddleTruncate` (faithful `utils_str_middle_truncate` rune port with `TestMiddleTruncate` incl. multibyte + invalid-UTF-8 rows). Implemented-unverified pending shell recovery.
- Native event subscriptions on bobgui/bobui/btk (`Window.SubscribeEvents` routing tab/cursor/theme dispatcher events onto tested model ops with malformed-payload no-ops; `events_test.go` per adapter). Implemented-unverified pending shell recovery. Integration boxes verified by read (bobui schema conformance begun-and-wired; bobgui funneling begun, completion open).
- Engine paged large-file reader (`PagedFile` bounded windows, clamped `ReadAt`, `Page`/`PageCount` progress, idempotent `Close`; `pagedfile_test.go` incl. reassembly + empty-file proofs; true mmap still open). Implemented-unverified pending shell recovery.
- bobui mock native session (`mockNativeWindow` replaying opens/clicks/edits/cursor parks through `DispatchSignal` with a convergence test; Go-side harness, C++ side still needs a toolchain). Implemented-unverified pending shell recovery.
- Plugin dynamic loading (`Manager.Load` with injectable `SymbolOpener`, `DefaultPluginSymbol`, build-tagged `defaultOpener` for linux/darwin/freebsd vs stub platforms; `loader_test.go` incl. portable default-opener miss). Implemented-unverified pending shell recovery.
- Project FFI bridge (`GeanyGo_Project_Create/Open/Close` declarations in `src/Application_C_Bridge.h` + `Application::CreateProject/OpenProject/CloseProject` forwarders; signature-audited, needs a C++ compile check). Implemented-unverified pending shell recovery.
- GTK + CopperSpice signal bridges (`SignalKind/Signal/DispatchSignal` in `ui/bobgui/signals.go` + `ui/btk/signals.go`, mirroring the bobui contract; `signals_test.go` per adapter). Implemented-unverified pending shell recovery.
- bobui Qt6 signal bridge (`SignalKind/Signal/DispatchSignal` routing tab/text/cursor signals onto tested model ops; `signals_test.go`) plus DEPLOY signal-mapping table. Implemented-unverified pending shell recovery.
- Tab-strip lifecycle sync on bobgui/bobui/btk (`TabWidget.SetActiveTab/ActiveTab/Titles`, `Window.SyncTabsWithDocuments` hooked into all close ops + `SetActiveDocument`; `tab_sync_test.go` per adapter incl. ghost-heal). Implemented-unverified pending shell recovery.
- Dashboard settings panel on bobgui/bobui/btk (`Window.DashboardSettingsPanel` snapshotting the Settings rows with live enabled state, copy-safe; `TestDashboardSettingsPanel` per adapter incl. withhold reflection). Implemented-unverified pending shell recovery.
- Dashboard config metrics wiring on bobgui/bobui/btk (`Window.ApplyDashboardConfig` applying `[dashboard]` keys to the window surface with withheld counts, `DashboardHexView` Tools probe; `dashboard_config_test.go` withhold/re-enable roundtrips with Validate proof). Implemented-unverified pending shell recovery.
- Tools > Hex View on bobgui/bobui/btk (window-owned `Open/Close/IsOpen/HexDump/SetByteActiveDocument` over `editor.HexView`, unified Tools menu with live `hex-view` label, unbound `hex-view` keybinding) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- File > Close Others/Left/Right on bobgui/bobui/btk (existing `CloseOtherDocuments`/`CloseLeftDocuments`/`CloseRightDocuments` model ops surfaced in the File menu with live mapper labels, three unbound keybindings) with per-adapter menu roundtrips. Implemented-unverified pending shell recovery.
- Compare render rows on bobgui/bobui/btk (`CompareRenderRow` left/right cells + changed/current flags, `Window.RenderCompareRows` snapshot for native side-by-side panes) with per-adapter render roundtrips. Implemented-unverified pending shell recovery.
- Compare view stays truthful across closes/reloads on bobgui/bobui/btk (re-diff while a comparable pair remains, hide otherwise) with per-adapter refresh roundtrips. Implemented-unverified pending shell recovery.
- File > Empty Recent Files List on bobgui/bobui/btk (change-reporting `ClearRecentHistory` over the recent-files history, unbound keybinding) with per-adapter menu roundtrips. Implemented-unverified pending shell recovery.
- Search > Clear Active Compare on bobgui/bobui/btk (existing `HideCompareDocuments` surfaced with the N++ plugin label, unbound keybinding) with per-adapter menu roundtrips. Implemented-unverified pending shell recovery.
- Search-menu shortcut dispatch tests on bobgui/bobui/btk (`TestSearchMenuInvokeShortcut`: F3 dispatch, miss guards, submitted-pattern end-to-end, remap round-trip). Implemented-unverified pending shell recovery.
- Edit > Copy/Cut/Paste Selection on bobgui/bobui/btk (selection copy/cut into the in-memory clipboard, verbatim paste at the caret) with per-adapter clipboard roundtrips. Implemented-unverified pending shell recovery.
- Compare side-by-side view on bobgui/bobui/btk (shared `ui.CompareView` script/cursor/visibility backend, per-adapter `Show/Hide/Next/PreviousCompare` ops with `CompareRows` snapshot, Search menu Next/Previous Difference items with new unbound keybindings) with shared-model and per-adapter roundtrips. Verified: `go test -count=1` green on `ui`, `keybindings`, all three adapters.
- Compare Documents on bobgui/bobui/btk (`Window.CompareActiveDocumentWithNext` diffing the active doc against the next tab through `editor.DiffLines`, Search menu item with the shipped Alt+D label) with per-adapter roundtrips. Verified: `go test -count=1` green on all three adapters (pushed as b9e251d37).
- Doc sync (read-verified, no live tests): TODO Phase-4 bookmark + Hide-Lines and Phase-3 encoding boxes checked — `editor/bookmarks.go` BookmarkManager/HiddenLineManager + per-adapter view/menu wiring, `engine/encoding.go` BOM-first DetectEncoding + codec wiring. CDP `:9222/json/list` verified reachable (200, Chat — Bobbi tab present, not driven). Shell still blocked, so no tests, sync, crawl, sweep, commits/pushes.
- Test-triage fixes verified live (shell recovered via escalated approval): closed truncated `geany-go/ui/finddialog_test.go`, fixed inverted read-only assertion in `TestDocumentRenameTo`, made clipboard directory assertions Windows-safe via `filepath.Dir`, updated `TestSearchMenuItems` to the 17-item Select-and-Find menu, fixed `TestZoomControls` to match the `Menu.Invoke` existence contract. Verified: `go test` green across `editor/ui/bobgui/bobui/btk/search/session/keybindings/engine/textfx` plus 23 non-cgo packages; root `geany-go` + `scintilla` cgo still fails environmentally (gcc output parse). No commits/pushes — tree holds unrelated `variants/` deletions + submodule dirt for Robert's review.
- Del-key forward delete on bobgui/bobui/btk (`Document.DeleteForwardChar` deleting the selection or the rune at the caret with \r\n-pair handling, per-adapter `Window.DeleteForwardCharActiveDocument` with full readout refresh; no menu item or keybinding — Del is a native key) with editor unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Find in Files dialog fields plus Search menu item on bobgui/bobui/btk (`ui.FindDialog` gains `Directory` + `Extensions`, `Window.FindInFilesFromDialog` reads all dialog state with the shipped Ctrl+Shift+F shortcut now bound to a "Find in Files" menu item) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- File > New untitled document on bobgui/bobui/btk (per-adapter `Window.NewUntitledDocument` registering a path-less `editor.Document` with a native-supplied backend — nil backends register backend-less — and refreshing all three readouts without stealing the active tab; no menu item until the native layer supplies backends) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Next/Previous Tab navigation on bobgui/bobui/btk (per-adapter `Window.NextTab`/`PreviousTab` in new `tab.go` cycling the active tab with wraparound and readout follow, View menu items with live labels, shipped `next-tab` Ctrl+Tab + `previous-tab` Ctrl+Shift+Tab keybindings) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Active-tab model plus Close to the Left/Right on bobgui/bobui/btk (window-owned `activeDoc` index with `SetActiveDocument` + `ActiveDocumentIndex` probe and stale-index clamping in `GetActiveDocument`; all close ops honor and normalize it; new `CloseLeftDocuments`/`CloseRightDocuments` completing the File > Close Multiple family with tab-context precedent — no menu items, no keybindings) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Synchronize Scrolling on bobgui/bobui/btk (window-owned `ui.SyncedScrollGroup` installed by `NewWindow`, per-adapter `ToggleSynchronizedScrolling` + `IsSynchronizedScrollingEnabled`, View menu item with live label, unbound `synchronize-scrolling` keybinding) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Find in Files window wiring on bobgui/bobui/btk (per-adapter `Window.FindInFilesFromDialog` running the dialog pattern/flags through `search.Engine.FindInFiles` with no extension filter or caps, storing hits in the new window-owned `searchResults`, plus copy-safe `Window.SearchResults` accessor as the model half of the Search Results window; no menu item until the native layer supplies the root directory; `find-in-files` keybinding and DEPLOY row already shipped) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Inverse Bookmark on bobgui/bobui/btk (new `BookmarkManager.InverseBookmarks` flipping marks across 1..lineCount and dropping stale above-count marks, `Document.InverseBookmarks` counting lines from backend text, per-adapter `Window.InverseBookmarksActiveDocument`, Search menu item with live label, unbound `inverse-bookmark` keybinding) with `editor` unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Macro menu UI wiring on bobgui/bobui/btk (window-owned `macroEngine` installed by `NewWindow` with the `applyMacroAction` caret-splice playback executor, per-adapter `StartMacroRecording`/`RecordMacroText`/`StopMacroRecording`/`PlayMacro`/`IsRecordingMacro` ops, Macro menu with Start Recording/Stop Recording/Playback carrying live mapper shortcuts, shipped `start-macro-recording` Ctrl+Shift+R + `play-macro` Ctrl+Shift+P with `stop-macro-recording` unbound; key-press/command actions and backend-less buffers fail playback closed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Window chrome toggles on bobgui/bobui/btk (new window-owned `fullscreen`/`alwaysOnTop` flags with per-adapter `ToggleFullScreen`/`IsFullScreen` + `ToggleAlwaysOnTop`/`IsAlwaysOnTop`, View menu gains Toggle Full Screen (F11) and Always on Top, two keybindings with one shipped) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Zoom controls on bobgui/bobui/btk (new window-owned `zoomLevel` point state clamped to Scintilla's -10..+20 with per-adapter `ZoomIn`/`ZoomOut`/`RestoreDefaultZoom` + `ZoomLevel` probe, View menu gains Zoom In, Zoom Out, Restore Default Zoom, three unbound keybindings) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Word Wrap surfacing on bobgui/bobui/btk (new window-owned `wordWrap` flag with per-adapter `ToggleWordWrap` + `IsWordWrapEnabled`, View menu gains Word Wrap, unbound `toggle-word-wrap` keybinding) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Show Symbol toggles on bobgui/bobui/btk (new window-owned whitespace/EOL/indent-guide/line-numbers flags with per-adapter `ToggleShow*/IsShowing*` ops, View menu gains Show Whitespace, Show End of Line, Show Indent Guide, Show Line Numbers, four unbound keybindings) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Document Map surfacing on bobgui/bobui/btk (new window-owned `ui.DocumentMap` backend installed by `NewWindow`, per-adapter `Window.ToggleDocumentMap` + `IsDocumentMapVisible`, View menu gains Document Map, unbound `toggle-document-map` keybinding) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Rename on bobgui/bobui/btk (new `Document.RenameTo` in `editor/document_io.go` writing the buffer to the new path with Save BOM rules, removing the original, and re-pointing FileName/BaseName with clean Changed; per-adapter `Window.RenameActiveDocument` model op with Save-identical encoding, untitled/read-only fail-closed; deliberately no menu item until the native rename dialog exists) with `editor` unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Select and Find Next/Previous on bobgui/bobui/btk (new per-adapter `Window.FindNextSelected/FindPreviousSelectedActiveDocument` using the normalized selection as the pattern with from-selection-end / before-selection-start bounds, `FindNext/PreviousSelectedFromDialog` delegates carrying dialog flags, Search menu items with shipped `find-next-selected` Ctrl+F3 and `find-prev-selected` Ctrl+Shift+F3 shortcuts) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Go to Matching Brace on bobgui/bobui/btk (new `editor.MatchBrace` byte-offset bracket matcher with same-pair nesting depth plus `Document.GotoMatchingBrace`, per-adapter `Window.GotoMatchingBraceActiveDocument`, Search menu item with shipped `goto-matching-brace` Ctrl+B shortcut) with `editor` unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- In-memory clipboard with Copy to Clipboard path items + Paste Special on bobgui/bobui/btk (new per-window `clipboard`/`hasClipboard` state in each `application.go`, `ClipboardText` probe, `Window.CopyFullPath/Filename/DirectoryPathActiveDocument` via `filepath`, and `Window.PasteSpecialActiveDocument` Base64-decode spliced at the clamped caret with caret parking, all four Edit menu items, all three readouts refreshed on paste) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Comment/Uncomment Lines on bobgui/bobui/btk (new `textfx.CommentLines`/`UncommentLines` line-start prefix ops, per-adapter `commentPrefix` resolved from the filetype registry plus `Window.CommentActiveDocument` + `Window.UncommentActiveDocument` with unknown-type fail-closed, Edit menu items, all readouts refreshed) with `textfx` unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Begin/End Select on bobgui/bobui/btk (new `Document.SelectAnchor`/`HasSelectAnchor` anchor state with `BeginSelect` arming and `EndSelect` anchor-to-caret selection in `editor/caret.go`, `Window.BeginSelectActiveDocument` + `Window.EndSelectActiveDocument` per adapter, Edit menu items, selection/position readouts refreshed) with `editor` unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Indent/Outdent Lines on bobgui/bobui/btk (new `textfx.IndentLines` one-tab-per-line and `textfx.OutdentLines` tab-or-up-to-4-spaces with `indentUnit`/`tabWidth` fixed defaults, `Window.IndentActiveDocument` + `Window.OutdentActiveDocument`, Edit menu items, all readouts refreshed) with `textfx` unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Convert Case Invert + Random on bobgui/bobui/btk (new `textfx.ToInvertCase` case-swap and seeded `textfx.ToRandomCase`, `Window.ConvertCaseInvertActiveDocument` + `Window.ConvertCaseRandomActiveDocument` with clock seeding, Edit menu iNVERT/ranDoM items, all readouts refreshed) with `textfx` unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- JoinLines caret fix on bobgui/bobui/btk (`JoinLinesActiveDocument` joins from the caret line on empty selection, so last-line join reports false with text untouched) with per-adapter roundtrips. Verified: `go test ./ui/...` passes.
- Test repairs: `ui/btk` session `Fatalf` arity, sentence-case menu expectation (`Hello world` per `ToSentenceCase`), and `engine` codec test directory creation. Verified: full `go test` passes excluding environmental `scintilla`/root cgo.
- Find in Files backend (`Engine.FindInFiles` over a directory tree with `FileHit` path/line/rune-column/line-text results, extension filtering, maxFiles/maxHits caps, `.git`/binary/unreadable skips, stable ordering) with `findinfiles_test.go` roundtrips. Implemented-unverified pending shell recovery.
- EOL Conversion backend (`engine.ConvertLineEndings` LF/CRLF/CR with mixed-input normalization plus `DetectLineEndingStyle` first-break detection) with direction/identity/detection roundtrips. Implemented-unverified pending shell recovery.
- View > Summary backend (`editor.Summarize` byte/rune/word/line tallies plus `Document.Summary()` with nil guards) with table and document roundtrips. Implemented-unverified pending shell recovery.
- BOM-aware UTF decoding (`engine.DecodeToUTF8` for UTF-8/16/32 with U+FFFD handling and byte-preserving unknown passthrough) with per-encoding and degenerate-input roundtrips. Implemented-unverified pending shell recovery.
- Open/save codec wiring (`engine.ReadDecoded` BOM-sniffing open plus `EncodeToBytes`/`WriteEncodedFile` save path) with open and round-trip tests. Implemented-unverified pending shell recovery.
- Document open wiring (`editor.OpenDecoded` recording detected `Encoding`/`HasBOM` and loading decoded text into the backend) with codec and error-path tests. Implemented-unverified pending shell recovery.
- File > Open and Edit-menu EOL bindings (`Document.ConvertLineEndings` plus per-adapter `OpenDecodedFile`/`ConvertActiveLineEndings`/`AddEOLConversionMenu`) with conversion and menu roundtrips. Implemented-unverified pending shell recovery.
- Shortcut Mapper backend (`keybindings.Manager` with shipped defaults, shortcut normalization, conflict mapping, reset paths) with normalization and conflict roundtrips. Implemented-unverified pending shell recovery.
- Shortcut Mapper UI surfacing on bobgui/bobui/btk (shared-manager attach, conflict probe, mapper + reset menu items) with per-adapter binding tests. Implemented-unverified pending shell recovery.
- Shortcut persistence (`keybindings.SaveToConfig`/`LoadFromConfig` under `[shortcuts]` with unknown-key-ignore and missing-key-keep) with fake and real-config file roundtrips, plus DEPLOY docs. Implemented-unverified pending shell recovery.
- Shortcut auto-load/save on all three windows (`SaveKeybindings`/`LoadKeybindings` over the `[shortcuts]` format) with per-adapter persistence roundtrips. Implemented-unverified pending shell recovery.
- Startup shortcut hook (`Window.InitKeybindings` with silent first-run defaults and surfaced load failures) with per-adapter startup tests. Implemented-unverified pending shell recovery.
- Registry dashboard fan-out (`DashboardWindow` contract, shared-surface get/set with propagation to aware frontends and late joiners) with registry roundtrips. Implemented-unverified pending shell recovery.
- FFI init push of the shared dashboard at `GeanyGo_Initialize`, mirroring the theme push. Implemented-unverified, needs a toolchain check.
- Live caret capture (`session.CaretLineCol`/`DocStateFromDocument`/`CaptureEditor` recording real caret positions instead of zeroed ones) with mapping and registry roundtrips. Implemented-unverified pending shell recovery.
- FFI capture rewiring (`GeanyGo_Session_Capture` delegates to `CaptureEditor`; untitled buffers skipped) with skip coverage. Implemented-unverified pending shell recovery.
- Caret restore (`Snapshot.ApplyCarets` matching open docs by path with offset mapping) with mapping and round-trip tests. Implemented-unverified pending shell recovery.
- FFI reopen caret restore plus registry keybindings fan-out (`KeybindingsWindow` contract with shared-table get/set/propagation) with registry roundtrips. Implemented-unverified; cgo files need a toolchain check.
- Go to Line backend (`editor.LineColOffset` shared helper plus `Document.GotoLine`; session capture delegates to the same helper) with offset and move roundtrips. Implemented-unverified pending shell recovery.
- Go-to-Line window wiring on bobgui/bobui/btk (`Window.GotoActiveLine` for the dialog/shortcut path) with per-adapter move roundtrips. Implemented-unverified pending shell recovery.
- File > Save window wiring on bobgui/bobui/btk (`Window.SaveActiveDocument` with codec re-encode and BOM re-apply) with per-adapter save roundtrips. Implemented-unverified pending shell recovery.
- File menu Save item on bobgui/bobui/btk (`Window.AddFileMenu` with live mapper shortcut labels) with per-adapter menu roundtrips. Implemented-unverified pending shell recovery.
- Model shortcut dispatch on bobgui/bobui/btk (`Menu.InvokeShortcut` resolving normalized presses to recorded actions) with per-adapter dispatch roundtrips. Implemented-unverified pending shell recovery.
- File > Save As on bobgui/bobui/btk (`Window.SaveActiveDocumentAs` re-pointing the buffer at a new path with Save-equivalent codec encoding, origin untouched, post-move Save following the buffer) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- File > Close + Restore Recent Closed File on bobgui/bobui/btk (`Window.CloseActiveDocument` with recent-history tracking, `Window.ReopenLastClosed` restoring path and content) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- File > Close All on bobgui/bobui/btk (`Window.CloseAllDocuments` tracking every real path in order, summary zeroed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- File menu Close + Close All items on bobgui/bobui/btk (`AddFileMenu` recording Save, Close, Close All against the live window) with extended menu roundtrips. Implemented-unverified pending shell recovery.
- File > Save All on bobgui/bobui/btk (`Window.SaveAllDocuments` with saved-count report, shared `encodeBackendText` helper across all save paths, Save All menu item) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- File > Reload on bobgui/bobui/btk (`Window.ReloadActiveDocument` re-reading the active file via `Document.Open`, disk winning over unsaved edits, fail-closed on vanished files, Reload menu item) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Edit > Select All model on all adapters (`Document.SelectAll` byte-offset full-buffer selection, `Window.SelectAllActiveDocument` delegation, no menu item pending a unified Edit menu) with document and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Delete-selection model on all adapters (`Document.DeleteSelection` with normalization and caret collapse, `Window.DeleteSelectionActiveDocument` delegation, no menu item pending a unified Edit menu) with document and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Unified Edit menu on bobgui/bobui/btk (`AddEditMenu` with Select All, Delete Selection, and EOL conversions on one surface; `AddEOLConversionMenu` kept as a delegating shim) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Search > Find Next model on bobgui/bobui/btk (`Window.FindNextActiveDocument` selecting each match from the caret, no wrap-around) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Search > Replace All model on bobgui/bobui/btk (`Window.ReplaceAllActiveDocument` with count report and summary refresh) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Find/Replace dialog state model (shared `ui.FindDialog` with pattern history, per-adapter window bindings with find/replace-from-dialog delegates) with roundtrips. Implemented-unverified pending shell recovery.
- Search > Mark All model on bobgui/bobui/btk (`Window.MarkAllActiveDocument` flipping bookmarks via the engine, `MarkAllFromDialog` delegate) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Unified Search menu on bobgui/bobui/btk (`AddSearchMenu` with Find Next, Replace All, Mark All bound to dialog state) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Window session save/load on bobgui/bobui/btk (`SaveSession` capturing docs + theme, `LoadSession` reopening with caret restore) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Search > Find Previous model on bobgui/bobui/btk (`Window.FindPreviousActiveDocument` stepping back with match-start parking, dialog delegate, Search menu item) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Shortcut Mapper actions for the new window ops (`save-all`, `save-as`, `close`, `reload`, `replace-all`, `close-all` with N++-style defaults or unbound) with mapper roundtrips. Implemented-unverified pending shell recovery.
- Live mapper shortcut labels on File + Search menus with Ctrl+W dispatch round-trip. Implemented-unverified pending shell recovery.
- View > Word Wrap widget state on the shared interface plus bobgui/bobui/btk (`SetWordWrap`/`IsWordWrapEnabled` with round-trips). Implemented-unverified pending shell recovery.
- Selection summary readout (`Document.SelectionSummary`, `Window.SelectionSummaryActiveDocument`) with document and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- FFI init push of shared keybindings at `GeanyGo_Initialize`, completing the startup trio. Implemented-unverified, needs a toolchain check.
- Open/Save codec unification (`Document.Open` full-BOM detection via the engine sniffer; `Save` re-applies the detected encoding's BOM) with unification roundtrips. Implemented-unverified pending shell recovery.
- Backend content pipe (`Document.Open` loads decoded text into attached backends) with pipe roundtrips. Implemented-unverified pending shell recovery.
- Status-bar Summary wiring on bobgui/bobui/btk (`SetSummary`/`SummaryText` beside the untouched position readout plus `Window.RefreshSummary` from the active document) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Status-bar selection display on bobgui/bobui/btk (`SetSelection`/`SelectionText` plus `Window.RefreshSelection` through the selection readout, document counts untouched) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Selection-refresh hookup on every caret/selection/document-switch path on bobgui/bobui/btk (refresh beside each summary refresh plus on successful goto/select/delete/find-next/find-previous) with per-adapter bar assertions. Implemented-unverified pending shell recovery.
- File > Open All Recent Files model on bobgui/bobui/btk (`Window.OpenAllRecentFiles` reopening history head-first through the caller factory with per-path failure isolation, shared `session.RestoreResult` report) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- File > Save a Copy As model on bobgui/bobui/btk (`Window.SaveCopyAsActiveDocument` writing the encoded buffer to a new path with origin path/flags untouched, serving untitled and read-only buffers) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Bookmark toggle + Next/Previous navigation model (`editor.OffsetLine`, strict `NextBookmark`/`PreviousBookmark`, `Document.ToggleBookmarkAtCaret`, per-adapter window ops parking the caret on line starts with selection refresh) with editor and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Bookmark Shortcut Mapper action (`prev-bookmark` Shift+F2 shipped; defaults asserted for all three) plus Search menu surfacing (Toggle/Next/Previous Bookmark with live mapper labels) with mapper and per-adapter menu roundtrips. Implemented-unverified pending shell recovery.
- Clear All Bookmarks vertical slice (`Window.ClearAllBookmarksActiveDocument` needing no caret/selection/backend, unbound `clear-bookmarks` mapper action, Search menu item with live label) with mapper and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Hide Lines window wiring on bobgui/bobui/btk (`Window.HideSelectedLinesActiveDocument` over the selection span with reversed normalization, `Window.ShowAllLinesActiveDocument` through the document manager) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Unified View menu on bobgui/bobui/btk (`AddViewMenu` with Hide Selected Lines + Show All Lines, live mapper labels) plus unbound `hide-lines`/`show-all-lines` mapper actions with mapper and per-adapter menu roundtrips. Implemented-unverified pending shell recovery.
- Close All BUT This window wiring on bobgui/bobui/btk (`Window.CloseOtherDocuments` keeping the active doc, tracking the rest in history, both readouts refreshed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Caret position readout refresh on bobgui/bobui/btk (`Window.RefreshPosition` hooked into every summary/selection refresh site, origin reset with no doc) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Sort Lines window wiring on bobgui/bobui/btk (`Window.SortLinesActiveDocument` via `textfx.SortLines`, Edit menu Ascending/Descending items, all readouts refreshed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Blank Operations window wiring on bobgui/bobui/btk (`Window.TrimTrailingWhitespaceActiveDocument` + `Window.RemoveBlankLinesActiveDocument` via `textfx`, Edit menu items, all readouts refreshed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Convert Case window wiring on bobgui/bobui/btk (`Window.ConvertCaseActiveDocument` via `textfx.ToUpperCase`/`ToLowerCase`, Edit menu items, all readouts refreshed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Leading trim + dedupe window wiring on bobgui/bobui/btk (`Window.TrimLeadingWhitespaceActiveDocument` + `Window.RemoveDuplicateLinesActiveDocument` via `textfx`, Edit menu items, all readouts refreshed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Proper + Sentence case window wiring on bobgui/bobui/btk (`Window.ConvertCaseProperActiveDocument` + `Window.ConvertCaseSentenceActiveDocument` via `textfx`, Edit menu items, all readouts refreshed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Base64 encode/decode window wiring on bobgui/bobui/btk (`Window.Base64EncodeActiveDocument` + `Window.Base64DecodeActiveDocument` via `textfx`, decode fail-closed on invalid input, Edit menu items, all readouts refreshed) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Duplicate Line + Join Lines on bobgui/bobui/btk (new `textfx.DuplicateLine`/`textfx.JoinLines` model, `Window.DuplicateLineActiveDocument` + `Window.JoinLinesActiveDocument` via caret line/selection span, Edit menu items, all readouts refreshed) with `textfx` unit tests and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Reverse Line Order on bobgui/bobui/btk (new `textfx.ReverseLineOrder` model, `Window.ReverseLineOrderActiveDocument`, Edit menu item, all readouts refreshed) with `textfx` unit test and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Move Line Up/Down on bobgui/bobui/btk (new `textfx.MoveLineUp`/`textfx.MoveLineDown` model with boundary fail-closed, `Window.MoveLineUpActiveDocument` + `Window.MoveLineDownActiveDocument` via caret line, Edit menu items, all readouts refreshed) with `textfx` unit test and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- EOL to Space / Space to EOL on bobgui/bobui/btk (new `textfx.ConvertEOLToSpace`/`textfx.ConvertSpaceToEOL` model mirroring the engine's blank operations, `Window.EOLToSpaceActiveDocument` + `Window.SpaceToEOLActiveDocument`, Edit menu items, all readouts refreshed) with `textfx` unit test and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Delete Line on bobgui/bobui/btk (new `textfx.DeleteLine` model with buffer clamping, `Window.DeleteLineActiveDocument` via caret line, Edit menu item, all readouts refreshed) with `textfx` unit test and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- TAB to Space / Space to TAB on bobgui/bobui/btk (new `textfx.TabToSpace`/`textfx.SpaceToTab` model with fixed width 4, `Window.TabToSpaceActiveDocument` + `Window.SpaceToTabActiveDocument`, Edit menu items, all readouts refreshed) with `textfx` unit test and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Split Lines on bobgui/bobui/btk (new `textfx.SplitLines` model with default width 80, parameterized `Window.SplitLinesActiveDocument`, Edit menu item, all readouts refreshed) with `textfx` unit test and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Date Time insertion on bobgui/bobui/btk (new `textfx.DateTimeStamp` model, `Window.InsertDateTimeActiveDocument` splicing the stamp at the caret, Edit menu item, all readouts refreshed) with `textfx` unit test and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Set/Clear Read-Only on bobgui/bobui/btk (`Window.SetReadOnlyActiveDocument` + `Window.ClearReadOnlyActiveDocument` flipping the `Document.ReadOnly` flag read by the Save All gate, no backend needed, no refresh, change-reporting returns) with per-adapter roundtrips through the real save gate. Implemented-unverified pending shell recovery.
- Show Whitespace parity toggle on the shared `EditorWidget` interface with `whitespace` state on bobgui/bobui/btk Editors and the mock, extended `TestParityTogglesRoundtrip`, and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Show End of Line parity toggle on the shared `EditorWidget` interface with `endOfLine` state on bobgui/bobui/btk Editors and the mock, extended `TestParityTogglesRoundtrip`, and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Show Indent Guideline parity toggle on the shared `EditorWidget` interface with `indentGuideline` state on bobgui/bobui/btk Editors and the mock, extended `TestParityTogglesRoundtrip`, and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Show Line Numbers parity toggle on the shared `EditorWidget` interface with `lineNumbers` state on bobgui/bobui/btk Editors and the mock, extended `TestParityTogglesRoundtrip`, and per-adapter roundtrips. Implemented-unverified pending shell recovery.
- Remove Bookmarked Lines on bobgui/bobui/btk (`Window.RemoveBookmarkedLinesActiveDocument` through the existing editor model, Search menu item with live mapper label, new unbound keybinding) with per-adapter roundtrips. Implemented-unverified pending shell recovery.
- UTF-32 LE/BE BOM detection in `engine.DetectEncoding` (checked before UTF-16 marks) with near-miss roundtrips, plus DEPLOY.md documentation for the `[dashboard]` config keys (withholding values, example, 25-key inventory). Implemented-unverified pending shell recovery.
- Dashboard Tools wiring plus per-adapter dashboard binding (`find-in-files` surfaced in Tools; bobgui/bobui/btk windows attach the shared `ui.Dashboard` via `SetDashboard`/`Dashboard` with a `DashboardFindInFiles` probe) with per-adapter binding tests. Implemented-unverified pending shell recovery.
- Single-surface dashboard model (`geany-go/ui/dashboard.go`: unified Edit/Search/View/Session/Tools/Settings sections in focal order, criticality-then-frequency item ordering, `Validate` no-dead-controls proof, `ApplyConfigMetrics` withholding via `[dashboard]` keys with re-enable reasons) with `dashboard_test.go` roundtrips (single surface, ordering, withhold/re-enable, copy isolation). Implemented-unverified pending shell recovery.
- Plugin dependency ordering (`Info.Dependencies`, deterministic `Manager.ResolveOrder` with unknown-dep/cycle errors, `Manager.EnableAll` fail-fast in topo order) with `plugin_order_test.go` roundtrips (chain, diamond, unknown, cycle, self-dep, fail-fast, skip-active). Verified: `go test ./plugins/` 10/10 pass.
- Project `Load` BasePath normalization: `filepath.ToSlash(filepath.Dir(filename))` so `BasePath` is forward-slash stable on every OS (fixes `TestProjectLoad` on Windows). Verified: `go test ./project/` passes.
- Search regex WholeWord scoping fix: `Engine.regexSearch` and `Engine.ReplaceAll` now wrap patterns as `\b(?:…)\b` so alternations (`cat|dog`) stay inside the boundaries on both paths, with `TestRegexWholeWordAlternation` plus a ReplaceAll alternation case. Verified: focused search tests pass; full `search` package passes. Also fixed a `ReplaceAll` compile break (`return plainReplaceAll(…), nil` arity) the first test run exposed.
- Search Replace All (`Engine.ReplaceAll` with substitution counts: plain and regex modes sharing FindNext flag semantics, literal replacements, whole-word and zero-length handling) with plain/regex roundtrips. Implemented-unverified pending shell recovery.
- Configurator row-projection bridge (`GeanyGo_Configurator_RowCount/Key/Fore/Back/Badge` over FFI, bridge declarations, five `Application` forwarders) so native GTK/Qt lists can consume effective rows with override badges. Implemented-unverified, needs toolchain check.
- Session FFI plus C++ bridge (`GeanyGo_Session_Capture/DocCount/DocPath/ApplyTheme/Save/Load/ReopenAll` in `geany-go/main.go`, bridge declarations, seven `Application` forwarders; `Editor.Documents` ID-ordered snapshot backing capture) with an editor snapshot test. Implemented-unverified, needs toolchain check.
- Version single-sourcing (`geany-go/version.AppVersion` replaces both hardcoded `2.2.0-ultra` literals; `version_test.go` fails the build on drift from `VERSION.md`). Implemented-unverified pending shell recovery.
- Session persistence (`Snapshot.Save`/`Load` JSON round-trip with validation on load) with save/load/restore integration tests. Implemented-unverified pending shell recovery.
- Editor-backed session restore (`session.EditorOpener` wiring `Snapshot.Reopen` into `editor.Editor`, proven by reopening into a real editor registry in tests) with nil-editor tests. Implemented-unverified pending shell recovery.
- Session reopen pass (`Snapshot.Reopen` with `RestoreResult`: validation first, stable order, every path attempted, per-path failures) with ordering/failure/nil-opener tests. Implemented-unverified pending shell recovery.
- Session snapshot capture (`geany-go/session`: path-sorted Capture, Validate, DocPaths reopen list, ApplyTheme to the shared registry) with sort/copy/validation/theme roundtrips. Implemented-unverified pending shell recovery.
- Plugin uninstall lifecycle (`Manager.Unregister` with cleanup-on-active plus `IsActive` query in `geany-go/plugins`) with uninstall/reinstall roundtrips. Implemented-unverified pending shell recovery.
- Active-document configurator scoping on all three adapters (Settings item opens the dialog for the active document's detected language via `activeFiletype`, base table otherwise) with per-adapter scoping tests. Implemented-unverified pending shell recovery.
- Dialog-bound list widget constructor on all three adapters (`StyleConfiguratorDialog.NewListWidget`: immediate filetype snapshot, nil-safe) completing the menu→dialog→widget→rows chain, with binding tests including the full menu-to-widget path per adapter. Implemented-unverified pending shell recovery.
- Compile-readiness audit of the theme bridge (cgo `//export` placement, C-ABI types, C++ signature/header match, `FreeString` ownership, lock discipline) plus compile-time `ThemeWindow` conformance assertions on all three adapter windows. Implemented-unverified pending toolchain recovery.
- Menu-opened configurator dialog on all three adapters (Settings item now opens the dialog model on the shared base table via `openConfigurator`, exposed through `ConfiguratorDialog`) with dialog-presence assertions in the menu tests. Implemented-unverified pending shell recovery.
- C++ theme bridge on `geany::Application` (seven `Set/Get/ResetTheme*` forwarders in `src/Application.h`/`src/Application.cpp` reaching the Go theme FFI, with CString-to-string conversion and `GeanyGo_FreeString` ownership handling). Implemented-unverified, needs a compile check.
- Style list widget model on all three adapters (`StyleListWidget` in each `configurator.go`: RenderRows snapshots, key-following selection, copy-safe rows, nil/zero safe) with nil-safety plus selection/refresh roundtrips per adapter. Implemented-unverified pending shell recovery.
- Shared registry theme (`ui.ThemeWindow` contract + `Registry.ThemeManager/SetThemeManager` with fan-out to theme-aware windows and late registrations; FFI `themeMgr` pushed into the registry at init) with propagation tests. Implemented-unverified pending shell recovery.
- Native widget render projection for the configurator (`RenderedRow` + `RenderRows` in each adapter `configurator.go`: verbatim colors/emphasis, "Npt"/"default" size labels, override badges in row order, nil-safe) with render roundtrips per adapter. Implemented-unverified pending shell recovery.
- Native configurator dialog model on all three adapters (`StyleConfiguratorDialog` + `StyleRow` with override badges in each `configurator.go`: open-per-filetype, sorted effective rows, base/override writes, filetype reset, open/close lifecycle; new `ThemeManager.IsFiletypeOverride` query in `editor/theme.go`) with dialog roundtrips plus nil-safety tests per adapter. Implemented-unverified pending shell recovery.
- Style Configurator menu surfacing on all three adapters (`Window.AddStyleConfiguratorMenu` Settings menu with "Style Configurator..."/"Reset Theme to Defaults" bound to the shared `ThemeManager`, backed by functional recording `Menu`/`MenuItem` with `Items`/`Invoke` replacing the no-op stubs; Toolbar stays stubbed) with per-adapter menu roundtrips. Implemented-unverified pending shell recovery.
- Per-filetype theme-override FFI (`GeanyGo_UI_SetThemeFiletypeStyle/ResetThemeFiletype/GetThemeStyleFore` + C bridge declarations) and shared-manager binding on all three adapter windows (`SetThemeManager/ThemeManager/EffectiveStyle` with lazy Default, nil guards) with `theme_test.go` binding roundtrips per adapter. Implemented-unverified pending shell recovery.
- Theme FFI bridge (`GeanyGo_UI_SetThemeName/GetThemeName/SetThemeStyle/ResetTheme` in `geany-go/main.go` + `src/Application_C_Bridge.h` declarations, shared `themeMgr` initialized to Default). Implemented-unverified pending shell recovery.
- Style Configurator backend (`editor.ThemeManager`: base style table + per-filetype overrides, override-wins resolution, merged sorted effective lists, ResetFiletype/ResetAll) with `theme_test.go` roundtrips. Implemented-unverified pending shell recovery.
- Close-multiple tab ops (`ui.TabManager`: CloseOthers/CloseToLeft/CloseToRight/CloseAll + TabTitles snapshot, closed titles returned for recent-history feeding) with `close_multiple_test.go` roundtrips. Implemented-unverified pending shell recovery.
- Mark-All search backend (`search.Engine.FindAll` non-overlapping all-hits + `FindMarkedLines` 1-based line mapping for the Bookmark-line checkbox) with `markall_test.go` roundtrips incl. zero-length-regex termination. `BookmarkMarkedLines` wires marked lines straight into `Document.ToggleBookmark` (exact `func(int) bool` match, nil-toggle preview, errors toggle nothing). Implemented-unverified pending shell recovery.
- Encoding sniffing backend (`engine.DetectEncoding`: UTF-8/UTF-16LE/UTF-16BE BOM, UTF-8 validity, Unknown fallback) with `encoding_test.go` roundtrips. Implemented-unverified pending shell recovery.
- Recent-files history (`editor.RecentFiles`: MRU dedup/trim, RestoreLast for "Restore Recent Closed File", OpenAll snapshot for "Open All Recent Files", Document.TrackClose) plus Document.SaveCopyAs for File > "Save a Copy As" parity (destination-only write, BOM-preserving, original path/dirty state untouched). Implemented-unverified pending shell recovery; capacity-trim test expectation corrected by hand-trace ([d,c,a], was asserting b.txt tail).
- State-backed multi-line tab layout across `ui.TabManager` and all frontend `TabWidget`s, with FFI set/get exports and C bridge declarations.
- New synced split-view scroll group (`ui/splitview.go`) and minimap state backend (`ui/documentmap.go`), each with round-trip tests, plus FFI visibility/sync flags.
- Bookmark/Hide-Lines managers wired into the `editor.Document` lifecycle with Cut/Copy/Paste/Remove line operations.
- Native Compare backend (LCS line diff with changed-row filter) and Hex viewer backend (snapshot view, bounds-checked edits, hexdump rows), both reachable through the owning `editor.Document`.
- Copy/Cut/Paste Bookmarked Lines on bobgui/bobui/btk (`Window.Copy/Cut/PasteBookmarkedLinesActiveDocument` over the existing `editor` model with a per-window in-memory clipboard, Search menu items with live mapper labels, three new unbound keybindings) with per-adapter roundtrips. Implemented-unverified pending shell recovery.

## [1.0.0-alpha.32] - Vision & Architectural Governance Refinement
- Updated and refined `VISION.md` to reflect the multi-toolkit frontend adapter architecture (`bobgui`, `bobui`, `btk`), session management & configuration subsystem, and Go/Rust backend engine progress.
- Incorporated cross-toolkit state restoration principles and Notepad++ 1:1 functional parity targets into the project vision.

## [1.0.0-alpha.31] - BobGUI (GTK) Rich Component Architecture & Parity
- Implemented `geany-go/ui/bobgui/components.go` with `TabWidget`, `StatusBar`, and `SearchBar`.
- Integrated components into `bobgui.Window` and `bobgui.Editor`.
- Added comprehensive component unit tests in `geany-go/ui/bobgui/application_test.go`.
- Validated all tests across Go and Rust project modules.

## [1.0.0-alpha.30] - BTK (Qt4/CopperSpice) Rich Component Architecture
- Implemented `geany-go/ui/btk/components.go` with `TabWidget`, `StatusBar`, and `SearchBar`.
- Integrated components into `btk.Window` and `btk.Editor`.
- Added comprehensive component unit tests in `geany-go/ui/btk/application_test.go`.
- Validated all tests across Go and Rust project modules.

## [1.0.0-alpha.29] - BobUI (Qt6) Rich Component Integration
- Implemented `geany-go/ui/bobui/components.go` with `TabWidget` (supporting multi-line vertical/horizontal layout), `StatusBar` (displaying caret coordinates, encoding, filetype), and `SearchBar` (incremental find & replace).
- Integrated components into `bobui.Window` and `bobui.Editor`.
- Added comprehensive component unit tests in `geany-go/ui/bobui/application_test.go`.
- Validated all tests across Go and Rust project modules.

## [1.0.0-alpha.28] - FFI UI Frontend Selection Bridge Integration
- Exported `GeanyGo_UI_SetActiveFrontend` and `GeanyGo_UI_GetActiveFrontend` in `geany-go/main.go` and declared them in `src/Application_C_Bridge.h`.
- Initialized default native UI frontends (`bobgui`, `bobui`, `btk`) in the global `ui.Registry`.
- Validated all Go and Rust tests pass cleanly.

## [1.0.0-alpha.27] - Session Management & Configuration Requirements Specification
- Authored `docs/ai/requirements/2026-04-07-geany-session-management-and-configuration-requirements.md` outlining functional requirements (snapshotting, position persistence, metadata), non-functional requirements (latency bounds, thread safety), and Notepad++ parity comparisons.

## [1.0.0-alpha.26] - Session Management & Configuration Testing Documentation
- Authored `docs/ai/testing/2026-04-07-geany-session-management-and-configuration.md` establishing the test matrix, automated scenarios (round-trip INI serialization, concurrent event notifications, corrupted session recovery), and CI/CD verification commands.

## [1.0.0-alpha.25] - Multi-Toolkit Frontend Adapter Registry
- Implemented `geany-go/ui/registry.go` providing a thread-safe `Registry` for managing and dynamically switching active native UI frontends (`FrontendBobGUI`, `FrontendBobUI`, `FrontendBTK`).
- Added `geany-go/ui/registry_test.go` with mock application implementations to prevent import cycles.
- Validated all tests across Go and Rust project modules.

## [1.0.0-alpha.24] - Session Management & Configuration User/Developer Guide
- Authored `docs/ai/planning/2026-04-07-geany-session-management-user-guide.md` providing end-user instructions, configuration schema examples, CLI options, developer FFI examples, and session recovery procedures.
- Documented cross-toolkit session restoration mechanisms across GTK (`bobgui`), Qt6 (`bobui`), and CopperSpice (`btk`).

## [1.0.0-alpha.23] - Session Management and Configuration Architecture Documentation
- Authored comprehensive architectural design documentation for session management and configuration in `docs/ai/design/2026-04-07-geany-session-management-and-configuration.md`.
- Authored detailed implementation notes in `docs/ai/implementation/2026-04-07-geany-session-management-and-configuration.md`.
- Documented data flow between C++ `ConfigManager`, Go `geany-go/config`, FFI bridges, and UI submodules (`bobgui`, `bobui`, `btk`).
- Specified schema for global preferences, active session indexes, and per-document states (encodings, cursor/selection bounds, bookmarks, folds).

## [1.0.0-alpha.22] - Session Management and Configuration Architecture Design
- Authored initial architectural design documentation for session management and configuration in `docs/ai/design/2026-04-07-geany-session-management-and-configuration.md`.

## [1.0.0-alpha.21] - UI Submodule Integration Testing & Lifecycle Validation
- Added comprehensive unit tests for `geany-go/ui/bobui` (`application_test.go`) validating Qt6 lifecycle, window operations, document bindings, and Notepad++ parity toggles (MultiLineTabs, DocumentMap).
- Added comprehensive unit tests for `geany-go/ui/btk` (`application_test.go`) validating Qt4/CopperSpice lifecycle, window operations, document bindings, and Notepad++ parity toggles.
- Validated test suite across all `geany-go` and `geany-rust` modules.

## [1.0.0-alpha.20] - Go Parser & UI Interaction Port
- Created `geany-go/parser` package (`lexer.go`, `parser.go`) with thread-safe lexical analysis and multi-language symbol extraction (Go, C/C++, Python, generic) feeding `symbols.Workspace`.
- Implemented `geany-go/ui/events.go` with thread-safe `EventDispatcher` coordinating editor and UI lifecycle events (`EventDocOpened`, `EventSymbolsUpdated`, etc.).
- Fixed syntax in `geany-go/main.go` and implemented missing TextFX utilities (`RemoveBlankLines`, `EncodeBase64`, `DecodeBase64`) in `geany-go/textfx`.
- Exported FFI functions `GeanyGo_UI_DispatchEvent` and `GeanyGo_Parser_ParseAndIndex` in `geany-go/main.go`, and declared them in `src/Application_C_Bridge.h` and `src/Application.cpp`.
- Added comprehensive unit tests in `geany-go/parser` and `geany-go/ui`.

## [1.0.0-alpha.19] - Core Go Editor Bootstrapping
- Bootstrapped `geany-go/editor/search.go` to begin handling Find/Replace engine logic.
- Bootstrapped `geany-go/editor/cursor.go` defining the `Selection` logic and Scintilla proxying for caret position.
- Appended final styling and macro details to the `NOTEPAD_PLUS_PARITY_ANALYSIS.md`.

## [1.0.0-alpha.18] - Phase 1 Final Parity Expansion
- Added expanded analysis of core missing plugins, auto-completion architecture, and Folder as Workspace implementations into `NOTEPAD_PLUS_PARITY_ANALYSIS.md`.
- Finalized Phase 1 documentation tasks.

## [1.0.0-alpha.17] - Go Architecture Stabilization
- Fixed build errors in `geany-go/filetypes` module.
- Implemented the `engine.Backend` UI-agnostic abstraction in `geany-go/engine/editor.go` to safely decouple Scintilla from the main backend.
- Created `geany-go/scintilla/scintilla_backend.go` which successfully maps CGO C++ Scintilla pointers into the safe Go `Backend` interface.
- Version bumped to prepare for extensive Phase 3 Go port assimilation.

## [1.0.0-alpha.16] - Pre-Phase 2 Re-Sync
- Validated upstream parity and verified submodules are cleanly merged and initialized.
- Merged local phase 1 progress against upstream.

## [1.0.0-alpha.15] - Go Editor Expansion
- Began implementation of core `Document` logic (`InsertText`, `GetText`) in `geany-go/editor/document_features.go`.
- Incremented version for phase continuation.

## [1.0.0-alpha.14] - Extended TextFX Parity
- Implemented `remove_blank_lines`, `remove_duplicate_lines`, `encode_base64`, and `decode_base64` in `geany-go/textfx`.
- Implemented equivalent functions in `geany-rust/src/textfx.rs` using the `base64` crate.
- Exposed new TextFX functions across the FFI bridge in `Application_C_Bridge.h`.

## [1.0.0-alpha.13] - AI Dev Automation Synchronization
- Performed a comprehensive remote and local git workspace synchronization.
- Consolidated progress from the `jules-8901070248151919093-615e712e` feature branch (which included TextFX and Tab formatting for Rust and Go) into `master`.

## [1.0.0-alpha.12] - 2026-07-02
### Added
- Explicit Phase 3 target documentation tracking in TODO.md.
- Dashboard UI tracking mappings linking features directly to UI elements in `src/DashboardHelper.cpp`.

### Changed
- Mapped explicit GTK code extraction goals to `bobgui` submodule logic.
- Logged finalized Phase 1 submodule state synchronization check to MEMORY.md.
- Initiated \`geany-rust\` port for high-performance functionality.
- Implemented TextFX2 features (Sort Lines, Proper Case, Sentence Case, Formatting) in both Rust and Go ports.
- Implemented foundational Vertical Tabs interface via \`TabManager\` in Rust and Go.
- Connected \`geany-rust\` to the Meson build system as a dynamic/static C dependency.
- Wired Rust and Go TextFX/UI functionalities into the C++ \`geany::Application\` FFI bridge.

## [1.0.0-alpha.11] - 2026-04-10
### Changed
- Replaced legacy C config file serialization (`src/keyfile.c`) with a modern, memory-safe C++ `ConfigManager`.
- Hooked `ConfigManager` into the primary `Application` orchestration structure.

## [1.0.0-alpha.10] - 2026-04-10
### Changed
- Implemented `geany-go/editor/Selection` struct to manage text buffer highlighting ranges securely.

## [1.0.0-alpha.9] - 2026-04-10
### Changed
- Implemented `SetModified()` and `IsModified()` methods for the `geany-go/editor/Document` struct, mimicking Geany's document state behavior.

## [1.0.0-alpha.8] - 2026-04-10
### Changed
- Implemented robust `Save()` and `Open()` file I/O methods for the `geany-go/editor/Document` struct.
- Added UTF-8 encoding validation and Byte-Order Mark (BOM) preservation across document saves.

## [1.0.0-alpha.7] - 2026-04-10
### Changed
- Bootstrapped `bobgui` submodule to serve as the Native GTK UI frontend.
- Implemented `geany-go/ui` interfaces for `bobgui` (`Window`, `Application`, `EditorWidget`).
- Injected `bobgui` package into `geany-go` core initialization sequence.

## [1.0.0-alpha.6] - 2026-04-10
### Changed
- Wired the newly created C++ `Application` core into the main execution pipeline (`src/main.c`) utilizing a safe C-to-C++ Bridge wrapper.
- The Geany executable now securely bootstraps the new C++ and Go subsystems prior to spinning up the legacy GTK loop.

## [1.0.0-alpha.5] - 2026-04-10
### Changed
- Wired C++ `Application` and Go `scintilla` backend through the CGO FFI bridge via `GeanyGo_Scintilla_Bind`.

## [1.0.0-alpha.4] - 2026-04-10
### Changed
- Created `geany-go/scintilla` package with robust CGO bindings to the native C++ Scintilla widget API.

## [1.0.0-alpha.3] - 2026-04-10
### Changed
- Created robust `geany-go/editor/editor.go` to replace legacy C global document arrays with a modern, thread-safe Go `Editor` struct.
- Created `geany-go/editor/cursor.go` tracking insertion points and text selections.

## [1.0.0-alpha.2] - 2026-04-10
### Changed
- Created modern C++ `PrintManager` and ported to `geany-go/project` interface, abstracting GTK printing APIs.

## [1.0.0-alpha.1] - 2026-04-10
### Changed
- Designed robust `geany-go/engine` package defining the core backend abstractions needed by Native UI text editor widgets.
- Created modern C++ `SearchManager` coordinating search results across `DocumentManager` and logging to `MsgWindow`.
- Implemented thread-safe Go `nav` package replicating IDE cursor navigation history (back/forward).
- Created modern C++ `MsgWindow` class to orchestrate structured logging output (`Compiler`, `Search`, `Message`) via `std::vector`.
- Implemented native Go `macros` recording and playback engine to achieve Notepad++ feature parity.
- Created modern C++ `Application` class orchestrating all newly refactored C++ subsystem managers.
- Implemented robust Go `symbols` package replicating ctags workspace navigation and querying.
- Created modern C++ `ProjectTreeView` data model abstracting legacy GTK sidebar nodes.
- Implemented Go `templates` package mapping legacy {tags} natively.
- Created modern C++ `SyntaxHighlighter` class that orchestrates syntax configurations dynamically between FileTypeManager and ScintillaWrapper.
- Implemented robust Go `filetypes` package for parsing syntax highlighting definitions based on file extensions.
- Created modern C++ `FileTypeManager` class utilizing `std::map` to replace static `GeanyFiletype` global structs.
- Created robust Go `config` package for parsing and generating INI/Keyfile format configuration files.
- Created C++ `KeybindingManager` class to encapsulate keyboard shortcut routing via `std::map` and `std::function`.
- Designed `geany-go/build` execution engine, porting synchronous command execution logic with modern Go context timeouts.
- Created C++ `ProjectManager` class to encapsulate project state and paths safely via `std::unique_ptr`.
- Implemented robust Go `search` package replicating basic find and regex search capabilities.
- Created modern C++ `DocumentManager` class utilizing `std::vector` and `std::unique_ptr` to replace global C document array.
- Designed `geany-go/ui` interface package bridging the Go backend with agnostic UI frontend submodules.
- Created C++ `PluginManager` class replacing bare C constructs (`GSList`) with robust STL containers (`std::map`, `std::unique_ptr`).
- Introduced modern, type-safe C++ `ScintillaWrapper` class to replace bare C Scintilla messages.
- Updated build configurations to include `ScintillaWrapper.cpp`, `PluginManager.cpp`, and `DocumentManager.cpp`.
- Updated `meson.build` and `configure.ac` to dynamically read version from `VERSION.md`.
- Added C++ refactoring plans to `TODO.md` and updated `HANDOFF.md` tracking.
