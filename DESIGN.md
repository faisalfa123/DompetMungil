# DESIGN.md: DompetMungil v3.0

## Design Read
Reading this as: Warm Craft Editorial personal and family finance web app (70% modern professional clarity, 30% warm Ghibli soul inspired by Stitch) for Indonesian households and individuals, dial **ENERGY 2 / RHYTHM 2 / MOTION 3**.

## Visual Identity & Anti-Slop Principles (R-01 to R-40)
- **Identity Motif**: Rounded botanical cards resting on soft paper-leaf tonal surfaces paired with tabular financial typography and an expressive companion avatar that reacts only to real financial events.
- **No Slop Defaults**: Zero blue-purple gradients, zero endless idle bobbing/floating animations, zero decorative emojis, zero fake numbers or mock testimonials, zero external CDN dependencies at runtime.

## Color System (R-25 WCAG AA, R-29 Palette Cap, R-34 Dual-Theme)
Neutral surface ramp plus 2 core colors (Forest Green for healthy cashflow/income, Terracotta for outflow/warnings) and 1 deliberate Warm Amber accent for goals and focal milestones.

### Light Mode (Warm Botanical Paper)
- Background Canvas: `#F7F8F4` (`on-canvas`: `#181E1A`, contrast > 14:1)
- Surface Elevated: `#FFFFFF` / Low Tonal: `#EFF2EC` / Subtle: `#E5EAE1`
- Text Primary: `#181E1A` | Text Secondary: `#3E4A42` (contrast ~9.2:1) | Text Muted: `#526056` (contrast ~6.3:1)
- Core 1 (Forest Green): `#0A5234` (on-primary `#FFFFFF`, contrast ~9.6:1), Soft Container `#DCEFE3` (`on-container` `#0B422A`)
- Core 2 (Terracotta): `#A33D26` (on-secondary `#FFFFFF`, contrast ~6.5:1), Soft Container `#FCE4DE` (`on-container` `#782412`)
- Accent (Warm Amber): `#995B00` (on-accent `#FFFFFF`, contrast ~5.4:1), Soft Container `#FCECD2` (`on-container` `#693D00`)
- Border Subtle: `#CFD7CD` | Focus Ring: `#0A5234`

### Dark Mode (Starlight Night)
- Background Canvas: `#0F1613` (`on-canvas`: `#EDF1EC`, contrast > 14:1)
- Surface Elevated: `#18221D` / Low Tonal: `#131C18` / Subtle: `#223029`
- Text Primary: `#EDF1EC` | Text Secondary: `#C2CCC4` (contrast ~10.4:1) | Text Muted: `#96A59A` (contrast ~6.2:1)
- Core 1 (Meadow Mint): `#8AD5A9` (on-primary `#063822`, contrast ~10.5:1), Soft Container `#183D2B` (`on-container` `#B4ECC9`)
- Core 2 (Warm Coral): `#FFB4A3` (on-secondary `#5C1406`, contrast ~9.3:1), Soft Container `#482018` (`on-container` `#FFD7CE`)
- Accent (Starlight Amber): `#F5BE62` (on-accent `#3E2600`, contrast ~10.2:1), Soft Container `#3D2E14` (`on-container` `#FFE0A8`)
- Border Subtle: `#2C3B33` | Focus Ring: `#8AD5A9`

## Typography (R-06)
Self-hosted via `@fontsource` so rendering is crisp offline on local LAN STB and GitHub Pages:
- **UI & Headings**: `Plus Jakarta Sans` (clean, legible Indonesian diacritics and tabular numbers, avoids generic Inter default while retaining professional authority).
- **Editorial Warmth (Selective)**: `Fredoka` (500/600) strictly for brand wordmark and primary greeting headline.
- **Currency & Numeric Data**: `Fragment Mono` with `font-variant-numeric: tabular-nums` so rupiah columns align vertically across rows, charts, and A4 print previews.

## Layout, Elevation & Dose Caps (R-05, R-10, R-11, R-12, R-13)
- **Asymmetric RHYTHM 2**: Dashboard opens with a 2:1 Hero Split (Primary Balance & Monthly Health + Contextual Companion Card), followed by an interactive 6-month Cashflow Curve paired with Category Proportions, then Wallets + Recent Activity + Bills/Goals summary.
- **Glassmorphism Dose Cap (R-10)**: Applied ONLY to the floating navigation shell (`backdrop-filter: blur(12px)`). All cards, modals, and inputs use crisp solid tonal surfaces.
- **Radius Scale (R-11)**: `8px` (inputs/small chips), `14px` (buttons/rows), `20px` (primary cards/modals), `999px` (nav sliding pill and status chips only).
- **Shadow Scale (R-12)**: Tonal surface contrast does most of the separation; subtle elevation shadows apply only to the floating nav shell, interactive modals, and mobile FAB.
- **Glow (R-13)**: Zero decorative glow.

## MOTION 3 Choreography (R-19, R-39)
Motion is bold, tactile, and strictly event-driven (ZERO infinite ambient loops):
1. **Spring Sliding Nav Pill**: Desktop navigation pill glides with spring physics to the active tab bounds.
2. **Rolling Numeric Counters**: Balance and cashflow summary totals tween smoothly when period or transactions change.
3. **Interactive SVG Cashflow Curve**: Path draws smoothly when data loads/updates, with responsive hover/keyboard point inspection.
4. **Smart Import Workbench Transitions**: Rows smoothly slide/reorder as confidence filters change or batch corrections propagate.
5. **Contextual Companion Reactions**: Companion avatar performs a brief spring nod/expression shift only when mood changes or user taps it.
6. **Accessibility Guarantee**: All transitions and tweens collapse cleanly under `@media (prefers-reduced-motion: reduce)`.

## Major Decision Log (R-31)
1. **Svelte 5 + Tailwind CSS v4 compiled to `web/`**: Produces minimal static assets (~50KB core JS) with built-in spring/tween motion while preserving Go `//go:embed web` and zero-NodeJS STB runtime.
2. **Self-hosted `@fontsource` + bundled `xlsx`/`pdfjs-dist` lazy chunks**: Guarantees 100% offline/LAN functionality without external CDN failures.
3. **2 Core + 1 Accent Color Cap**: Keeps financial state immediately scannable (green = healthy/inflow, terracotta = outflow/over-budget, amber = goal/focus) without pastel rainbow clutter.
4. **5-Layer Local Smart Classifier**: Replaces brittle keyword matching with bank noise stripping, internal transfer detection, probabilistic scoring, recurrence signals, and automatic per-merchant learning with zero external AI calls.
5. **Instant Local-First Onboarding**: Lets first-time visitors use the app immediately in IndexedDB while retaining full Go server login, family roles, and AES-256-GCM encrypted persistence.
