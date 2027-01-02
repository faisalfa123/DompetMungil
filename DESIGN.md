# DESIGN.md: DompetMungil V 04.04.002 (Zest Fresh Botanical)

## Design Read
Reading this as: Zest Fresh Botanical personal and family finance web app (crisp emerald surfaces, energetic zest lime accent paired with dark forest ink, coral outflow highlights, tactile spring motion, and studio-grade layered vector mascots), dial **ENERGY 3 / RHYTHM 2 / MOTION 3**.

## Visual Identity & Anti-Slop Principles (R-01 to R-40)
- **Identity Motif**: Crisp botanical paper surfaces anchored by an energetic Zest Lime (`#B9F34C`) highlight pill, `Fragment Mono` tabular currency figures, interactive weekly-to-monthly cashflow calendar, and studio-crafted vector companions that hop and blink on real events.
- **No Slop Defaults**: Zero blue-purple gradients, zero endless idle bobbing/floating animations, zero decorative emojis, zero fake numbers or fabricated percentages, zero external CDN dependencies at runtime.

## Color System (R-25 WCAG AA, R-29 Palette Cap, R-34 Dual-Theme)
Neutral surface ramp plus 2 core colors (Botanical Emerald for income/healthy cashflow, Tangerine Coral for outflow/warnings) and 1 deliberate Zest Lime accent (`#B9F34C` Light / `#C5F868` Dark) paired exclusively with dark forest ink (`#062E1B` / `#052E16`, contrast > 11:1).

### Light Mode (Zest Fresh Botanical)
- Background Canvas: `#F5F7F2` (`on-canvas`: `#121C16`, contrast > 15:1)
- Surface Elevated: `#FFFFFF` | Low Tonal: `#EBF0E8` | Subtle: `#DFE7DA`
- Text Primary: `#121C16` | Text Secondary: `#36463D` (contrast ~9.5:1) | Text Muted: `#4E6055` (contrast ~6.3:1)
- Core 1 (Botanical Emerald): `#057A44` (`on-primary` `#FFFFFF`, contrast ~5.4:1), Hover `#045E34`, Soft `#D8F3E5` (`on-soft` `#054225`)
- Core 2 (Tangerine Coral): `#D94626` (`on-secondary` `#FFFFFF`, contrast ~4.6:1), Soft `#FDE6E0` (`on-soft` `#7A1F0D`)
- Deliberate Accent (Zest Lime): `#B9F34C` (`on-zest` `#062E1B`, contrast > 11.5:1), Soft `#EAF9CB` (`on-soft` `#214200`)
- Border Subtle: `#CCD6C7` | Focus Ring: `#057A44`

### Dark Mode (Starlight Zest)
- Background Canvas: `#0B120F` (`on-canvas`: `#ECF3EE`, contrast > 15:1)
- Surface Elevated: `#131E19` | Low Tonal: `#0F1814` | Subtle: `#1D2C25`
- Text Primary: `#ECF3EE` | Text Secondary: `#BDD0C4` (contrast ~10.8:1) | Text Muted: `#8FA699` (contrast ~6.2:1)
- Core 1 (Mint Emerald): `#34D399` (`on-primary` `#042B1A`, contrast ~9.8:1), Hover `#4EE0AA`, Soft `#123728` (`on-soft` `#A7F3D0`)
- Core 2 (Warm Coral): `#FF8A70` (`on-secondary` `#4D1105`, contrast ~7.8:1), Soft `#431A12` (`on-soft` `#FFD4C9`)
- Deliberate Accent (Zest Lime): `#C5F868` (`on-zest` `#052E16`, contrast > 12:1), Soft `#253A10` (`on-soft` `#DCFC9B`)
- Border Subtle: `#26382F` | Focus Ring: `#C5F868`

## Typography (R-06)
Self-hosted via `@fontsource`:
- **UI & Headings**: `Plus Jakarta Sans` (crisp modern financial hierarchy).
- **Editorial Zest Wordmark & Display Titles**: `Fredoka` (500/600).
- **Currency & Numeric Data**: `Fragment Mono` with `font-variant-numeric: tabular-nums` and live Indonesian dot formatting (`1.000`, `1.500.000`).

## Layout, Elevation & Dose Caps (R-05, R-10, R-11, R-12, R-13)
- **5-Slot Mobile Bottom Dock**: Exactly 4 menu items (`Beranda`, `Transaksi`, `Rencana`, `Pengaturan`) flanking 1 centered raised Zest `+` action button, with an animated spring sliding indicator gliding across active menu tabs.
- **Glassmorphism Dose Cap (R-10)**: Applied ONLY to `.nav-glass` (floating navigation shell).
- **Radius Scale (R-11)**: `10px` (inputs), `14px` (buttons/rows), `22px` (cards/modals), `999px` (nav sliding pills & status badges).
- **Glow (R-13)**: Zero decorative glow.

## MOTION 3 Choreography (R-19, R-39)
Event-driven, tactile, zero infinite loops:
1. **Spring Sliding Pill (Desktop Top Bar & Mobile 5-Slot Bottom Dock)**: Active indicator glides smoothly with spring physics to the selected destination.
2. **Smooth View Entrance**: Route switches animate briefly (`fly` 180ms `cubicOut`).
3. **Studio Mascot Reactions**: Layered SVG characters hop, tilt ears, and blink briefly when tapped, when transactions save, or when mood shifts.
4. **Interactive Dual Trend Chart & Expandable Calendar**: Weekly calendar strip expands cleanly into a full monthly grid; dual Income/Expense curves highlight selected weeks/months.
5. **Ghost Input & Live `1.000` Formatting**: Borderless ghost numeric input formats Indonesian thousands live while preserving caret position, plus transparent ghost auto-complete for rapid entry.

