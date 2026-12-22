# Project Roadmap

This document outlines the major, long-term structural plans for the project.

## Phase 1: Deep Analysis and Foundation (Complete)
- [x] Establish comprehensive documentation suite (VISION, ROADMAP, TODO, MEMORY, DEPLOY, HANDOFF, AGENTS, etc.).
- [x] Add git submodules (`bobui`, `btk`, `bobgui`).
- [x] Bootstrap the Go port (`geany-go`).
- [x] Conduct comprehensive 1:1 feature parity analysis with Notepad++.

## Phase 2: C++ Refactoring & Native UIs
- [ ] Begin systematic refactoring of existing C codebase to modern, clean C++.
- [x] Integrate `bobui` (Qt6) as a native UI frontend.
- [x] Integrate `btk` (Qt4) as a native UI frontend.
- [x] Integrate `bobgui` (GTK) as a native UI frontend.

## Phase 3: The Go Port (`geany-go`)
- [ ] Methodically port all core engine logic to Go.
- [x] Create standalone CLI/driver in `cmd/geany-go` for isolated bootstrapping.
- [ ] Port UI logic and integrations to Go.
- [ ] Assimilate features from all submodules into the Go ultra-project.
- [ ] Begin porting core parsing/lexing logic to Go package `geany-go/engine/parser`.
- [ ] Begin porting C++ UI interactions directly to `geany-go/ui` boundaries.
- [x] Port core File I/O operations from C to idiomatic Go.
- [ ] Port core Syntax Highlighting/Lexer integrations from C to Go.
- [ ] Port Plugin System management from C to Go.

## Phase 4: Notepad++ Parity & Feature Completion
- [ ] Implement all missing features identified in the Notepad++ parity analysis.
- [ ] Ensure 100% UI representation for all features (tooltips, labels, menus).
- [ ] Implement all ideas from IDEAS.md generated during deep repo analysis.

## Phase 5: Polish and Documentation
- [ ] Finalize user manuals and help files.
- [ ] Double and triple check all functions for bugs. (In progress, shell-free: full self-audit of the hex/dashboard/tab-sync/signal/event/plugin/paged/project slices — callee, signature, collision, and build-tag checks — with zero findings; recorded in HANDOFF. Live `go test` + C++ compile still pending.)
- [ ] Prepare Web UI frontend architecture.

## Phase 6: The Rust Port (\`geany-rust\`)
- [x] Establish foundational Rust Cargo project linked via Meson FFI.
- [x] Implement TextFX2 string formatting algorithms in Rust.
- [x] Implement Vertical Tabs state manager in Rust.
- [ ] Port heavier Regex and text manipulation logic to safe Rust.