## Major Decision Log (R-31)
1. **Zest Fresh Botanical + Zest Lime paired with Dark Ink**: Delivers energetic modern personality while guaranteeing >11:1 contrast on accent surfaces.
2. **Studio Layered Vector SVG Mascots with unique gradient IDs**: Eliminates external raster weight (<15KB) and avoids gradient ID collisions across multi-mascot pickers.
3. **5-Slot Dock + Header Impor/Cetak**: Keeps mobile bottom navigation thumb-friendly and uncluttered while preserving fast access to Smart Bank Import and A4 Print Studio.
4. **Real Comparison Guardrails on Trend Chart**: Computes month-over-month Naik/Turun percentages only when the baseline month has real non-zero data (R-17).
5. **Interactive Category Pie/Donut Chart (Beranda & Rencana)**: Uses real month expense totals with highest-spending category callout and budget progress comparison in Rencana.
6. **Collapsible Weekly Daily Line Chart in Transaksi**: Hidden by default behind "Tampilkan Grafik Mingguan"; each week box (M1 to M5) renders its own normalized dual daily line chart (Masuk/Keluar per tanggal) with clickable week and single-day filters.
7. **R-37 Explicit Direction Override (Character-Specific Living Mascot Animations)**: User explicitly requested lively, distinct idle animations matching each mascot's character (Mochi ear twitch + tail + whiskers + coin; Kibo bouncy tail wag + ears + bandana; Yuzu zen sway + bobbing citrus + rising steam; Usagi alternating floppy ears + nose twitch + bunny hop; Bambu waddle + swaying sprout) plus click burst particles, strictly disabled under `prefers-reduced-motion: reduce`.
8. **A4 Print Studio Reflow**: Dedicated `@media print` with dynamic Portrait/Landscape `@page` sizing, `table-layout: fixed`, column percentages, wrapped descriptions, repeating headers, and `break-inside: avoid` on rows, KPI cards, and charts.
9. **Multi-Layer Bank Import Deduplication (Frontend + Local DB + Go SQLite)**: Combines exact `client_tx_id`, consumption-pooled semantic matching (`date + amount + direction + wallet + normalized merchant`) across PDF/CSV/Excel/manual entries, and soft `"Mirip di Tgl Sama"` warnings when amount matches but merchant differs.
10. **Porsi Gaji (%) Optional Add-on & Budget Polish**: Additive tables (`salary_allocations`, `salary_allocation_snapshots`, `savings_goal_deposits`) keep past months isolated; Beranda shows a compact collapsed strip inside `Total Saldo Aktif` while Rencana holds the full 50/20/20/10 editor with `max`/`min` color rules, `Belum diatur` denominator exclusion, privacy masking on budget inputs, `Simpan Semua`, and Title Case display normalization.
11. **Release Notice Modal & 10-Step RPG Cozy Spotlight Tutorial**: `resolveStartupModal` distinguishes fresh installs (friendly Welcome modal offering the interactive tour) from upgrades/existing users (tabbed Changelog modal covering `V 04.04.000` down to `V 04.00.000`), persisted across `localStorage` and `app_settings`; the header `?` icon launches a hybrid spotlight cutout tour across all 6 tabs voiced by the active mascot (`Misi X / 10`), pulsing Zest Lime ring, safe click-to-advance shield, viewport-clamped dialogue box, keyboard shortcuts, and reduced-motion-safe victory celebration; clickable version badges in the header/mobile menu and Settings footer reopen Changelog anytime.
12. **Bridge API Token UI & Mobile Rule Wrapping (`V 04.04.001`)**: `BridgeTokenSection.svelte` reuses existing `card-surface`, `--bg-low`, `--zest-soft` (one-time reveal), and `--primary`/`--secondary` tokens with complete R-27 states (server-only notice, loading, error retry, empty list), zero decorative glow/dots/emoji, 44px controls, and inline 1-step revoke confirmation; `SettingsView.svelte` adds `min-w-0`, `overflow-x-hidden`, and `break-all` so long comma-separated keyword rules wrap cleanly at 390px.
13. **Bridge Token Ownership & Default Account Binding (`V 04.04.002`)**: Adds optional `Dompet Default (Opsional)` `<select>` in `BridgeTokenSection.svelte` plus wrapping `Pemilik` (`--accent-soft`) and `Dompet` (`--zest-soft`) badges on each token row and in the one-time reveal panel, keeping 390x844 mobile zero-overflow and WCAG AA contrast intact in both Light and Starlight Dark themes.
14. **Master Bridge Token & Dedicated App Admin UI (`V 04.04.003`)**: `AppAdminSection.svelte` and updated `BridgeTokenSection.svelte` introduce the `Admin` badge, `used_slots/max_app_admins` slot indicator (CLI-only limit), standalone App Admin login and personal badge linking, and `Master Bridge (CLI)` badge with revoke guard while preserving zero em dashes, 44px tap targets, and clean 390px wrapping.