## Portfolio Tiers (2026-12-21 loop)
- **Tier 1 (Core / High-Urgency):** `geany-go` engine/editor/config/search/symbols/parser, `geany-go/ui` registry + bobgui/bobui/btk adapters, C++ Application/DocumentManager/ScintillaWrapper, Notepad++ parity gaps (Bookmark line ops, Hide Lines, multi-line tabs, minimap, Compare/Hex, Recent-files history + Save a Copy As — implemented-unverified).
- **Tier 2 (Active Supporting):** Session restore across toolkits, TextFX parity in Go+Rust, Meson/CGO FFI bridge, submodule pinning under `subprojects/` (bobui, btk, bobgui), plugin dynamic loading (closed shell-free via `Manager.Load` + build-tagged opener; needs live `go test ./plugins/`).
- **Tier 3 (Long-Horizon, keep warm):** LSP-native completion, async large-file I/O (stepping-stone closed shell-free: `engine.PagedFile` bounded windows + progress counts with roundtrips; true mmap + async layer still exploratory), build unification, Folder-as-Workspace tree, Markdown preview.
- **Scope gate:** New/staging repos are reference-staging only until Robert lifts hold; no build cycles for them.
- **Note (verified this pass):** `SUBMODULES.md` now mirrors `.gitmodules` (`subprojects/btk|bobgui|bobui`); prior mismatch is resolved. Remaining `variants/geany-bobgui` libffi/proxy-libintl entries are expected.
- **Claim labels:** Tier-1 parity backends below are reported (implemented-unverified, no live `go test` this pass); the search regex WholeWord fix and `project` BasePath fix stay verified from prior passing runs noted in HANDOFF/CHANGELOG.
- **Follow-up (reported, shell-free):** Hex parity moved from backend-only to window-wired — per-adapter Open/Close/Dump/SetByte + unified Tools menu + unbound `hex-view` keybinding with round-trip tests on bobgui/bobui/btk. Implemented-unverified; live `go test`, sync, CDP crawl, Muse.ai sweep still blocked on shell recovery.
- **Follow-up (reported, shell-free):** Backend config metrics now reach the window dashboard — per-adapter `ApplyDashboardConfig` plus `DashboardHexView` Tools probe with withhold/re-enable roundtrips (Validate-clean) on bobgui/bobui/btk. Implemented-unverified; live `go test`, sync, CDP crawl, Muse.ai sweep still blocked on shell recovery.
- **Follow-up (reported, shell-free):** Settings panel surfaced through the dashboard — per-adapter `DashboardSettingsPanel` snapshotting config-metrics + reset-theme rows with live enabled state (copy-safe) and round-trip tests on bobgui/bobui/btk. Implemented-unverified; live `go test`, sync, CDP crawl, Muse.ai sweep still blocked on shell recovery.
- **Follow-up (reported, shell-free):** Tab strip synced to the document registry — per-adapter `SyncTabsWithDocuments` (drain-and-rebuild with cursor parking) hooked into all five close ops + `SetActiveDocument`, plus `SetActiveTab/ActiveTab/Titles` on `TabWidget`, with ghost-heal round-trip tests on bobgui/bobui/btk. Implemented-unverified; live gates attempted below.
- **Follow-up (reported, shell-free):** bobui Qt6 signal bridge — `DispatchSignal` routing tab/text/cursor signals onto tested model ops with fail-closed guards plus a DEPLOY mapping table (GTK/CopperSpice equivalents closed in the follow-up below). Implemented-unverified; no new shell probes per the standing do-not-retry ruling.
- **Follow-up (reported, shell-free):** GTK + CopperSpice bridges closed — `DispatchSignal` mirroring the Qt6 contract in `ui/bobgui/signals.go` + `ui/btk/signals.go` with per-adapter guard/routing/clamp roundtrips; all three toolkits now route native signals through tested model ops. Implemented-unverified; clock + shell recovery attempted below.
- **Follow-up (reported, shell-free):** Project interface bridged — `GeanyGo_Project_Create/Open/Close` declared in `src/Application_C_Bridge.h` with `Application::CreateProject/OpenProject/CloseProject` forwarders, signature-audited against the Go exports. Implemented-unverified; needs a C++ compile check plus the standing live gates.
- **Follow-up (reported, shell-free):** bobui mock native session — scripted emitter replaying a full user session through `DispatchSignal` with model/strip/readout/log convergence proof. Implemented-unverified; C++ harness still needs a toolchain plus the standing live gates.
- **Follow-up (reported, shell-free):** native event subscriptions — per-adapter `SubscribeEvents` binding FFI-reachable dispatcher tab/cursor/theme events onto tested model ops with no-op guards, plus read-verified closure of the adapter-robustness, GTK-binding, and both integration boxes (native handler hookup + full funneling still open). Implemented-unverified; standing live gates unchanged.
- **Follow-up (reported, shell-free):** C port — `utils.MiddleTruncate` faithfully porting `utils_str_middle_truncate` (rune counting, U+2026 delimiter, NULL/invalid-UTF-8 edge mapping) with a traced table test incl. multibyte and invalid-UTF-8 rows. Implemented-unverified; standing live gates unchanged.
- **Follow-up (reported, shell-free):** C port — `utils.Initials` porting `utils_get_initials` (first rune per whitespace field, hyphen-safe, invalid input to "") with a traced table test incl. multibyte and invalid rows; NFC-normalization step documented as diverged (needs x/text). Implemented-unverified; standing live gates unchanged.
- **Follow-up (reported, shell-free):** C port — `utils.CommonPrefix` porting `utils_strv_find_common_prefix` byte-for-byte (empty list to "", byte-wise compare like the C loop) with a traced table test. Implemented-unverified; standing live gates unchanged.
- **Follow-up (VERIFIED live 2026-12-22):** shell recovered via escalation; `go test ./...` 24/24 green (2 pre-existing cgo env exclusions unchanged); tests caught and fixed 2 real misses (pagedfile type error, Chars 9→10); slices committed + pushed as `011264138` (in sync with origin). CDP crawl refused by policy, Muse.ai sweep needs Robert. Submodule sync left for Robert (btk/libffi dirt).
