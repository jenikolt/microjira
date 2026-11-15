# microjira — design brief

UI rules, tokens and the frame manifest for the mockup app (`web/mockups/`, ADR 0008) and for every UI task. Read it with `docs/spec/product.md` (rules and Russian copy), `docs/spec/seed.md` (data) and `CONTEXT.md` (terms). A design session returns frames in the mockup app and `docs/design/README.md` (section 14). A Pencil name in this brief (a Lucide kebab-case name, a Pencil variable) is only a name: the `.pen` files are an archive (ADR 0008, R14).

Readers:

- The design session (`/design-mockup-task`, section 14): builds every frame of section 13 in the mockup app from this file alone.
- The worker on a UI task: builds the theme and the screens with Mantine 9.7.2 (A-2, A-14) so that they match the frames.

Marks:

- **pending** (historical mark): a value this brief added beyond product.md or seed.md. Every such value, including the later «Действия», link-editor and table-size labels, was approved on 2026-10-13: rules are now in product.md or seed.md, strings are approved copy in section 12.2. Mockups and code use them as written. Section 12 lists them all.
- **decision**: a visual or layout choice of this brief. No product rule changes.
- **new** (historical mark): a 12.2 string added by the design review after the first approval. Approved on 2026-10-13 as well; mockups and code use it as written.
- **(phase X)**: a planned feature of product.md P-1, not built yet. X is its phase: A auto-archive, R Postpone from the web, B Tags and Importance, C1 Day plan, T Telegram, P Recurrence, C2 Plan draft, E Statistics and the Final column kind, D Cycle. Unmarked text describes v1 as built.
- **pending** next to a phase mark is not historical: the value or string is new (planning session 2026-10-23) and not approved yet. The Owner approves it by reviewing the frames of section 13 in the mockup gallery, at a commit (section 14, rules 10–12).

## 1. Inputs and precedence

1. `docs/spec/product.md` wins over this brief. Copy every «…» string verbatim. A string that product.md does not define appears on a frame only if section 12.2 lists it.
2. `docs/spec/seed.md` is the only data on frames. Use names, never numeric ids. Reference `now` = Wednesday 2026-10-14 11:00 Europe/Moscow. The browser time zone equals the Owner time zone, except in frame 93. (phases A–D) Frames of planned features also use the seed.md section "Planning data" and its derived values; design-only frames may add the design-only data that this brief states (10.5, 10.7, 13).
3. product.md also wins over the earlier decision list (round 2): routes follow P-19 (`/` is the Agenda, `/projects/:projectId` is the Board; there is no `/agenda` and no `/p/:id`); orange means **Due today** (P-7), not "within 24 h"; the Agenda row ⋯ menu has only «Готово» (P-8); the mobile Board shows one Column with scrollable Column tabs (P-19), not scroll-snap.
4. The visual decisions of the Owner (2026-10-13: style, font, sizes, colors, icons) are folded into sections 2–5. The glass direction of 2026-10-22 (task 036) replaces the flat style, the colors and the radii in sections 2, 3, 4, 6, 7, 8, 9, 10, 11, 14 and 15 and adds section 16 (Motion); copy and behavior do not change, and sizes and layout change only where sections 3.3, 6.1 and 6.2 say (the floating sidebar and Drawer).
5. Anything this brief does not set: Mantine 9.7.2 defaults.

Conventions:

- Sizes are CSS px at Mantine scale 1; code writes `rem(13)`.
- "text" = `--mantine-color-text`; "dimmed" = `--mantine-color-dimmed`; "border" = `--mj-border` (section 3.2).
- «+ X» in product.md is drawn as the Lucide `plus` icon followed by «X»: «+ Проект» = plus + «Проект».
- A Completed Card is **dimmed** (P-6). **Muted** (CONTEXT.md) is only the "no Reminders" flag.
- "R14" = the Owner's planning decision on the design hand-back: frame names, dark variants only for the Board, the Task modal and Settings, `README.md`, the committed `.pen` file (section 14). Since 2026-10-25 (ADR 0008) R14 is an archive rule: every `docs/design/*.pen` is history, and no session opens one.

## 2. Style

«macOS glass» (the Owner's direction of 2026-10-22, `design.pen`; the flat v1 look is history in `design_old.pen`). Compact like before; the surfaces are translucent glass over a wallpaper.

- Glass surface = a translucent token fill + `backdrop-filter: blur(<n>px) saturate(180%)` (write `-webkit-backdrop-filter` too, Safari) + a 1 px border `--mj-glass-edge` (the inner edge) + a soft shadow in `--mj-glass-shadow`. The glass surfaces, with their fill, blur, radius and shadow:

  | Surface | Fill | Blur | Radius | Shadow |
  |---|---|---|---|---|
  | Desktop sidebar (6.1) | `--mj-sidebar-bg` | 30 | 14 | `0 8px 24px var(--mj-glass-shadow)` |
  | Mobile Drawer (6.2) | `--mj-sidebar-bg` | 30 | 14 | `0 8px 24px var(--mj-glass-shadow)` |
  | Mobile header (6.2) | `--mantine-color-body` | 24 | 0, 1 px bottom border `--mj-border` instead of the edge | none |
  | Desktop header, scrolled (6.1) | `--mantine-color-body` | 24 | 0, 1 px bottom border `--mj-border` instead of the edge | none |
  | Card (7.3) | `--mj-card-bg` | 16 | 10 | `0 1px 2px rgba(0,0,0,0.06), 0 6px 16px var(--mj-glass-shadow)` |
  | Menu dropdown (9.1); (phase E) chart tooltip (10.8) | `--mj-dropdown-bg` | 40 | 10 | `0 24px 60px var(--mj-glass-shadow), 0 2px 6px rgba(0,0,0,0.1)` |
  | Popover (8.2; phases B–P: 8.6, 8.7), Select / Combobox / TagsInput / MultiSelect dropdown | `--mj-dropdown-bg` | 40 | 14 | as the Menu |
  | Modal, Task modal, Lightbox (8, 9) | `--mantine-color-body` | 40 | 14 | as the Menu |
  | Login panel (10.1) | `--mj-card-bg` | 40 | 16 | `0 24px 60px var(--mj-glass-shadow)` |
  | (phase E) Statistics block (10.8): the Card surface, without hover or press states | `--mj-card-bg` | 16 | 10 | as the Card |

- Columns and list group header bars are a translucent fill (`--mj-column-bg`) without blur, edge or shadow. The desktop header is transparent at scroll position 0 and glass while the page is scrolled (6.1). Inputs and default buttons are translucent too (`--mj-input-bg`, 3.2) but have no blur.
- (phases C2, D) Two group header bars of the Day plan take a light variant fill in place of `--mj-column-bg`, still without blur, edge or shadow: the Plan draft bar `--mantine-color-blue-light`, the Conflicts bar `--mantine-color-orange-light` (10.7).
- Pencil has no dashed stroke (README deviation 3). (phase C2) A Plan draft row is marked by a 2 px solid primary bar at its left edge, never by a dashed outline (10.7).
- Wallpaper: `design.pen` draws a 3×3 mesh gradient of `wall.1`…`wall.9` behind the whole app (login included). CSS cannot draw a mesh gradient; code approximates it on `body`: `background-color: var(--mj-wall-5)` and nine `radial-gradient(at <x> <y>, var(--mj-wall-<n>) 0, transparent 60%)` layers at the mesh points (x, y in %: 1 = 0 0, 2 = 50 0, 3 = 100 0, 4 = 0 50, 5 = 42 58, 6 = 100 50, 7 = 0 100, 8 = 50 100, 9 = 100 100), `background-attachment: fixed`, `min-height: 100dvh`. The image layers paint over Mantine's translucent body color.
- Fallback (**decision**): under `@supports not ((backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px)))` every glass surface uses its fill at alpha 1 (same hue, opaque). `backdrop-filter` needs no secure context, so plain HTTP on a LAN address works (ADR 0005).
- Animate only `transform` and `opacity`; `backdrop-filter` stays static (section 16).
- The window chrome of the desktop frames (12 px outer radius, `window-stroke` border, the macOS «traffic lights» in the sidebar top row) is mockup decoration. The app draws none of it: fake window controls on a web page mislead (Owner decision D3, 2026-10-22).
- Color shows state only: red = Overdue and overrun; orange = Due today; green = Final column and Completed check; blue (primary) = primary buttons, focus, checked controls; links are blue too (Mantine's anchor color, 3.2). The colors are the Apple system colors (3.2). Project colors appear only as 8 px dots and as the swatches of the Project modal. (phase B) Tags have no color (P-23): Tag chips are neutral. (phase E) One exception: the `/stats` charts color their series with the chart colors of 3.2, and Project series with the Project dot colors (10.8). No state color appears on `/stats`.
- Density: body text 13 px; inputs and buttons 36 px high; list rows 40 px; sidebar items 32 px.
- Two themes, light and dark, chosen with «Авто / Светлая / Тёмная» (P-19). Default «Авто» follows the OS.
- No drag handles: the whole Card, Column header or sidebar item is the drag source (desktop only, A-14.8). Each drag source is also its own activator node (`setActivatorNodeRef`), so a key pressed on a child (the ⋯ button, its Menu items, the Column rename input) never starts a drag.
- Keyboard drag (**decision**): `useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates, keyboardCodes: { start: ['Space'], cancel: ['Escape'], end: ['Space', 'Tab'] } })`. Space picks up and drops, Esc cancels, Enter keeps its meaning: it opens the Card and follows the sidebar link. The @dnd-kit/core 6.3.1 default also starts a drag on Enter and calls `preventDefault`, which would block both.

## 3. Tokens

### 3.1 Theme (`web/src/theme/theme.ts`, `createTheme`)

Only real Mantine 9.7.2 keys. Pencil variables use the same names (section 14).

| Token | createTheme key | Value |
|---|---|---|
| Font | `fontFamily` | `'Inter Variable', -apple-system, 'Segoe UI', Roboto, sans-serif` |
| Heading font | `headings.fontFamily` | the same string (Mantine keeps a separate system stack for headings unless this key is set) |
| Monospace | `fontFamilyMonospace` | Mantine default: `ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, Liberation Mono, Courier New, monospace` |
| Font sizes | `fontSizes` | xs 11, sm 12, md 13, lg 15, xl 18 |
| Line heights | `lineHeights` | xs `'16px'`, sm `'18px'`, md `'20px'`, lg `'22px'`, xl `'26px'`; md is the body line height |
| Weights | `fontWeights` | regular `'400'`, medium `'500'`, bold `'600'` (Mantine 9 default medium is 600; Button, Input label and Badge read these keys) |
| Headings | `headings.fontWeight`, `headings.sizes` | weight `'600'`; h1 20 / `'28px'`; h2 16 / `'24px'`; h3 14 / `'20px'`; h4–h6 unused |
| Radius scale | `radius` | xs 4, sm 6, md 8, lg 10, xl 14 (glass; v1 was 2/4/6/8/12) |
| Default radius | `defaultRadius` | `'lg'` = 10 px: Buttons, inputs, ActionIcon, NavLink, Menu dropdown, quick add and the Card focus ring are 10 in the frames. Other radii of the frames: Menu item 6 (sm), Deadline chip 6 (sm), Skeleton 6 (sm), list group header bar 6 (sm), Card 10 (lg), Column and ghost column 12 (custom, not a scale step), filter Chip 14 (xl, a pill at 28 px), Popover, Modal, Task modal, Lightbox, sidebar and Drawer 14 (xl), login panel 16 (custom), Badge 9 (circle) |
| Spacing | `spacing` | xs 10, sm 12, md 16, lg 20, xl 32 (Mantine defaults, written out) |
| Breakpoints | `breakpoints` | Mantine defaults; `sm` = `'48em'` is the mobile switch (P-19) |
| Primary | `primaryColor`, `primaryShade` | `'blue'`; `{ light: 6, dark: 5 }` (unchanged) over the custom `blue` tuple below: blue.6 `#007AFF` light, blue.5 `#0A84FF` dark. Filled hover: light = the next shade blue.7 `#0066D6` (Mantine rule; equals `primary-hover`); dark = `#409CFF` (`primary-hover`), set as `--mantine-color-blue-filled-hover` in the dark branch of `cssVariablesResolver`, because Mantine's next shade (blue.6) is the light primary |
| Light text | `black` | `'#1D1D1F'` (Mantine uses `black` as the light `--mantine-color-text`) |
| White | `white` | `'#ffffff'` |
| Palettes | `colors` | Custom 10-shade tuples for `blue`, `red`, `orange` and `green` (**decision**). Mantine reads shade 6 in light and shade 5 in dark for filled colors (red Badge, red Button, orange Alert icon) and shade 4 for the dark anchor. Those shades get the design values; the other shades keep Mantine's default values: blue 4 `#409CFF`, 5 `#0A84FF`, 6 `#007AFF`, 7 `#0066D6`; red 5 `#FF453A`, 6 `#FF3B30`; orange 5 `#FF9F0A`, 6 `#FF9500`; green 5 `#30D158`, 6 `#34C759`. Every other palette stays Mantine's default. The `-light` variant colors come from 3.2 (`primary-light`, `red-light`, `orange-light`, `gray-light`) |
| Shadows | `shadows` | Mantine defaults stay for the components the frames do not restyle (notification, Tooltip); the glass surfaces of section 2 set their own shadows |
| Layout numbers | `other` | section 3.3 |

Component overrides (`components`). Every other component keeps Mantine defaults.

| Component | Override | Reason |
|---|---|---|
| Inputs, `Button`, `Chip`, `Tabs`, `Menu` | none. Mantine's default size is already `sm`: inputs and buttons 36 px high (same on mobile), text = fontSizes.sm 12 px, Menu items 12 px, Menu labels 11 px | Owner's visual decision "component size sm" |
| `InputWrapper` | `vars`: `--input-description-size` and `--input-error-size` = `var(--mantine-font-size-xs)` | Mantine computes sm − 2 px = 10 px; the brief wants 11 px |
| `NavLink` | `styles`: root padding `6px 8px`, radius lg (10); label 13 px (`md`), weight 500. `vars` for the active item: `--nl-bg` and `--nl-hover` = `var(--mj-active)`, `--nl-color` = `var(--mantine-color-text)`. The hover of other items is a CSS rule, not a variable, in Mantine: `classNames` `{ root: 'mj-nav', section: 'mj-nav-section' }` with two rules in `theme/global.css`: `.mj-nav:not([data-active], [aria-current='page']):hover { background: var(--mj-hover); }` (specificity 0-3-0: it beats Mantine's gray.0 hover and leaves the active item on `--nl-hover`; a plain `.mj-nav:hover` ties with Mantine's active-hover rule and wins by load order) and `.mj-nav-section[data-position='left'] { margin-inline-end: rem(8px); }` (an inline `styles.section` margin would also move the right-section Badge) | sidebar item 32 px high, icon gap 8 px; Mantine's label is 12 px, its active item is blue, its hover is gray.0 (in v1 invisible on the gray.0 sidebar; in glass an opaque gray on a translucent panel), and its section margin is spacing.sm = 12 px |
| `Modal` | `styles.title`: 16 px, line height 24 px, weight 600; radius xl (14); the content is the glass surface of section 2 (fill `--mantine-color-body`, blur 40, edge, shadow); overlay `--mj-overlay`, no overlay blur | Mantine's title is 13 px / 400; glass (section 2) |
| `Menu`, `Popover`, `Combobox` | dropdown: the glass surface of section 2 (fill `--mj-dropdown-bg`, blur 40, border `--mj-glass-edge`, shadow); radius lg (10) for Menu, xl (14) for Popover and Combobox; Menu item radius sm (6), 32 px high, padding 0 10, icon gap 10 | glass (section 2) |
| `Chip` | radius xl (14, a pill), padding 0 16, unchecked border `--mj-input-border` | frames 20–24 |
| `ActionIcon` | `defaultProps`: `variant: 'subtle'`; `vars` for subtle: `--ai-color: var(--mantine-color-dimmed)`, `--ai-hover: var(--mj-hover)`, `--ai-hover-color: var(--mantine-color-text)` | quiet icon buttons; Mantine's subtle gray hover is near-black in dark |
| `EmptyState` | `vars`: root `--empty-state-indicator-size: rem(24)`. Everything else stock (size md): gap 10 px between icon, title and actions; title per section 4 | Mantine sizes the icon in CSS (`svg { width: 1em; height: 1em }` at font-size = indicator size), so a Lucide `size={24}` still renders at 48 px (md) |
| `RichTextEditor` | `styles`: control `{ minWidth: rem(26), height: rem(26), '--control-icon-size': rem(16) }`, toolbar `{ columnGap: rem(8) }`. Dimmed icons through `classNames.control` = `mj-rte-control` with `.mj-rte-control:not([data-active], :hover) { color: var(--mantine-color-dimmed); }` in `theme/global.css`; an inline color would hide the hover color (bright) and the active color (primary light) | stock subtle: 32 px controls, 20 px icons, 12 px group gap (spacing.sm), icons gray.7 / dark.1 |
| `SegmentedControl` (phase B; also phase E) | `styles`: root background `var(--mj-chip-bg)`, radius lg (10); `vars`: `--sc-color: var(--mj-card-bg)` (the indicator), `--sc-shadow: 0 1px 2px rgba(0,0,0,0.06)`; indicator radius md (8); active label text color, other labels dimmed | Mantine's root is an opaque gray.1 / dark.8 block and its indicator white / dark.5: holes in the glass (section 2) |
| `Pill` (inside `TagsInput` and `MultiSelect`; phase B) | `styles`: root background `var(--mj-chip-bg)`, text color text; radius xl (a pill, as the Tag chip of 7.3) | Mantine's pill is an opaque gray.1 / dark.7 |

Mobile only (< 48em), **decision**: text inside inputs is 16 px (iOS Safari zooms the page when an input with smaller text gets focus). Input height stays 36 px.

### 3.2 App colors (`cssVariablesResolver`, exported from `theme.ts`)

Mantine's `MantineProvider` prop `cssVariablesResolver` adds the `--mj-*` variables per color scheme and overrides the Mantine variables marked "Mantine" (their Mantine defaults differ from the design). The values equal the Pencil variables of `design.pen` (README section 2). An 8-digit hex is `#RRGGBBAA`: most glass colors are translucent on purpose.

| Variable | Used for | Light | Dark |
|---|---|---|---|
| `--mantine-color-body` (Mantine) | Modal, Task modal, Lightbox and mobile header fill (glass, section 2); the page background is the wallpaper | `#FFFFFFB8` | `#1C1C1EB3` |
| `--mj-sidebar-bg` | sidebar, Drawer, Task modal right pane | `#F5F5F7A6` | `#2C2C2E99` |
| `--mj-column-bg` | Column; Agenda and Timesheet group header bars | `#FFFFFF52` | `#FFFFFF0D` |
| `--mj-card-bg` | Card, login panel | `#FFFFFFD9` | `#3A3A3CB3` |
| `--mj-border` | every 1 px divider: header bottom, sidebar bottom block, rows, mobile tabs, panels | `#0000001A` | `#FFFFFF1A` |
| `--mj-border-hover` | Card border on hover; drag placeholder border | `#00000029` | `#FFFFFF2E` |
| `--mantine-color-text` (Mantine; light via `black`) | text | `#1D1D1F` | `#F5F5F7` |
| `--mantine-color-dimmed` (Mantine) | dimmed text and icons | `#6E6E73` | `#98989D` |
| `--mantine-color-bright` (Mantine) | `EmptyState` title | `#000000` | `#FFFFFF` |
| `--mj-hover` | sidebar item hover, icon button hover | `#0000000A` | `#FFFFFF12` |
| `--mj-card-hover` | Card fill on hover (section 16); hover of icon buttons on a Card or inside a list row (`--ai-hover`) | `#FFFFFFF2` | `#48484ACC` |
| `--mj-active` | active sidebar item | `#00000012` | `#FFFFFF1F` |
| `--mj-row-hover` | list row hover (Agenda, Archive, Timesheet) | `#FFFFFF80` | `#FFFFFF0D` |
| `--mj-overdue` | Overdue chip text and icon; overrun Spent time; «Перерасход» | `#FF3B30` | `#FF453A` |
| `--mj-overdue-bg` | Overdue chip background | `#FF3B301A` | `#FF453A2E` |
| `--mj-due-today` | Due today chip text and icon | `#FF9500` | `#FF9F0A` |
| `--mj-due-today-bg` | Due today chip background | `#FF95001F` | `#FF9F0A2E` |
| `--mj-chip-bg` | default and Completed Deadline chip background | `#7878801F` | `#7878803D` |
| `--mj-final` | Final column icon, Completed check, «Подключено» icon | `#34C759` | `#30D158` |
| `--mj-completed-opacity` | Completed Card | `0.6` | `0.6` |
| `--mj-glass-edge` (new) | the 1 px inner edge of every glass surface (section 2) | `#FFFFFFA6` | `#FFFFFF1F` |
| `--mj-glass-shadow` (new) | the color of the glass shadows (section 2) | `#1F26471F` | `#00000073` |
| `--mj-wall-1` … `--mj-wall-9` (new) | wallpaper (section 2), mesh points left to right, top to bottom | 1 `#E8EEF8`, 2 `#EFEAF6`, 3 `#F6ECF0`, 4 `#E3EAF6`, 5 `#ECE9F5`, 6 `#F6EBE8`, 7 `#E4EFF3`, 8 `#EAE8F6`, 9 `#F6F0E6` | 1 `#15171E`, 2 `#1A1720`, 3 `#1D161C`, 4 `#161A24`, 5 `#1A1924`, 6 `#1F181D`, 7 `#151B20`, 8 `#191722`, 9 `#1C1719` |
| `--mj-dot-<color>` (new) | Project color dots and Project modal swatches (below) | see below | see below |
| `--mj-dropdown-bg` (new) | Menu, Popover, Combobox dropdown fill | `#F6F6F8CC` | `#2C2C2EC7` |
| `--mj-input-bg` (new) | input field and default Button fill | `#FFFFFFCC` | `#FFFFFF14` |
| `--mj-input-border` (new) | input field, default Button and unchecked Chip border | `#0000001F` | `#FFFFFF1F` |
| `--mj-input-disabled-bg` (new) | disabled input fill | `#7878801A` | `#FFFFFF0A` |
| `--mj-overlay` (new) | Modal and Drawer overlay | `#00000026` | `#00000066` |
| `--mj-switch-track` (new) | unchecked Switch track | `#7878803D` | `#78788052` |
| `--mj-skeleton` (new) | Skeleton | `#7878801F` | `#FFFFFF14` |
| `--mj-progress-track` (new) | Progress track | `#7878801F` | `#FFFFFF1A` |
| `--mj-scroll-thumb` (new) | Board canvas scrollbar thumb | `#00000033` | `#FFFFFF40` |
| `--mj-chart-1` … `--mj-chart-6` (phase E) | `/stats` series in this order (10.8) | 1 `#2A78D6`, 2 `#EB6834`, 3 `#1BAF7A`, 4 `#EDA100`, 5 `#E87BA4`, 6 `#6250D6` | 1 `#3987E5`, 2 `#D95926`, 3 `#199E70`, 4 `#C98500`, 5 `#D55181`, 6 `#9085E9` |
| `--mj-chart-other` (phase E) | `/stats` series «Другое» | `#8E8E93` | `#8E8E93` |
| `--mj-chart-none` (phase E) | `/stats` series «Без тегов» | `#AEAEB2` | `#636366` |
| primary (Mantine, 3.1 tuple) | filled buttons, focus ring, checked Chip / Switch / Menu radio, active mobile tab | `#007AFF` | `#0A84FF` |
| `--mantine-color-blue-filled-hover` (Mantine) | filled primary hover (`primary-hover`) | `#0066D6` | `#409CFF` |
| `--mantine-color-blue-light` (Mantine) | light variant background (`primary-light`) | `#007AFF1F` | `#0A84FF33` |
| `--mantine-color-anchor` (Mantine) | links: Description links, `Anchor` | `#007AFF` | `#409CFF` |
| `--mantine-color-error` (Mantine) | input error text and border | `#FF3B30` | `#FF453A` |
| `--mantine-color-red-light` (Mantine) | offline banner, red light Alert (`red-light`) | `#FF3B301A` | `#FF453A2E` |
| `--mantine-color-orange-light`, `--mantine-color-orange-text` (Mantine) | conflict Alert (`orange-light`, `orange-text`) | `#FF95001F`, `#C93400` | `#FF9F0A2E`, `#FF9F0A` |
| `--mantine-color-gray-light` (Mantine) | archived Alert (`gray-light`) | `#7878801F` | `#7878803D` |
| `--mantine-color-default-color`, `--mantine-color-default-hover` (Mantine) | default Button text and hover (`default-btn-text`, `default-btn-hover`) | `#1D1D1F`, `#FFFFFFF2` | `#F5F5F7`, `#FFFFFF1F` |
| Overdue badge (Mantine `Badge color="red"` filled, 3.1 tuple) | sidebar badges | `#FF3B30` | `#FF453A` |

Pencil also has `dropdown-border` (`#FFFFFFB3` / `#FFFFFF24`), `switch-border` (transparent), `white` (`#ffffff`) and `window-stroke` (`#00000026` / `#FFFFFF26`). The frames draw Menu and Popover borders with `glass-edge`, so code needs no `dropdown-border`; `window-stroke` is mockup chrome (section 2); `white` is Mantine's `white`.

Project color dot = `var(--mj-dot-<color>)`, Apple system colors with their own dark values (**decision**: the dots no longer read `--mantine-color-<color>-6`):

| Color | Light | Dark |
|---|---|---|
| blue | `#007AFF` | `#0A84FF` |
| cyan | `#32ADE6` | `#64D2FF` |
| teal | `#30B0C7` | `#40CBE0` |
| green | `#34C759` | `#30D158` |
| yellow | `#FFCC00` | `#FFD60A` |
| orange | `#FF9500` | `#FF9F0A` |
| red | `#FF3B30` | `#FF453A` |
| grape | `#AF52DE` | `#BF5AF2` |

Do not use `c="red"` or `c="orange"` for state text: Mantine resolves `--mantine-color-<color>-text` to shade 4 in dark, not the values above. Use the `--mj-*` variables.

Chart colors (phase E, **decision**): six hues in a fixed order, checked for color-vision deficiency against the Statistics block fill over the wallpaper. Every adjacent pair keeps ΔE ≥ 8.4 under simulated deficiency and ≥ 19 for normal vision, in both themes. The order is the safety, so keep it; a seventh series folds into «Другое». In light, slots 3–5 are below 3:1 against the block, so the legend names every series with its total (10.8). Red, orange and green keep their state meaning everywhere else; `/stats` shows no state.

### 3.3 Layout numbers (`theme.other`)

| Key | Value | Meaning |
|---|---|---|
| `sidebarWidth` | 240 | desktop sidebar (AppShell navbar width): the glass panel is 232 wide, 8 px from the top, left and bottom of the viewport, so the main area still starts at 240 |
| `sidebarInset` | 8 | gap between the viewport edge and the floating sidebar or Drawer |
| `headerHeight` | 48 | AppShell header, Task modal header |
| `drawerWidth` | 232 | mobile Drawer panel, floating 8 px from the top, left and bottom (frame 94; v1 was 280, see README deviations) |
| `columnWidth` | 300 | Column |
| `columnGap` | 12 | gap between Columns |
| `cardGap` | 6 | gap between Cards |
| `cardPadding` | `'8px 10px'` | Card padding |
| `cardTitleLines` | 3 | Card Title clamp |
| `taskModalWidth` | 960 | Task modal on desktop |
| `taskModalSidebarWidth` | 320 | right pane of the Task modal (left pane 640 ≈ 67 %, P-15 "≈65 % / ≈35 %") |
| `listMaxWidth` | 960 | Agenda, Archive, Timesheet content |
| `settingsMaxWidth` | 640 | Settings content |
| `pagePadding` | 24 (mobile 16) | list pages and Settings |
| `boardPadding` | 16 | Board toolbar and Columns |

Frames: desktop 1440×900, mobile 390×844 (A-15). The mobile layout applies below 48em (768 px).

## 4. Typography

Inter Variable everywhere. Sentence case everywhere (P-20); no uppercase transforms. Durations, counts and dates use tabular figures (`font-variant-numeric: tabular-nums`).

| Element | Size / line height | Weight | Color |
|---|---|---|---|
| Page title in the header (`Title order={1}`) | 20 / 28 | 600 | text |
| Task modal Title | 20 / 28 | 600 | text |
| Dialog title (Modal title), Settings section title (h2) | 16 / 24 | 600 | text |
| Task modal block titles «Время», «Вложения» (h3); (phase E) Statistics block titles | 14 / 20 | 600 | text |
| Wordmark «microjira» (sidebar, drawer, login) | 15 / 22 | 600 | text |
| `EmptyState` title (Mantine size md, stock) | 15 / 1.3 (19.5) | 600 | `--mantine-color-bright`: `#000000` light, `#FFFFFF` dark |
| Body text, Description, list row Title | 13 / 20 | 400; list row Title 500 | text |
| Card Title | 13 / 20, at most 3 lines | 500 | text |
| Column name, Agenda group header, Timesheet day header | 13 / 20 | 600 | text |
| Sidebar item | 13 / 20 | 500 | text |
| Column count, «Скоро» day sub-header, breadcrumb, property label, caption, hint | 12 / 18 | 400 (sub-header 500) | dimmed |
| Button, input, Select, Chip, Tab, Menu item (Mantine size sm) | 12 / 18 | Button 500, others 400 | — |
| Input label | 12 / 18 | 500 | text |
| Input description, input error | 11 / 16 | 400 | dimmed / Mantine error red |
| Card meta row, Deadline chip, sidebar section label «Проекты» | 11 / 16 | 400; chip 500; section label 500 | dimmed or state color |
| (phase B) Tag chip; (phase C2) Plan draft reason chip | 11 / 16 | 400; reason chip 500 | dimmed; reason chip text |
| (phase E) Chart axis ticks | 11 / 16 | 400 | dimmed |
| (phase E) Chart legend and tooltip | 12 / 18 | 400 | name text, value dimmed |
| Badge (Mantine size sm, filled) | 10 | 600 | white |

## 5. Icons

Lucide only (A-14.10). Pencil uses its built-in Lucide set (kebab-case names); code uses `lucide-react` 1.55.0 exports (PascalCase; every name below exists in 1.55.0). Stroke width 2 (Lucide default). Sizes: 16 px in UI controls, 14 px in Column headers, hints and small buttons, 12 px in the Card meta row and chips. An icon takes the color of its label unless the table says otherwise; sidebar and menu icons are dimmed, the active sidebar item's icon is text. Where a name clashes with another import (`Link` of @mantine/tiptap or react-router, `Image` of @tiptap/extension-image, Mantine `Image`, `Table`, `Code`, `List`, `Calendar` of @mantine/dates), import the alias: `LinkIcon`, `ImageIcon`, `TableIcon`, `CodeIcon`, `ListIcon`, `CalendarIcon` (all exported by lucide-react 1.55.0).

| Meaning | Pencil (Lucide) | `lucide-react` | Size | Color |
|---|---|---|---|---|
| «Сроки» | calendar-clock | `CalendarClock` | 16 | dimmed |
| «Журнал времени» | timer | `Timer` | 16 | dimmed |
| «+ Проект», «Новая задача», «+ Колонка», «+ Добавить задачу», «Добавить» | plus | `Plus` | 16 (14 in Columns) | label color |
| «Настройки» | settings | `Settings` | 16 | dimmed |
| «Выйти», «Выйти на всех устройствах» | log-out | `LogOut` | 16 | dimmed in the sidebar, label color on the Settings button |
| (phase M) «Скопировать» (an ActionIcon in the right section of a read-only field) | copy | `Copy` | 16 | dimmed |
| Theme «Авто» / «Светлая» / «Тёмная» | sun-moon / sun / moon | `SunMoon` / `Sun` / `Moon` | 16 | dimmed |
| Search «Поиск» | search | `Search` | 16 | dimmed |
| Every ⋯ menu; aria-label and Tooltip «Действия» (12.2, **pending**) | ellipsis | `Ellipsis` | 16 | dimmed |
| Close (Task modal, mobile search); the lightbox and the drawer use their stock `CloseButton` | x | `X` | 16 | dimmed |
| Final column header, Completed Card, «Подключено» | circle-check | `CircleCheck` | 14 (16 in Settings) | `--mj-final` |
| Deadline | calendar | `Calendar` | 12 in chips, 16 in «Срок» | chip color |
| Spent time / Estimate | clock | `Clock` | 12 | item color |
| Checklist progress | list-checks | `ListChecks` | 12 | dimmed |
| Attachments | paperclip | `Paperclip` | 12 (16 in the panel) | dimmed |
| Muted | bell-off | `BellOff` | 12 | dimmed |
| «Переместить» (Columns) | arrow-right-left | `ArrowRightLeft` | 16 | dimmed |
| «Переместить в проект…» (**decision**) | folder-input | `FolderInput` | 16 | dimmed |
| «Выше» / «Ниже» | arrow-up / arrow-down | `ArrowUp` / `ArrowDown` | 16 | dimmed |
| «Сдвинуть влево» / «Сдвинуть вправо» | arrow-left / arrow-right | `ArrowLeft` / `ArrowRight` | 16 | dimmed |
| «Переименовать», «Редактировать проект», edit a Time entry | pencil | `Pencil` | 16 | dimmed |
| «Открыть» (Card menu, P-5) | maximize-2 | `Maximize2` | 16 | dimmed |
| «В архив», «Архивировать все», «Архив», «Задача в архиве» | archive | `Archive` | 16 | dimmed |
| «Восстановить» | archive-restore | `ArchiveRestore` | 16 | label color |
| «Удалить» (every place; an icon-only trash button has aria-label «Удалить») | trash-2 | `Trash` (in 1.55.0 `Trash2` is an alias of `Trash`, same glyph) | 16 | red in menus |
| Hints, info banner, «Бот не настроен» | info | `Info` | 14 / 16 | dimmed / blue |
| Warnings: offline banner, conflict banner, Telegram errors, error notifications | triangle-alert | `TriangleAlert` | 16 | state color |
| «Повторить» | rotate-cw | `RotateCw` | 16 | label color |
| «Обновить» | refresh-cw | `RefreshCw` | 16 | label color |
| «Подключить Telegram», «Открыть в Telegram», «Отправить тест» | send | `Send` | 16 | label color (Lucide has no brand icons) |
| «Отключить» | unlink | `Unlink` | 16 | label color |
| «Скачать архив» | download | `Download` | 16 | label color |
| Timesheet «‹» / «›» | chevron-left / chevron-right | `ChevronLeft` / `ChevronRight` | 16 | dimmed |
| Empty states | calendar-check (Agenda), folder-plus (no Projects), search-x («Ничего не найдено»), archive (Archive), timer (Timesheet), file-question-mark (not found), triangle-alert (Board error); (phase C1) calendar-days (Day plan); (phase E) chart-column (Statistics) | `CalendarCheck`, `FolderPlus`, `SearchX`, `Archive`, `Timer`, `FileQuestionMark`, `TriangleAlert`, `CalendarDays`, `ChartColumn` | 24 (needs the `EmptyState` override of 3.1) | dimmed |
| (phase C1) «План»: sidebar, «План» row of the Task modal | calendar-days | `CalendarDays` | 16 | dimmed in the sidebar, label color in the row |
| (phase E) «Статистика» | chart-column | `ChartColumn` | 16 | dimmed |
| (phase C1) Pool column (header, mobile tab) | inbox | `Inbox` | 14 | dimmed |
| (phase B) High effective Importance (Card, Day plan rows) | chevrons-up (chosen by the Owner on 2026-10-25, task 046) | `ChevronsUp` | 12 | text (**decision**: stronger than the dimmed meta, but no state color) |
| (phase P) Recurrence (Card, «Повтор» row) | repeat | `Repeat` | 12 on the Card, 16 in the row | dimmed on the Card, label color in the row |
| (phase B) Board Tag filter | tag | `Tag` | 14 | dimmed |
| (phase R) «Перенести срок» | calendar-chevrons-right | `CalendarChevronsRight` | 16 | dimmed |
| (phase C1) «В план…» | calendar-plus | `CalendarPlus` | 16 | dimmed |
| (phase C1) «Добавить из пула» | list-plus | `ListPlus` | 16 (14 in a compact Button) | label color |
| (phase C1) «Правила дней» | calendar-cog | `CalendarCog` | 16 | label color |
| (phase C2) «Предложить план», Plan draft header bar | sparkles | `Sparkles` | 16; 14 in the header bar | label color; primary in the header bar |
| (phase C2) «Принять всё» | check-check | `CheckCheck` | 14 | label color |
| (phases C1, D) Day plan warning line, Conflicts header bar | triangle-alert | `TriangleAlert` | 12 in the warning line, 14 in the header bar | `--mantine-color-orange-text` |
| (phase T) «Кнопки в напоминаниях» order and remove | arrow-left / arrow-right / x | `ArrowLeft` / `ArrowRight` / `X` | 14 | dimmed |

Editor toolbar (P-10), 16 px, dimmed, in this order: bold `Bold`, italic `Italic`, strikethrough `Strikethrough`, code `Code` | heading-1 `Heading1`, heading-2 `Heading2`, heading-3 `Heading3` | list `List`, list-ordered `ListOrdered`, list-checks `ListChecks` | text-quote `TextQuote`, square-code `SquareCode` | link `Link`, table `Table`, image `Image` | undo-2 `Undo2`, redo-2 `Redo2` (`|` = group gap). @mantine/tiptap ships its own Tabler-style icons: pass each Lucide component through the control's `icon` prop. The editor module imports `CodeIcon`, `ListIcon`, `LinkIcon`, `TableIcon` and `ImageIcon` (name clashes, see above). The 16 px size and the dimmed color need the `RichTextEditor` override of 3.1.

Icons drawn inside Mantine components stay as shipped: Select chevron, `CloseButton` (dialog close, search clear), check marks of Checkbox, Chip, `Menu.CheckboxItem` and `Menu.RadioItem`, PasswordInput toggle, date-picker arrows, `Menu.Sub` chevron, Scroller controls, `Burger`, `Loader`. Pencil draws them with the closest Lucide icon (chevron-down, x, check, eye, chevron-left / chevron-right, menu).

## 6. App shell

### 6.1 Desktop (≥ 48em)

```
  wallpaper (section 2) behind everything
  .-------------.
 ( microjira     ) Работа [...]            [Q Поиск      ] [+ Новая задача] [(*)]   48 header,
 (               )-----------------------------------------------------------------  transparent,
 ( [o] Сроки  3  ) banner (only when shown)                                          1 px bottom border
 ( [d] План      )-----------------------------------------------------------------  <- phase C1
 ( [t] Журнал    ) page content
 (     времени   )
 ( [c] Статистика)                                                                    <- phase E
 ( Проекты       )
 (  * Дом     1  )
 (  * Работа  1  )
 (  * Ремонт  1  )
 (  + Проект     )
 (---------------)
 ( (i) Время...  )  <- time-zone hint, only when shown
 ( [s] Настройки )
 ( [x] Выйти     )
  '-------------'
 8 + 232 glass panel, 8 px from top, left, bottom   main area from x = 240, 1200 at 1440
```

Mantine `AppShell` with `layout="alt"` (the sidebar spans the full height), `navbar={{ width: 240, breakpoint: 'sm', collapsed: { mobile: true } }}`, `header={{ height: 48 }}`.

Sidebar (`AppShell.Navbar`, width 240): the navbar itself is transparent and borderless; inside it a floating glass panel (section 2) of 232 px, 8 px from the top, left and bottom of the viewport: fill `--mj-sidebar-bg`, blur 30, border `--mj-glass-edge`, radius 14, shadow `0 8px 24px var(--mj-glass-shadow)`. No right border.

- Top row, 52 px (frame value): wordmark «microjira» (15/22, 600), 16 px from the left of the panel. No logo. No traffic lights (section 2, D3): the frames reserve 84 px for them on the left; the app does not.
- Items are `NavLink`s: 32 px high, 8 px inset from both panel edges, 2 px apart, radius 10, icon 16 + 8 px gap, label 13/20 500.
  - «Сроки» (calendar-clock), right: Badge with the total Overdue count, hidden when 0 (P-8). Seed: 3.
  - (phase C1) «План» (calendar-days), no Badge.
  - «Журнал времени» (timer).
  - (phase E) «Статистика» (chart-column), no Badge.
  - Order (P-19): «Сроки», «План», «Журнал времени», «Статистика». Every frame with the sidebar shows all four items (the shared sidebar component, section 13).
- 16 px gap, then the section label «Проекты» (**pending**): 11/16, 500, dimmed, 24 px high, 8 px inset.
- Project items in sidebar order (P-2): left an 8 px color dot, the name (one line, ellipsis), right a Badge with the Project's Overdue count, hidden when 0. Seed: «Дом» (teal) 1, «Работа» (blue) 1, «Ремонт» (orange) 1. Desktop: drag & drop reorders them (keyboard: Space, section 2; Enter follows the link).
- «+ Проект»: plus + «Проект», dimmed; opens the Project modal (section 9.6).
- Bottom block, pinned to the bottom, 1 px border on top, 8 px padding:
  - time-zone hint (P-7), only when the browser zone differs from the Owner time zone: info 14 + «Время показано в поясе Europe/Moscow», 11/16 dimmed, wraps;
  - «Настройки» (settings);
  - «Выйти» (log-out).
- States: text color, dimmed icon; hover background `--mj-hover`; active background `--mj-active` with the icon in text color; Mantine focus ring. Active = «Сроки» on `/`; a Project on its Board and on its Archive; «Журнал времени» on `/time`; «Настройки» on `/settings`; (phase C1) «План» on `/plan`; (phase E) «Статистика» on `/stats`.
- Badge: Mantine `Badge` size sm (18 px), variant filled, color red, `circle` for one digit.

Header (`AppShell.Header`): at scroll position 0 transparent (no fill, no blur; the wallpaper shows through), 1 px `--mj-border` at the bottom; while the page is scrolled away from its top (`window.scrollY > 0`; the page scrolls on `body`) glass like the mobile header (section 2: fill `--mantine-color-body`, blur 24, 1 px `--mj-border` bottom line, no shadow), so the content under it is blurred; the switch is instant, without a transition (task 066). Padding 0 16, items centered vertically. It starts at x = 240, after the sidebar gutter.

- Left: the page title (20/28, 600, one line, ellipsis):
  - `/`: «Сроки»;
  - `/projects/:projectId`: the Project name, followed by the Project ⋯ ActionIcon (28 px, icon 16, 4 px after the title; section 9.5, **pending**);
  - `/projects/:projectId/archive`: «Дом / Архив» = the Project name (dimmed, a link to the Board), « / », «Архив» (**pending** pattern);
  - `/time`: «Журнал времени»; `/settings`: «Настройки»; (phase C1) `/plan`: «План»; (phase E) `/stats`: «Статистика»;
  - not-found page: no title.
- Right, 8 px apart:
  - Board only: search `TextInput`, width 240, leftSection search, placeholder «Поиск», a `CloseButton` as rightSection while it has text; shortcut `/` (P-12);
  - Button «Новая задача» (filled, plus); shortcut `N` (P-4); disabled while no Project exists (**decision**);
  - theme control.
- Theme control (**decision**): an ActionIcon (28 px) that shows the current mode: sun-moon = «Авто», sun = «Светлая», moon = «Тёмная». Tooltip and aria-label «Тема» (**pending**). A click opens a Menu (width 160) with a `Menu.RadioGroup` of «Авто», «Светлая», «Тёмная», each with its icon; the current one is checked. Mantine `useMantineColorScheme` (auto / light / dark).

Banners (P-19): under the header, full width of the main area (not over the sidebar), 36 px high. Mantine `Alert`, variant light, radius 0, padding 8 16, text 12/18 500, icon 16. They push the page down and do not cover it.

- Offline: color red, triangle-alert, «Нет связи с сервером».
- New version: color blue, info, «Доступна новая версия», and at the right end Button «Обновить» (size compact-sm, filled, refresh-cw).
- Both at once: offline on top.

Notifications (`notifications.show`): Mantine default position and width (bottom right).

### 6.2 Mobile (< 48em)

```
+--------------------------------------+
| [=] Работа [...]          [Q]  [+]   |  48 header
+--------------------------------------+
| (Просрочено) (Сегодня) (Неделя) (Б.. |  44 filter chips, scroll-x (Board only)
| Бэклог 2 | Сделать 2 | В работе 1 |..|  40 Column tabs, scroll-x
| Сделать                        [...] |  36 header of the shown Column
|  +--------------------------------+  |
|  | Card                           |  |
|  +--------------------------------+  |
|  + Добавить задачу                   |
+--------------------------------------+
```

- Header 48 px, padding 0 8, glass (section 2): fill `--mantine-color-body`, blur 24, 1 px `--mj-border` at the bottom, no shadow:
  - left: Mantine `Burger` (size sm, aria-label «Меню», **pending**) opens the drawer;
  - the page title at 16/24, 600 (**decision**), one line, ellipsis; on the Board the Project ⋯ follows it;
  - right: Board only, a search ActionIcon (aria-label «Поиск») that opens a full-width search field over the header (TextInput with autofocus + x to close); «Новая задача» as a filled blue ActionIcon (plus, aria-label «Новая задача»);
  - the theme control moves into the drawer.
- Drawer (Mantine `Drawer`, left): a floating glass panel like the desktop sidebar (frame 94): 232 wide, 8 px from the top, left and bottom, fill `--mj-sidebar-bg`, blur 30, border `--mj-glass-edge`, radius 14, shadow `0 8px 24px var(--mj-glass-shadow)`; overlay `--mj-overlay`. It holds the sidebar content of 6.1. Its top row holds the wordmark, the theme control and the drawer close button. A tap on an item navigates and closes the drawer. No drag & drop (A-14.8).
- Page padding 16. Dialogs stay centered Modals with 16 px side margins. The Task modal is full-screen (section 8.3).
- Board: section 7.6. Agenda, Archive and Timesheet rows become two lines (section 10).

## 7. Board, Column, Card

The Board, Column and Card are the only custom layouts (CSS Modules, A-14.10); their glass styling comes from the shared tokens and classes of sections 2 and 3. Everything inside them that is a control (ActionIcon, Menu, TextInput, Button, Tooltip) is Mantine.

### 7.1 Board page (desktop)

```
header 48   | Работа [...]                 [Q Поиск   ] [+ Новая задача] [(*)] |
toolbar 44  | (Просрочено) (Сегодня) (Неделя) (Без срока)   (i) hint when filtered |
canvas      | +- Бэклог 2 --[...]+  +- Сделать 2 -[...]+  +- В работе 1 [...]+  ..|
            | | Card             |  | Card             |  | Card             |    |
            | | Card             |  | Card             |  | + Добавить задачу|    |
            | | + Добавить задачу|  | + Добавить задачу|  +------------------+    |
            | +------------------+  +------------------+   ... [+ Колонка]       |
```

- Toolbar: 44 px, padding 0 16. Filter chips (P-12) in a `Chip.Group` (single), Chip size sm (28 px), `variant="outline"`: «Просрочено», «Сегодня», «Неделя», «Без срока»; chips 8 px apart (`Group gap={8}`), also in the mobile chips row (7.6). The checked chip shows Mantine's check and the primary color. One chip at a time; the value lives in `?due=`. A click on the checked chip turns it off and removes `due` from the URL (**pending**; `Chip.Group` in single mode never clears itself, so each Chip gets an `onClick`).
- (phase B) Tag filter (P-12), 16 px after the chips: `Select`, size xs, radius xl (a pill like the chips), width 160, leftSection tag 14, placeholder «Все теги» and aria-label «Фильтр по тегу», searchable, clearable (its `CloseButton` clears the value). Options: every Tag in name order. One Tag at a time, combinable with one due chip; the value lives in `?tag=<id>`. A Task matches when it has that Tag.
- While a search or a filter (a due chip or, phase B, the Tag filter) is active: 16 px after the chips (phase B: after the Tag filter), info 14 + «Сбросьте фильтр, чтобы перетаскивать задачи» (P-5), 12/18 dimmed.
- Canvas: padding 4 16 16. Columns sit in one row, 12 px apart, aligned to the top. The canvas scrolls horizontally (native scrollbar; Pencil draws it as an 8 px bar at the canvas bottom, thumb `--mj-scroll-thumb`, radius 6, no track) when the Columns do not fit; each Column's Card list scrolls vertically inside the Column, so a Column is at most as tall as the canvas.

### 7.2 Column

- Width 300, background `--mj-column-bg` (translucent, no blur, no shadow), radius 12, no border, padding 0 6 6.
- Header, 40 px, 6 px left padding: name (13/20, 600, one line, ellipsis) · 6 px · count (12/18 dimmed: «4»; while searching or filtering «1 из 4», P-3) · 6 px · Final icon (circle-check 14, `--mj-final`, Tooltip «Задачи в этой колонке считаются выполненными», P-3) · flexible gap · ⋯ ActionIcon (28 px, always visible). On desktop the header is the drag source for reordering Columns.
- (phase C1) A Pool column shows the Pool icon in the place of the Final icon (a Column is never both, P-3): inbox 14, dimmed, Tooltip «Задачи из этой колонки предлагаются для плана».
- (phase E) Both Final column kinds show the same circle-check (**decision**: P-6 gives the kind no header mark); the kind shows only in the Column ⋯ menu (9.2).
- Card list: Cards 6 px apart.
- Quick add (P-4), 6 px under the last Card: Button «+ Добавить задачу», variant subtle, color gray, size compact-sm (26 px), leftSection plus 14, full width, left-aligned, dimmed text, radius 10, padding 0 8, hover background `--mj-hover`: set `vars` `--button-color: var(--mantine-color-dimmed)` and `--button-hover: var(--mj-hover)` (stock subtle gray: text gray.9 / gray.0, hover gray.2 / `darken(gray.9, 0.3)`, a dark hole on the translucent Column). Open state: a TextInput (size sm, placeholder «Название») takes the place of the button; Enter creates the Task and keeps the input open; Esc closes it.
- Empty Column: header and quick add only, no text (**decision**).
- Rename (menu «Переименовать»): the name becomes a TextInput (size xs) inside the header; Enter or blur saves, Esc cancels. A name used by another Column of the Project (ignoring case, P-3) shows the TextInput error «Колонка с таким названием уже есть» and keeps the input open; an empty name is not saved (Enter does nothing; blur and Esc cancel). Drag & drop of that Column is off while the input is open (a mouse text selection would start a drag).
- Ghost column «+ Колонка» (P-3), 12 px after the last Column: 300×40, 1 px dashed `--mj-border`, radius 12, transparent, plus 14 + «Колонка» (13/20, 500, dimmed), 12 px left padding; hover background `--mj-column-bg`. A click turns it into a TextInput (placeholder «Название»); Enter adds the Column at the end, Esc cancels; a duplicate or empty name behaves as in Rename. Hidden when the Project has 20 Columns (P-3 limit, **decision**).

### 7.3 Card

```
+------------------------------------------+
| (v) Заменить лампочку в коридоре   [...] |  (v) only when Completed; [...] on hover
| [cal 12 окт.] [clk 10 мин / 15 мин]      |  meta row, 11/16, wraps
| (дом)                                    |  Tag row (phase B), 11/16, wraps
+------------------------------------------+
  288 = Column 300 - 2 x 6;  padding 8 10;  radius 10;  1 px glass edge;  two shadows;  blur 16
```

- Glass (section 2): background `--mj-card-bg`, `backdrop-filter: blur(16px) saturate(180%)`, 1 px border `--mj-glass-edge`, radius 10, shadows `0 1px 2px rgba(0,0,0,0.06), 0 6px 16px var(--mj-glass-shadow)`; padding 8 10, width 288.
- Title: 13/20, 500, text; at most 3 lines, then «…» (`line-clamp: 3`).
- Completed (P-6): circle-check 14 (`--mj-final`) before the Title, aligned with its first line, 6 px gap.
- Meta row: only when it has at least one item; 6 px under the Title; items in this fixed order (**decision**), 8 px apart, wrapping with 4 px between lines; 11/16; icons 12; dimmed unless stated. (phases B, P; the Recurrence place approved by the Owner on 2026-10-26, task 048) Two items join the list below: the Importance icon goes first, before item 1; the Recurrence icon goes between items 4 and 5. New order: Importance, Deadline chip, Checklist, Attachments, Spent time / Estimate, Recurrence, Muted.
  1. Deadline chip (P-7): 18 px high, padding 0 6, radius 6; calendar 12 + text 11/16 500.
     - Default: text color on `--mj-chip-bg`.
     - Overdue: `--mj-overdue` on `--mj-overdue-bg`.
     - Due today: `--mj-due-today` on `--mj-due-today-bg`.
     - Completed: dimmed on `--mj-chip-bg`.
     - Text per P-7: «Вчера», «Сегодня», «Сегодня, 18:00», «Завтра, 10:00», «16 окт.», «17 окт., 12:00»; the year only when it is not the current year.
  2. Checklist (list-checks): «2/5» = checked / total; only when total > 0. Not clickable (P-10).
  3. Attachments (paperclip): «2»; only when there is at least one.
  4. Spent time / Estimate (clock): rules in 7.4.
  5. Muted (bell-off): icon only, Tooltip «Не напоминать» (P-4).
  - (phase B) Importance, before item 1: chevrons-up 12 (section 5) in text color, only when the effective Importance is high (P-23); Tooltip and aria-label «Высокая важность» (the P-25 reason text reused, **decision**). Low and normal show nothing.
  - (phase P) Recurrence, between items 4 and 5: repeat 12, icon only, Tooltip «Повтор» (the glossary label reused, **decision**); only when the Task has a Recurrence (P-27).
- (phase B) Tag row: only when the Task has Tags; 4 px under the meta row, or 6 px under the Title when there is no meta row. Up to 3 Tag chips in name order, then «+N» for the rest (P-23); chips 4 px apart, wrapping with 4 px between lines. Tag chip: 18 px high, padding 0 6, radius 9 (a pill: the Deadline chip has radius 6 and an icon, so the two never look alike), background `--mj-chip-bg`, text 11/16 400 dimmed, no icon, one line with ellipsis at 120 px. «+N» is the same chip; its Tooltip lists the other Tag names in name order, comma-separated (**decision**). A Completed Card dims its chips with the rest of the Card.
- ⋯ ActionIcon, size sm (22 px, icon 14), 4 px from the top right corner, `vars` `--ai-bg: var(--mj-card-bg)` and `--ai-hover: var(--mj-card-hover)` (in dark `--mj-hover` equals the Card background). Desktop: shown on hover and while focus is inside the Card. Touch layouts: always shown, and the Title keeps 20 px right padding.
- States:
  - hover: border `--mj-border-hover`, fill `--mj-card-hover`, lifted 1 px (`translateY(-1px)`), outer shadow blur 24 (section 16), pointer cursor;
  - keyboard focus: Mantine focus ring (2 px primary, 2 px offset, radius 10 like the Card); Enter opens the Task modal; Space picks the Card up and drops it, arrows move it, Esc cancels (desktop, section 2 keyboard codes);
  - drag (desktop, **decision**): the Card's place keeps a placeholder of the same height with a 1 px dashed `--mj-border-hover` border, radius 10 and no content; the moving copy is the Card with a 1 px primary border, lifted per section 16 (scale 1.03, tilt 2°, shadow blur 40);
  - press: scale 0.98 (section 16);
  - Completed: the whole Card at opacity 0.6, check icon, grey chip (P-6). An overrun Spent time / Estimate stays red under the opacity: P-9 has no exception for Completed Tasks (**decision**, 12.1 #5);
  - Overdue and Due today change only the chip.
- A click opens the Task modal (P-15).

### 7.4 Spent time / Estimate display

Durations per P-9: «2 ч 30 мин», «45 мин», «2 ч»; hours may pass 24.

| Case | Card and Agenda row | Archive row | Task modal «Время» |
|---|---|---|---|
| Estimate and Spent time > 0 | «1 ч 30 мин / 4 ч» (P-9); `--mj-overdue` with its icon when Spent time > Estimate (Agenda row: **decision**, same as the Card) | «1 ч 30 мин» | Estimate field, «Затрачено», progress bar, «Осталось …» or «Перерасход …» (P-9) |
| Estimate, no Time entries | «0 мин / 4 ч», default color (**pending**) | «—» (**pending**) | «Затрачено» «0 мин» (**pending**), empty bar, «Осталось 4 ч» |
| Spent time > 0, no Estimate | «45 мин» (P-9) | «45 мин» | «Затрачено» «45 мин», no bar |
| neither | hidden (P-9) | «—» (**pending**) | «Затрачено» «0 мин» (**pending**), no bar |

The Archive row shows only the Spent time (P-13), never the Estimate.

### 7.5 Board states

- Search or filter active (P-12; phase B: the Tag filter too): non-matching Cards are hidden; Column counts read «1 из 4»; the hint of 7.1 shows; drag & drop is off; the Card ⋯ menu still works (P-5).
- No Card matches on the whole Board: the canvas shows a centered `EmptyState` (search-x, «Ничего не найдено»); the toolbar stays.
- Loading: a Skeleton (120×20) replaces the page title; the canvas shows three Column shells with a name Skeleton (96×12) and Card Skeletons (288×56, radius 6): 3, 2 and 1 of them. Header: no Project ⋯; search and «Новая задача» stay; the toolbar is hidden. Column shell: 300 px, `--mj-column-bg`, radius 12, padding 0 6 6, a 40 px header with only the name Skeleton; no count, no ⋯, no quick add, no ghost column.
- Load error: no toolbar; the canvas shows a centered `EmptyState` (triangle-alert 24 dimmed, «Не удалось загрузить доску», Button «Повторить»: variant default, size sm, rotate-cw 16; both strings **pending**). Header: no title, no Project ⋯, no search; «Новая задача» and the theme control stay.
- Drag & drop (desktop, A-14.8): Cards within and across Columns; Column headers. A failed move rolls back and shows a red notification (triangle-alert) «Не удалось переместить задачу» (P-5).

### 7.6 Mobile Board (< 48em)

- Under the header: the filter chips row (44 px, horizontal scroll by touch, trackpad and Shift + wheel, no visible scrollbar in any browser, padding 0 16); (phase B) the Tag filter of 7.1 follows the chips in the same row and scrolls with them. The drag & drop hint never shows on mobile: drag & drop is always off there (**decision**).
- Column tabs (P-19): Mantine `Tabs` (variant default), `Tabs.List` set to `flex-wrap: nowrap` inside a `Scroller` (Tabs.List wraps by default). One tab per Column, label in the desktop header order: name, 6 px, count (12/18 dimmed: «Сделать 4», with a filter «1 из 4»), 6 px, circle-check 14 (`--mj-final`) for a Final column; (phase C1) inbox 14 (dimmed) for a Pool column. The last item of the list is a tab-like button «+ Колонка» (plus) that opens the add-Column input. The first Column is shown first (**decision**).
- Under the tabs: the shown Column's header row (36 px): name (13/20, 600) + Final icon, ⋯ at the right (the same Column menu).
- Cards are full width (358 px), 6 px apart, ⋯ always shown; quick add at the end.
- A Card moves only through its ⋯ menu (P-19), with the Columns listed inline (section 9.3).

### 7.7 Seed Boards (data on Board frames)

Card lines: Title — meta items in Card order. "red" = Overdue chip, "orange" = Due today chip, "grey" = Completed chip. Completed Cards show the check icon and opacity 0.6.

«Дом» (teal). Columns «Сделать», «В работе», «Готово» (Final):

- «Сделать» 4:
  - «Оплатить коммунальные услуги» — red «Вчера».
  - «Купить продукты на неделю» — «Завтра»; «2/5».
  - «Записаться к стоматологу» — no meta row.
  - «Разобрать балкон» — «19 окт.»; «0 мин / 4 ч» (**pending** zero rule).
- «В работе» 1:
  - «Починить кран на кухне» — orange «Сегодня, 18:00»; «1/3»; «1»; «30 мин / 1 ч».
- «Готово» 1 (the Archived «Вызвать мастера по стиральной машине» is neither shown nor counted, P-3):
  - «Заменить лампочку в коридоре» — Completed; grey «12 окт.»; «10 мин / 15 мин».

«Работа» (blue). Columns «Бэклог», «Сделать», «В работе», «На проверке», «Готово» (Final), «Отменено» (Final). Six Columns do not fit the 1200 px canvas. At scroll position 0 the frame shows four full Columns and the first 48 px of «Готово» at the right edge; «Отменено» and the ghost column are reached by horizontal scrolling (frame 39 shows the «Отменено» Card).

- «Бэклог» 2:
  - «Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок» — no meta row; clamped to 3 lines (line 3 ends with «…» if the text needs more).
  - «Настроить резервное копирование ноутбука» — «21 окт.»; «0 мин / 2 ч».
- «Сделать» 2:
  - «Созвон с подрядчиком» — orange «Сегодня»; «0 мин / 30 мин».
  - «Написать ТЗ на лендинг» — «Завтра, 10:00»; «2»; «45 мин / 3 ч».
- «В работе» 1:
  - «Подготовить отчёт за квартал» — «17 окт., 12:00»; «3 ч 30 мин / 6 ч».
- «На проверке» 1:
  - «Обновить презентацию для клиента» — red «Вчера, 15:00»; red «3 ч / 2 ч».
- «Готово» 1:
  - «Согласовать отпуск» — Completed; grey «11 окт.».
- «Отменено» 1:
  - «Перейти на новую CRM» — Completed; no meta row.

«Ремонт» (orange). Columns «Идеи», «Закупка», «Работы», «Готово» (Final):

- «Идеи» 1:
  - «Выбрать плитку для ванной» — «16 окт.»; «3».
- «Закупка» 2:
  - «Купить краску» — red «11 окт.»; bell-off (Muted).
  - «Заказать доставку мебели» — no meta row.
- «Работы» 1:
  - «Покрасить стены в спальне» — «18 окт.»; «5 ч / 8 ч».
- «Готово» 1:
  - «Демонтаж старой плитки» — Completed; grey «8 окт.»; red «5 ч 30 мин / 5 ч» (overrun stays red under the opacity).

Planned additions on the Board frames (phases B, C1, P; seed.md "Planning data"). Tag rows list the chips in name order; no Card has more than 3 Tags, so no seed Card shows «+N».

- «Дом»: «Сделать» is the Pool column (inbox in the header). Tag rows: «дом» on «Оплатить коммунальные услуги», «Купить продукты на неделю», «Починить кран на кухне», «Заменить лампочку в коридоре»; «здоровье» on «Записаться к стоматологу»; «выходной», «дом», «тяжёлое» on «Разобрать балкон». «Записаться к стоматологу» gets a meta row with the Importance icon only (high from «здоровье»). «Оплатить коммунальные услуги»: meta row red «Вчера», repeat. «Заменить лампочку в коридоре» has low Importance: no icon.
- «Работа»: «Бэклог» is the Pool column. Tag row «работа» on «Разобрать входящую почту…», «Созвон с подрядчиком», «Написать ТЗ на лендинг», «Подготовить отчёт за квартал», «Обновить презентацию для клиента», «Перейти на новую CRM». The Importance icon leads the meta row of «Подготовить отчёт за квартал» and «Обновить презентацию для клиента». No Tags on «Настроить резервное копирование ноутбука» and «Согласовать отпуск».
- «Ремонт»: no Pool column. Tag rows: «дача», «тяжёлое» on «Покрасить стены в спальне»; «тяжёлое» on «Демонтаж старой плитки».

## 8. Task modal (P-15)

### 8.1 Desktop

```
+------------------------------------------------------------------------------------+
| Работа / Сделать                                  Сохранено     [...]   [x]        | 48
+--------------------------------------------------+---------------------------------+
| Написать ТЗ на лендинг                            | Колонка        [Сделать     v] |
|                                                   | Срок           [cal Завтра, 10:00]|
| [B I S <>] [H1 H2 H3] [ul ol cl] [" {}] [lk tb im] [< >] | Не напоминать       [ o] |
| Цель                                              |                                 |
| Лендинг для весенней акции. ...                   | Время                           |
| Блоки                                             | Оценка                          |
|                                                   | [3 ч                          ] |
| | Блок | Содержание | Готово |                    | (30 мин)(1 ч)(2 ч)(4 ч)(8 ч)    |
| ...                                               | Затрачено 45 мин                |
| Референс: пример                                  | [=====---------------]          |
| [ image макет-лендинга.png ]                      | Осталось 2 ч 15 мин             |
|                                                   | Вчера   45 мин   Структура      |
|                                                   | Добавить время  [...fields...]  |
|                                                   | Вложения             [+ Добавить]|
|                                                   | [thumb] [thumb]                 |
|                                                   | Создана 4 окт.                  |
+--------------------------------------------------+---------------------------------+
                      640                                       320
```

- Mantine `Modal`, size 960, `withCloseButton={false}` (custom header), padding 0, radius xl (14), glass (section 2: fill `--mantine-color-body`, blur 40, edge, shadow), overlay `--mj-overlay`, 48 px from the top. Height follows the content, at most viewport − 96 px (804 px at 900); the two panes scroll separately. The page under it stays (the URL gets `?task=`).
- Header, 48 px, 1 px border at the bottom, padding 0 8 0 16:
  - left: `Breadcrumbs` «Проект / Колонка» (P-15), 12/18 dimmed;
  - right: autosave indicator, 12/18 dimmed: «Сохранение…», «Сохранено», or «Не сохранено» (Mantine error color) followed by Button «Повторить» (compact-xs, subtle, **pending**; not after a version conflict, whose `Alert` holds the actions). On open, before any edit, it reads «Сохранено»; an Archived Task shows no indicator. Then the ⋯ ActionIcon; close ActionIcon x (aria-label «Закрыть», **pending**).
  - ⋯ menu: «Переместить в проект…» (folder-input), «В архив» (archive; Completed Tasks only), divider, «Удалить» (trash, red). For an Archived Task only «Удалить» (P-14). (phase R) «Перенести срок» (9.15) comes first, only for a Task with a Deadline that is not Completed.
- Left pane, 640 px, body background, padding 16 24 24:
  - Title: 20/28, 600. A click turns it into a borderless single-line input (focus ring only); saves on blur and Enter (P-15); no line breaks (P-4).
  - Description, 12 px under the Title: Mantine `RichTextEditor`, variant subtle, toolbar sticky at the top of the pane; controls 26 px with the Lucide icons of section 5; groups 8 px apart (both need the `RichTextEditor` override of 3.1). Content 13/20; H1–H3 = 20 / 16 / 14 px, weight 600; tables with 1 px borders; images up to the pane width, radius 4; links `--mantine-color-anchor` (3.2), every one opening in a new tab with `rel="noopener noreferrer"` (P-10), so the link popover hides Mantine's new-tab toggle (Styles API `linkEditorExternalControl`, `display: none`); checklist items with Mantine checkboxes, which need `getTaskListExtension(TaskList)` (section 11; toggle only here, P-10). Empty Description: placeholder «Описание» (existing label, **decision**). An uploading image is shown dimmed with a spinner (A-14.7).
- Right pane, 320 px, background `--mj-sidebar-bg`, 1 px border on the left, padding 16, blocks 20 px apart:
  - Property rows, 36 px, 8 px apart (border to border; the `Stack` gap, **decision**, task 068): label (12/18 dimmed, 104 px) + control:
    - «Колонка»: `Select` with the Project's Columns.
    - «Срок»: Button (variant default, full width, left-aligned, calendar 16) with the Deadline per P-7 in its state color (red Overdue, orange Due today, grey Completed). Without a Deadline it reads «Без срока» (the P-12 chip label reused, **decision**). A click opens the Deadline popover (8.2).
    - «Не напоминать»: `Switch` at the right end.
    - (phases P, C1, B) Four more rows between «Срок» and «Не напоминать», in this order (P-15 leaves the place to this brief; «Важность» and «Теги» approved by the Owner on 2026-10-25, task 046; «План» on 2026-10-26, task 047; «Повтор» on 2026-10-26, task 048):

      ```
      Колонка        [Сделать              v]
      Срок           [cal Завтра, 10:00      ]
      Повтор         [rep Без повтора        ]   phase P
      План           [cal Не запланирована   ]   phase C1
      Важность                                   phase B
      [По тегам | Низкая | Обычная | Высокая ]
      Теги           [(работа) Добавить тег  ]   phase B
      Не напоминать                     [ o]
      ```

    - (phase P) «Повтор»: Button like «Срок» (variant default, full width, left-aligned, repeat 16) with the rule label: «Каждый день», «По дням недели», «Каждый месяц», or «Через 2 дня после выполнения» with its N; without a Recurrence «Без повтора». A click opens the «Повтор» popover (8.7).
    - (phase C1) «План»: Button like «Срок» (calendar-days 16) with the Plan date in the P-7 date display («Сегодня», «Завтра», «20 окт.»), in text color: a Plan date has no state colors. Without a Plan date «Не запланирована». A click opens the «План» popover (8.6).
    - (phase B) «Важность»: the label on its own 24 px line, then a `SegmentedControl` (size xs, `fullWidth`, 288 px) with «По тегам», «Низкая», «Обычная», «Высокая»; «По тегам» is checked while the Task has no own value (P-23). The four labels do not fit the 184 px control column, hence the full width (**decision**). A change saves at once.
    - (phase B) «Теги»: label + `TagsInput` (8.8) in the control column; the row grows with the pills.
  - «Время» (h3), P-9:
    - Every «Время» input has its Mantine label above the field.
    - «Оценка»: TextInput, full width (288 px), showing the formatted value («3 ч»); under it Buttons size compact-xs, variant default: «30 мин», «1 ч», «2 ч», «4 ч», «8 ч». Parse error: «Введите время, например 1ч 30м».
    - «Затрачено» + value (13/20, 500).
    - Progress: `Progress.Root` size sm (5 px), radius xl. Normal: one primary section = Spent time / Estimate. Overrun: a primary section = Estimate / Spent time and a `--mj-overdue` section = the rest. Under it, 12/18: «Осталось 2 ч 15 мин» (dimmed) or «Перерасход 1 ч» (`--mj-overdue`). No bar without an Estimate.
    - Time entries, newest date first (P-9): rows 32 px: date (P-7 display, 12/18 dimmed, 64 px) · duration (13/20 500, 72 px) · note (13/20, ellipsis). Pencil and trash ActionIcons (size sm): desktop on hover and focus-within; touch layouts always (as the Card ⋯, 7.3). Edit turns the row into input fields (Enter saves, Esc cancels). Delete asks in a Popover: «Удалить запись?» with «Отмена» and «Удалить» (red) (**pending**).
    - «Добавить время» (12/18, 500): date (`DatePickerInput`, `maxDate` = today, shows the P-7 display, default «Сегодня») and duration (TextInput, placeholder «1ч 30м») side by side, 140 px each; under them Buttons compact-xs «+15 мин», «+30 мин», «+1 ч»; note (TextInput, full width, no placeholder); Button «Добавить» (size sm, filled) at the right. Field labels «Дата», «Длительность», «Заметка» (**pending**), above the fields.
  - «Вложения» (h3), P-11, with Button «Добавить» (compact-sm, subtle, plus) at the right of the title: `SimpleGrid` of 2 columns, 8 px gap; each item: `AspectRatio` 3/2 + `Image` (radius 4, 1 px border), under it the file name (12/18, ellipsis) and size (11/16 dimmed, «24 КБ»). Trash ActionIcon in the thumbnail corner: desktop on hover and focus-within; touch layouts always. A click opens the lightbox (8.4). Upload errors (P-11: «Файл больше 10 МБ», «Формат не поддерживается. Можно PNG, JPEG, GIF, WebP», «Изображение слишком большое», «Не удалось загрузить изображение») show as a red notification (triangle-alert), one per file, for «Добавить» and for the editor alike. At 100 Attachments (P-11) «Добавить» and the editor image control are disabled.
  - Dates (P-15): «Создана» and, for Completed Tasks, «Выполнена»: label 12/18 dimmed + value 12/18.
- Archived Task (P-13): an `Alert` at the top of the left pane (variant light, color gray, archive): «Задача в архиве» with Buttons «Восстановить» (compact-sm, default) and «Удалить» (compact-sm, subtle, red). Everything is read-only: the Title is plain text, the editor has no toolbar, inputs are disabled; «Срок» is a disabled Button that keeps the grey Deadline; the Estimate preset Buttons are hidden; there is no «Добавить время», no «Добавить» for Attachments (the «Вложения» title stays) and no row action. (phases B, C1, P) «Повтор» and «План» are disabled Buttons with their values, the `SegmentedControl` and the `TagsInput` are disabled (pills without their x).
- Version conflict (P-15): an `Alert` at the top of the left pane (variant light, color orange, triangle-alert): «Задача изменена в другом окне» with Buttons «Загрузить новую версию» (compact-sm, filled) and «Перезаписать» (compact-sm, default). The indicator reads «Не сохранено» without «Повторить».
- Unknown Task (`?task=<id>` or `/tasks/<id>`, P-15): the modal does not open; a red notification (triangle-alert) «Задача не найдена»; `?task` is removed from the URL, and `/tasks/<id>` goes to `/` (**decision**).

### 8.2 Deadline popover (P-7)

- Mantine `Popover` under «Срок», position bottom-end, padding 12.
- `DatePicker` with `presets` (a list on the left): «Сегодня», «Завтра», «Понедельник» (next Monday), «Через неделю», «Убрать» (value `null` clears the Deadline). The presets list is 120 px wide, left of the calendar. Locale ru, Monday first (A-14.1). dayjs ru gives the lowercase «октябрь 2026» and «пн … вс»; P-20 wants sentence case, so `monthLabelFormat` and `weekdayFormat` are functions that capitalize the first letter (**decision**; also in the `DatePickerInput` of 8.1): month title «Октябрь 2026», weekday row «Пн Вт Ср Чт Пт Сб Вс». The selected day is filled primary.
- Under the calendar: `Switch` «Указать время» and a `TimeInput` (HH:mm, 24 h), enabled while the switch is on.
- Each change saves at once; no OK button (autosave, **decision**).

### 8.3 Mobile (P-15)

- `fullScreen` below 48em, no radius, no overlay margin.
- Header 48 px: breadcrumb (ellipsis), autosave indicator, ⋯, x.
- One column, padding 16, in this order: Title; «Колонка», «Срок», (phase P) «Повтор», (phase C1) «План», (phase B) «Важность» and «Теги», «Не напоминать»; Description (toolbar scrolls horizontally and sticks under the header); «Время»; «Вложения»; «Создана» / «Выполнена» (P-15 gives the dates no place on mobile; last, **decision**).

### 8.4 Lightbox (P-11)

Mantine `Modal` over the Task modal, size auto, centered: title = file name (12/18), the Modal's own stock `CloseButton` (aria-label «Закрыть»); the image fits in 90 vw × 80 vh (`object-fit: contain`) on the body background.

### 8.5 Task modal data (seed)

| Task (route) | Header | Description | Properties | «Время» | «Вложения» | Dates |
|---|---|---|---|---|---|---|
| «Написать ТЗ на лендинг» (Board «Работа» + `?task=`) | «Работа / Сделать»; «Сохранено» | Description C: H2 «Цель»; «Лендинг для весенней акции. Срок запуска — до конца месяца.»; H2 «Блоки»; table «Блок / Содержание / Готово» with rows «Первый экран / Заголовок и кнопка / да», «Преимущества / 3 карточки / нет», «Форма / Имя и телефон / нет»; «Референс: пример» (link «пример»); image «макет-лендинга.png» | «Сделать»; «Завтра, 10:00» (text color); switch off | «3 ч»; «45 мин»; bar 25 %; «Осталось 2 ч 15 мин»; entry «Вчера · 45 мин · Структура»; form date «Сегодня» | «макет-лендинга.png» 32 КБ, «схема.png» 28 КБ | «Создана» «4 окт.» |
| «Починить кран на кухне» (Board «Дом») | «Дом / В работе»; «Сохранено» | Description B: «Капает кран на кухне, нужен новый картридж 35 мм.»; checklist: checked «Купить картридж», unchecked «Перекрыть воду», «Заменить картридж»; image «кран.png» | «В работе»; orange «Сегодня, 18:00»; off | «1 ч»; «30 мин»; bar 50 %; «Осталось 30 мин»; entry «Сегодня · 30 мин · Купил картридж» | «кран.png» 24 КБ | «Создана» «4 окт.» |
| «Обновить презентацию для клиента» (Board «Работа») | «Работа / На проверке»; «Сохранено» | empty: placeholder «Описание» | «На проверке»; red «Вчера, 15:00»; off | «2 ч»; «3 ч»; bar 67 % primary + 33 % red; red «Перерасход 1 ч»; entries «Вчера · 1 ч · Правки», «12 окт. · 2 ч» | none (title and «Добавить» only) | «Создана» «4 окт.» |
| «Вызвать мастера по стиральной машине» (Archive of «Дом» + `?task=`), Archived | «Дом / Готово»; no indicator; banner «Задача в архиве» | empty, read-only (nothing shown) | «Готово» (disabled); grey «10 окт., 12:00»; off (disabled) | «Оценка» empty; «Затрачено» «0 мин»; no bar, no entries, no form | none, no «Добавить» | «Создана» «4 окт.», «Выполнена» «10 окт.» |

Attachment images (seed.md, Images): 1200×800 PNG, vertical gradient plus three filled circles, no text: «кран.png» `#4dabf7 → #1864ab`, «макет-лендинга.png» `#da77f2 → #862e9c`, «схема.png» `#69db7c → #2b8a3e`, «плитка-1.png» `#ffd43b → #e67700`, «плитка-2.png» `#ced4da → #495057`, «плитка-3.png» `#ffa8a8 → #c92a2a`. File sizes in KB are mockup placeholders; the app shows the real size. «Создана» «4 окт.» is **pending** (12.1 #12).

Planned rows (phases P, C1, B; seed.md "Planning data"), «Повтор» · «План» · «Важность» · «Теги»:

| Task | «Повтор» | «План» | «Важность» | «Теги» |
|---|---|---|---|---|
| «Написать ТЗ на лендинг» | «Без повтора» | «Не запланирована» | «По тегам» | «работа» |
| «Починить кран на кухне» | «Без повтора» | «Сегодня» | «По тегам» | «дом» |
| «Обновить презентацию для клиента» | «Без повтора» | «Не запланирована» | «Высокая» | «работа» |
| «Вызвать мастера по стиральной машине» (Archived, all disabled) | «Без повтора» | «Не запланирована» | «По тегам» | none |
| «Оплатить коммунальные услуги» (frame 47) | «Каждый месяц» | «Не запланирована» | «По тегам» | «дом» |

### 8.6 «План» popover (phase C1, P-24)

- Mantine `Popover` under «План», position bottom-end, padding 12, as 8.2.
- `DatePicker` with `presets` on the left (120 px): «Сегодня», «Завтра», «Понедельник» (next Monday), «Убрать» (value `null` clears the Plan date). `minDate` = today: past days are disabled (Mantine disabled style), because a Plan date set by hand is today or later. Locale, month and weekday formats as 8.2. The selected day is filled primary. No time switch: a Plan date is a day.
- A pick saves at once and closes the popover (**decision**: there is no time to set after it).
- The Card ⋯ item «В план…» (9.3) opens the same `DatePicker` with presets in a `Modal`, size auto, centered, title «План» (the glossary label reused, **decision**): a Menu item has no anchor for a Popover once the menu closes. Desktop and touch layouts alike.

### 8.7 «Повтор» popover (phase P, P-27)

- Mantine `Popover` under «Повтор», position bottom-end, padding 12, width 288.
- `Radio.Group`, vertical, 10 px apart: «Без повтора», «Каждый день», «По дням недели», «Каждый месяц», «Через N дней после выполнения» (the label shows the current N in its one/few/many form, P-27).
- Under «По дням недели», while it is checked, 8 px: weekday Chips «Пн» … «Вс» (`Chip`, multiple, size xs, padding 0 8 instead of the 0 16 of 3.1 so that seven fit in 264 px, 4 px apart).
- Under «Через N дней после выполнения», while it is checked, 8 px: `NumberInput` «Число дней» (its aria-label, task 048), 120 px, min 1, starting at 1 (**decision**).
- Each change saves at once; «По дням недели» saves once at least one weekday is checked, and until then the row keeps the old rule (**decision**).

### 8.8 «Теги» input (phase B, P-23)

- `TagsInput` in the «Теги» row, width 184, 8 px under the «Важность» `SegmentedControl`, placeholder «Добавить тег» while it has no Tag. The pills are the Tag chip look (`Pill` override, 3.1) with their remove x.
- Suggestions (Combobox dropdown, glass as the Popover, section 2): every Tag not attached yet, in name order, filtered as typed (contains, ignoring case; Mantine default). Enter or a click attaches a Tag. Enter on a name that matches no Tag creates the Tag (P-23); a name that matches a Tag ignoring case attaches that Tag.
- A new name longer than 40 characters shows the field error «Слишком длинное значение» (the field dictionary, reused). At 10 Tags (`maxTags`) the input takes no more and shows the error «Не больше 10 тегов».
- Each change saves at once.

### 8.9 Save on a Task archived meanwhile (phase A, P-15)

- A save that gets 409 `task_archived` is not applied. A red notification (triangle-alert) says «Задача ушла в архив. Изменения не сохранены.» (P-15), and the modal switches to the Archived view of 8.1: banner «Задача в архиве» with «Восстановить» and «Удалить», everything read-only, no autosave indicator.

## 9. Menus and dialogs

### 9.1 Rules

- Menus: Mantine `Menu`, width 220, position bottom-end, glass dropdown (section 2: `--mj-dropdown-bg`, blur 40, radius 10, padding 4), item icons 16 dimmed (section 5), a red item = color red. Items that cannot act are disabled, not hidden, unless stated.
- Confirm dialogs: `modals.openConfirmModal`, size sm (380). Form dialogs: `Modal`, size md (440). Title 16/24 600, body 13/20, padding 16. Every Modal is glass (section 2): fill `--mantine-color-body`, blur 40, radius 14, edge and shadow; the overlay is `--mj-overlay` without blur. Body: text and fields 12 px apart; the footer 16 px under the last element. A required field left empty shows no error: the action button stays disabled until it is filled (**decision**).
- Footer: buttons at the right, 8 px apart: «Отмена» (variant default, **pending**) first, then the action (filled; red when it deletes). `Ctrl+Enter` submits, `Esc` closes (P-19).
- Russian counts agree as whole phrases (**pending**, 12.2): «1 задача станет выполненной», «Перенести 1 задачу в:».

### 9.2 Column ⋯ menu (P-3, P-13)

- «Переименовать» (pencil).
- «Финальная колонка»: `Menu.CheckboxItem`, checked for a Final column. When the Column holds Tasks, a change opens 9.10; with no Task it applies at once (**decision**, 12.1 #15). (phase C1) Disabled on a Pool column (P-3).
- (phase E) Final columns only, right under it: a `Menu.RadioGroup` with «Выполнено» and «Отменено» (no icons; the kind is checked, P-6). A change applies at once, without a dialog: both kinds make a Task Completed, so no Task changes state (12.1 #18).
- (phase C1) «Пул для плана»: `Menu.CheckboxItem` (no icon), checked on the Pool column; disabled on a Final column (P-3). Checking it on another Column moves the flag there at once, without a dialog.
- divider · «Сдвинуть влево» (arrow-left; disabled on the first Column) · «Сдвинуть вправо» (arrow-right; disabled on the last Column).
- «Архивировать все» (archive): only in a Final column; disabled when it has no Task.
- divider · «Удалить» (trash, red); disabled when it is the Project's only Column (P-3).

### 9.3 Card ⋯ menu (P-5, P-13, P-14)

- «Открыть» (maximize-2; P-5) opens the Task modal.
- (phase R) «Перенести срок» (calendar-chevrons-right): 9.15; only for a Task with a Deadline that is not Completed.
- (phase C1) «В план…» (calendar-plus): opens the «План» picker in a Modal (8.6); every Card, Completed ones too (P-24: any Task can be planned by hand).
- «Переместить» (arrow-right-left): desktop `Menu.Sub` with the Project's Columns in Board order; the Card's own Column is disabled (**decision**); the Task goes to the end of the chosen Column. The item shows Mantine's sub-menu chevron (Pencil: chevron-right 14, dimmed); the sub-dropdown is 180 px wide, opens to the right, and lists Column names only, without icons.
- «Выше» (arrow-up) and «Ниже» (arrow-down): disabled at the top and the bottom of the Column.
- divider · «Переместить в проект…» (folder-input) · «В архив» (archive; Completed Cards only).
- divider · «Удалить» (trash, red) opens 9.12 (P-5; confirm P-4).
- Touch layouts: `Menu.Sub` opens only on hover or ArrowRight, so the Columns are listed inline: `Menu.Label` «Переместить», then one `Menu.Item` per Column (names only; the Card's own Column disabled). (phase R) «Перенести срок» is listed inline the same way (9.15), above «В план…».

### 9.4 Agenda row ⋯ menu (P-8)

- «Готово» (circle-check): moves the Task to the leftmost Final column of its Project, at the end (P-16.4; for «Работа» that is «Готово», not «Отменено»). (phase E) The leftmost Final column of the kind completion (P-6).
- Hidden when the Project has no Final column; the ⋯ button is then hidden too (**decision**).
- (phase R) «Перенести срок» (9.15) follows «Готово». Every Agenda row has a Deadline and is not Completed, so the item always shows, and from phase R the ⋯ button always shows too; only «Готово» is hidden without a Final column (12.1 #16).

### 9.5 Project ⋯ menu (**pending**, 12.1 #11)

Next to the Board title (desktop and mobile). Menu position bottom-start (exception to 9.1), left edge aligned with the ⋯ button, so the menu does not cover the sidebar:

- «Редактировать проект» (pencil): the Project modal in edit mode.
- «Архив» (archive): opens `/projects/:projectId/archive`.
- divider · «Удалить проект» (trash, red): 9.7.

### 9.6 Project modal (P-2), size md

- Title «Новый проект» / «Редактировать проект» (**pending**).
- «Название»: TextInput, required, 1–60 characters. A name used by another Project (ignoring case, P-2) shows the field error «Проект с таким названием уже есть».
- «Описание»: Textarea, autosize 3–6 rows, up to 2000 characters.
- «Цвет»: 8 round `ColorSwatch`es, 24 px, 8 px apart, in P-2 order: blue, cyan, teal, green, yellow, orange, red, grape (shade 6). The selected one holds Mantine's white check. Each swatch has an aria-label and Tooltip with its color name (**pending**: «Синий», «Голубой», «Бирюзовый», «Зелёный», «Жёлтый», «Оранжевый», «Красный», «Фиолетовый»). New Project: blue selected.
- Footer: «Отмена», then «Создать» (create) or «Сохранить» (edit, **pending**).

### 9.7 Project delete (P-2), size sm

- Title «Удалить проект?»; text «Проект, его задачи, записи времени и вложения будут удалены навсегда.»; TextInput labelled «Введите название проекта», placeholder = the Project name (all **pending**).
- Footer: «Отмена», «Удалить» (red). «Удалить» is enabled only when the typed text, trimmed, equals the name exactly (**decision**).

### 9.8 «Новая задача» (P-4), size md

- Title «Новая задача». Fields: «Название» (TextInput, required, autofocus), «Проект» (Select; default the current Project, else the first Project), «Колонка» (Select; default the first Column of the chosen Project).
- Footer: «Отмена», «Создать». «Создать» creates the Task and opens its modal.

### 9.9 «Переместить в проект…» (P-14), size md

- Title «Переместить в проект» (the menu label without the ellipsis, **pending**).
- «Проект»: Select of the other Projects; default the first other Project in sidebar order (**decision**).
- «Колонка»: Select; default the first Column, or for a Completed Task the first Final column of the target Project when it has one (P-14).
- Footer: «Отмена», «Переместить».

### 9.10 Final flag change (P-6), size sm

- Title «Финальная колонка» (the existing menu label, **decision**).
- Text, setting the flag: «1 задача станет выполненной» / «2 задачи станут выполненными» / «5 задач станут выполненными». Removing it: «2 задачи перестанут быть выполненными, из них 1 вернётся из архива»; the part from «, из них» is dropped when no Task returns (agreed forms **pending**, 12.2).
- Footer: «Отмена», «Подтвердить» (filled, **pending**).

### 9.11 Column delete (P-3), size sm

- Only when the Column holds a Task (Archived Tasks count). An empty Column is deleted at once, without a dialog (**pending**: P-3 asks only when Tasks exist, and the step deletes data).
- Title «Удалить колонку?» (**pending**). Text «Перенести 4 задачи в:» (P-3, agreed form) followed by a Select of the other Columns (default: the first other Column).
- Footer: «Отмена», «Удалить» (red).

### 9.12 Task delete (P-4), size sm

- The P-4 string split at its sentence end (**decision**): title «Удалить задачу?», text «Записи времени (1) и вложения (2) тоже будут удалены.»
- Footer: «Отмена», «Удалить» (red).

### 9.13 «Архивировать все» (P-13), size sm

- Title «Архивировать 1 задачу?» / «Архивировать 2 задачи?» / «Архивировать 5 задач?» (**pending**); no text.
- Footer: «Отмена», «В архив» (filled).

### 9.14 Attachment and Time entry delete

- Attachment (P-11): a Popover at the thumbnail: «Удалить вложение?» (**pending**); when the image is in the Description, add «Изображение используется в описании и будет удалено оттуда» (P-11). Buttons «Отмена», «Удалить» (red), size compact-sm.
- Time entry (P-9): the Popover of section 8.1.

### 9.15 «Перенести срок» (phase R, P-7)

- In the Card ⋯ menu (9.3), the Agenda row ⋯ menu (9.4) and the Task modal ⋯ menu (8.1). Shown only for a Task with a Deadline that is not Completed.
- Desktop: `Menu.Sub` as «Переместить» (chevron, sub-dropdown 180 px to the right): «На завтра», «На понедельник», «Через неделю», without icons.
- Touch layouts: `Menu.Label` «Перенести срок», then the three items inline (as 9.3).
- A pick saves at once and closes the menu; the Deadline keeps its time of day (P-7), and the chip and the Agenda group follow the new Deadline.

### 9.16 «Добавить из пула» (phase C1, P-24), size md

- Title «Добавить из пула» (the button label reused, **decision**).
- Search `TextInput`, full width, leftSection search, placeholder «Поиск»; it filters the list by Title as typed, ignoring case, «ё» = «е» (as P-12; on the client, **decision**).
- List, up to 360 px high, scrolls inside the dialog: rows 40 px with a 1 px bottom border: `Checkbox` · Title (13/20 500, flexible, ellipsis) · dot + Project · Column (12/18 dimmed) · Deadline chip (Card style) when the Task has one. A click on the row toggles its Checkbox. Order: Projects in sidebar order, then Position (seed.md). Mobile (< 48em, **decision**): rows on two lines (56 px): Checkbox · Title; under it dot + Project · Column · chip (11/16 dimmed), as the Agenda rows (10.2).
- Empty: «В пулах нет задач», 12/18 dimmed, 40 px. A search without a match: «Ничего не найдено» (reused).
- Footer: «Отмена», «Добавить» (disabled until a row is checked). «Добавить» sets the shown date as the Plan date of every checked Task.
- Seed (frame 17): «Дом» · «Сделать»: «Оплатить коммунальные услуги» (red «Вчера»), «Купить продукты на неделю» («Завтра»), «Разобрать балкон» («19 окт.»); «Работа» · «Бэклог»: «Разобрать входящую почту…» (no chip), «Настроить резервное копирование ноутбука» («21 окт.»).

### 9.17 «Правила дней» (phase C1, P-24), size md

- Title «Правила дней» (the button label reused, **decision**). No footer: every change saves at once; the close button and Esc close the dialog (12.1 #29).
- «Время на задачи в день»: `TextInput`, 160 px, the Day capacity as a duration («4 ч»); the parser and the error of the Estimate field (P-9), range 1 мин – 24 ч (P-24); saves on blur and Enter.
- 16 px, then the Day rules in creation order: rows 40 px with a 1 px bottom border: Tag name (13/20 500, 120 px, ellipsis) · details (12/18 dimmed, flexible, ellipsis) · pencil («Изменить») and trash («Удалить») ActionIcons, size sm (desktop on hover and focus-within, touch layouts always, as the Time entry rows of 8.1).
- Details (format): the weekdays in Monday-first order joined with «, » («Пн, Вт, Ср, Чт, Пт»); a date range as the Timesheet week label («16–18 окт.», «28 сент. – 4 окт.»), one date in the day-month form of P-7 («16 окт.»; the year only when not the current one), never «Сегодня», «Завтра» or «Вчера», an open range «с 16 окт.» in the same form; weekdays and a range joined with « · » («Сб, Вс · 16–18 окт.»); an own Day capacity last, after « · » («Сб, Вс · 2 ч»).
- Empty list: «Правил пока нет», 12/18 dimmed.
- Under the list, 8 px: Button «+ Правило дня» (the glossary label reused; subtle, compact-sm, plus) opens 9.18.
- Trash opens a Popover (as 9.14): «Удалить правило?» with «Отмена» and «Удалить» (red), size compact-sm.
- Seed (frame 18): «работа» «Пн, Вт, Ср, Чт, Пт»; «выходной» «Сб, Вс · 2 ч»; «дача» «16–18 окт.».

### 9.18 Day rule editor (phase C1, P-24), size md

- Opens over 9.17: a second `Modal` one layer up, centered, with the only overlay, so 9.17 stays visible under it (the stock `Modal.Stack` of Mantine 9.7.2 hides the lower dialog; README §3 22). Title «Новое правило дня» for a new rule, «Правило дня» (the glossary label reused) for an existing one.
- «Тег»: `TagsInput` with `maxTags={1}`, required: one Tag; Enter on a new name creates the Tag, as 8.8 (12.1 #19).
- «Дни недели»: `Chip.Group` multiple, «Пн» … «Вс», Chip size sm, 6 px apart.
- «Начало» and «Конец»: two `DatePickerInput`s side by side, 196 px each, clearable, the P-7 display. «Конец» has the placeholder «Без конца», is disabled until «Начало» is set, and its `minDate` is «Начало». One date = the same day in both. Mobile (< 48em, **decision**): «Начало» and «Конец» stack at full width.
- «Своё время на задачи»: `TextInput`, 160 px, optional, a duration (P-9), range 0 – 24 ч: 0 is accepted (P-24); its placeholder is the «Время на задачи в день» value (data, not copy).
- Footer: «Отмена», then «Создать» (new) or «Сохранить» (existing). Disabled until the Tag and a weekday or «Начало» are set (P-24).
- Frame 18: the rule «выходной»: pill «выходной»; «Сб», «Вс» checked; no dates; «Своё время на задачи» «2 ч».

### 9.19 Tag edit (phase B, P-23), size md

- Opens from a row of Settings «Теги» (10.5). Title «Редактировать тег».
- «Название»: `TextInput`, required, 1–40 characters, trimmed. A name used by another Tag (ignoring case) shows the field error «Тег с таким названием уже есть».
- «Важность по умолчанию»: `SegmentedControl` size xs, full width: «Нет», «Низкая», «Обычная», «Высокая»; «Нет» = none (the «Нет» of «Напоминать до срока» reused, **decision**).
- «Несовместим с тегами»: `MultiSelect` of the other Tags in name order, searchable, pills (`Pill` override, 3.1), chevron-down 16 at the right as the theme `Select`; it creates no Tag.
- Footer: «Отмена», «Сохранить».
- Frame 82 («нет сил»): «нет сил»; «Нет»; pills «спорт», «тяжёлое».

### 9.20 Tag delete (phase B, P-23), size sm

- Opens from the trash of a used Tag in Settings «Теги»; an unused Tag is deleted at once (P-23).
- No title: the text is the P-23 string with its counts, which already ends with the question (12.1 #21). The header keeps only the close button.
- Footer: «Отмена», «Удалить» (red).
- Frame 83 («работа»): «Тег используется в 6 задачах и 1 правиле дня. Удалить?».

### 9.21 Cycle data delete (phase D, P-29), size sm

- Title «Удалить все данные цикла?»; text «Данные цикла будут удалены навсегда. Ежедневные резервные копии хранят их до 7 дней, скачанные архивы — до их удаления.» (approved by the Owner on 2026-10-23, P-29).
- Footer: «Отмена», «Удалить» (red).

### 9.22 «Новый токен» (phase M, P-30), size md

- Title «Новый токен». `TextInput` «Название» (required, placeholder «Например, Claude Code»), focused on open.
- Footer: «Отмена», «Создать» (filled; disabled while the name is empty, 9.1). A duplicate name shows under the field the existing error text of `name_taken`; the 21st token shows «Можно создать не больше 20 токенов» as a red notification.
- Frame 86: the name «Cursor» typed, «Создать» enabled.

### 9.23 «Токен создан» (phase M, P-30), size md

- Opens in place of 9.22 after «Создать». Title «Токен создан». Text «Скопируйте токен сейчас: потом его не будет видно.», 13/20.
- Two read-only `TextInput`s, full width, monospace 12/18 value, each with a copy ActionIcon (aria-label «Скопировать») in the right section: «Токен» with the value, and «Команда для Claude Code» with `claude mcp add --transport http microjira <Адрес приложения>/mcp --header "Authorization: Bearer <value>"`, cut with an ellipsis. A focus selects the whole value. The copy rule is A-8 (`document.execCommand('copy')`); after a copy the icon turns into check (`--mj-final`) for 2 s (**decision**).
- Footer: «Готово» (filled) only. `Esc` and the close button also close; the value is then gone.
- Frame 87 (design-only value): name «Cursor», value `mj_MOCKtokenMOCKtokenMOCKtokenMOCKtokenMOCKtok`, the address «http://192.168.1.10:8080».

### 9.24 Agent token revoke (phase M, P-30), size sm

- Title «Отозвать токен «Codex»?»; text «Агент с этим токеном потеряет доступ.».
- Footer: «Отмена», «Отозвать» (red).
- Frame 88: the «Codex» row.

## 10. Pages

List pages (Agenda, Archive, Timesheet): content up to 960 px wide, left-aligned, padding 24 (mobile 16). Rows are 40 px with a 1 px border at the bottom and `--mj-row-hover` on hover; row markup in section 11 (Lists: no button wraps another button); icon buttons inside rows use `--ai-hover: var(--mj-card-hover)`. Group header bars are 32 px, background `--mj-column-bg`, radius 6, padding 0 10. Groups are 16 px apart; rows and sub-headers follow their header bar with no gap. A list-page `EmptyState` is centered horizontally in the content column; Agenda: centered at one third of the main area height (as 10.6); Archive and Timesheet: 64 px under the search field or the toolbar, which stay.

### 10.1 Login `/login` (P-17)

- No AppShell. The wallpaper (section 2). A centered glass panel, 360 px wide: background `--mj-card-bg`, blur 40, 1 px border `--mj-glass-edge`, radius 16, shadow `0 24px 60px var(--mj-glass-shadow)`, padding 24. Inside: wordmark «microjira», centered; 16 px; `PasswordInput` with the label «Пароль», no placeholder (autofocus); 12 px; Button «Войти» (filled, full width).
- Errors show as the PasswordInput error (11/16): «Неверный пароль»; «Слишком много попыток. Повторите через 12 мин.» (N = `retryAfterSeconds` rounded up to minutes; the mockup uses 12). Frames 02 and 03 show the field filled with 8 masked dots and the error under it.
- Mobile: the panel spans the width minus 16 px margins, centered vertically.

### 10.2 Agenda `/` (P-8)

- Groups in the order «Просрочено», «Сегодня», «Скоро»: header bar with the name (13/20 600) and the count (12/18 dimmed). An empty group is hidden (**decision**); with all three empty the page shows `EmptyState` calendar-check «Ближайших сроков нет» (P-8).
- «Скоро» day sub-headers, 28 px, 12/18 500 dimmed, 10 px left padding: «Завтра» for tomorrow, else «Пт, 16 окт.» (short weekday, day, month; the year only when not the current year).
- Row, desktop, left to right: Project (8 px dot + name, 12/18 dimmed, 120 px) · Title (13/20 500, flexible, ellipsis) · Column name (12/18 dimmed, 120 px) · Deadline chip (Card style, 128 px) · Spent time / Estimate (clock 12 + 12/18 dimmed, red on overrun, 120 px; empty when hidden, 7.4) · ⋯ (9.4; ActionIcon 28 px, shown on row hover and focus-within on desktop, always on mobile). A click anywhere on the row except ⋯ opens the Task modal (stretched Title button, section 11).
- Row, mobile, two lines (56 px): Title (13/20 500) and ⋯; under it dot + Project · Column · chip · Spent time / Estimate (11/16 dimmed).
- No Projects (fresh Instance, **pending** copy): `EmptyState` folder-plus, title «Проектов пока нет», Button «Создать проект» (filled, plus). The sidebar shows only «Сроки», «Журнал времени», «Проекты», «+ Проект» and the bottom block (phases C1, E: also «План» and «Статистика»); «Новая задача» is disabled.

Agenda data (seed, `now` = Wed 14 Oct 11:00). Empty Spent time cells are hidden items (7.4).

| Group / sub-header | Project | Title | Column | Deadline chip | Spent / Estimate |
|---|---|---|---|---|---|
| «Просрочено» 3 | Ремонт | Купить краску | Закупка | red «11 окт.» | |
| | Работа | Обновить презентацию для клиента | На проверке | red «Вчера, 15:00» | red «3 ч / 2 ч» |
| | Дом | Оплатить коммунальные услуги | Сделать | red «Вчера» | |
| «Сегодня» 2 | Дом | Починить кран на кухне | В работе | orange «Сегодня, 18:00» | «30 мин / 1 ч» |
| | Работа | Созвон с подрядчиком | Сделать | orange «Сегодня» | «0 мин / 30 мин» |
| «Скоро» 7 · «Завтра» | Работа | Написать ТЗ на лендинг | Сделать | «Завтра, 10:00» | «45 мин / 3 ч» |
| | Дом | Купить продукты на неделю | Сделать | «Завтра» | |
| «Пт, 16 окт.» | Ремонт | Выбрать плитку для ванной | Идеи | «16 окт.» | |
| «Сб, 17 окт.» | Работа | Подготовить отчёт за квартал | В работе | «17 окт., 12:00» | «3 ч 30 мин / 6 ч» |
| «Вс, 18 окт.» | Ремонт | Покрасить стены в спальне | Работы | «18 окт.» | «5 ч / 8 ч» |
| «Пн, 19 окт.» | Дом | Разобрать балкон | Сделать | «19 окт.» | «0 мин / 4 ч» |
| «Ср, 21 окт.» | Работа | Настроить резервное копирование ноутбука | Бэклог | «21 окт.» | «0 мин / 2 ч» |

### 10.3 Archive `/projects/:projectId/archive` (P-13)

- Page title «Дом / Архив» (**pending** pattern, 6.1).
- Search `TextInput`, 320 px, search icon, placeholder «Поиск» (server-side, P-13).
- Mantine `Table`, rows 40 px, 1 px row borders; header row 12/18 500 dimmed with «Название», «Выполнена», «Затрачено» (glossary labels, **decision**); cells: Title (13/20 500) · completion date (P-7 display, 120 px) · Spent time (120 px; «—» without Time entries, **pending**) · Buttons compact-sm «Восстановить» (default, archive-restore) and «Удалить» (subtle red, trash; opens 9.12 with the row's counts).
- A click on a row (outside the buttons) opens the Archived Task modal (8.1). The Title cell holds an `UnstyledButton`, so the keyboard can open it too (section 11).
- «Показать ещё» (Button default, centered) under the table when another page exists.
- Empty: `EmptyState` archive «В архиве пусто».
- A search with no match: `EmptyState` search-x «Ничего не найдено» (the P-12 string reused).
- Mobile: rows on two lines (Title; date · Spent time) with a ⋯ menu holding «Восстановить» and «Удалить» (**decision**).
- Seed: «Дом» has one row: «Вызвать мастера по стиральной машине» · «10 окт.» · «—». «Работа» and «Ремонт» are empty.

### 10.4 Timesheet `/time` (P-9)

- Toolbar (controls 36 px, 8 px apart): ActionIcon chevron-left (aria-label «Предыдущая неделя», **pending**) · week label «12–18 окт.» (13/20 600, centered, 120 px; **pending** format: P-7 date style, «28 сент. – 4 окт.» across months, the year only when not the current year) · ActionIcon chevron-right («Следующая неделя», **pending**) · Button «Эта неделя» (default; disabled while the current week is shown, **decision**) · flexible gap · Select «Все проекты» (200 px; options with color dots).
- Week total, 12 px under the toolbar: «Итого за неделю» (12/18 dimmed, **pending**) and the value (15/22 600). Hidden for an empty week (**decision**).
- Day groups, Monday first; days without Time entries are hidden (**pending**). Header bar: «Пн, 12 окт.» (13/20 600; the P-8 sub-header format, **pending**) at the left, the day total (13/20 600) at the right.
- Rows: Project (dot + name, 12/18 dimmed, 120 px) · Task Title (13/20 500, flexible, ellipsis; a click opens the Task modal) · duration (13/20, 80 px, right-aligned) · note (12/18 dimmed, 240 px, ellipsis) · pencil and trash ActionIcons (desktop on hover and focus-within, touch layouts always), disabled for Archived Tasks (P-9). Inline edit as in 8.1. Row order = API order (oldest `createdAt` first).
- Empty week: `EmptyState` timer «За эту неделю записей нет»; the toolbar stays.
- Mobile: rows on two lines: Title, duration, then pencil and trash at the right end; dot + Project · note. The toolbar takes two rows, 8 px apart: row 1 = «‹», week label (flexible, centered), «›», «Эта неделя»; row 2 = Select «Все проекты», full width. The week total follows 12 px below.

Timesheet data, `?week=2026-W42` (Mon 12 – Sun 18 Oct). Row order assumes the seed command writes Time entries in seed.md table order. Entries of Sun 11 Oct and Thu 8 Oct belong to week 41.

| Day header | Day total | Rows: Project · Title · duration · note |
|---|---|---|
| «Пн, 12 окт.» | «5 ч 10 мин» | Дом · Заменить лампочку в коридоре · 10 мин · —; Работа · Обновить презентацию для клиента · 2 ч · —; Ремонт · Покрасить стены в спальне · 3 ч · «Первый слой» |
| «Вт, 13 окт.» | «3 ч 45 мин» | Работа · Написать ТЗ на лендинг · 45 мин · «Структура»; Работа · Подготовить отчёт за квартал · 2 ч · «Собрал данные»; Работа · Обновить презентацию для клиента · 1 ч · «Правки» |
| «Ср, 14 окт.» | «2 ч» | Дом · Починить кран на кухне · 30 мин · «Купил картридж»; Работа · Подготовить отчёт за квартал · 1 ч 30 мин · «Черновик» |

Week total «10 ч 55 мин». In the rows, «—» = no note (the cell stays empty).

### 10.5 Settings `/settings` (P-18, P-16.1)

- Content up to 640 px, padding 24. Sections 32 px apart; each has an h2 title (16/24 600), 12 px, then its controls. Inputs have the label above (Mantine default) and are at most 400 px wide.
- The frame grows in height to show every section (full-page frame, about 1440×1120 in v1; mobile also full-page). The screenshot spec captures `/settings` with `fullPage`. (phases A, B, T, D) The new sections make it taller; the height follows the content.

| Section (P-18 order) | Content and mockup data |
|---|---|
| «Общие» (**pending** title) | «Часовой пояс»: searchable Select, «Europe/Moscow». «Адрес приложения»: TextInput «http://192.168.1.10:8080» (data-model.md example); description «Этот адрес открывается из Telegram. Телефон должен иметь доступ к нему (LAN или VPN).» |
| «Telegram» (**pending** title) | One status line (icon 16 + 13/20 text) and the actions, Buttons size sm, 8 px apart. Default frame: circle-check (`--mj-final`) «Подключено: @owner»; Buttons «Отправить тест» (send) and «Отключить» (unlink), variant default. Other states: see below. (phase T) In the `linked` state, 16 px under the actions, also «Задачи из Telegram» and «Кнопки в напоминаниях» (below). |
| «Уведомления» | The global Switch sits at the right end of the section title row (aria-label «Уведомления»), on. «Время дайджеста»: TimeInput «09:00», 120 px. «Напоминать до срока»: Select «Нет», «15 мин», «1 ч», «3 ч», «1 день»; value «1 ч»; 200 px. «Тихие часы»: Switch, on; under it one row «с» [23:00] «до» [08:00] (TimeInputs 120 px; «с», «до» **pending**). With the global switch off, every field of the section is disabled (**decision**). |
| (phase B) «Теги» | The Tag list (below). |
| (phase A) «Архив» | «Архивировать выполненные задачи»: `Select`, 200 px, «Никогда», «Через 3 дня», «Через 7 дней», «Через 14 дней», «Через 30 дней»; value «Через 7 дней»; description «Выполненная задача уходит в архив, если её не меняли столько дней. Проверка — в полночь.» (P-13). |
| (phase D) «Цикл» | `Switch` «Учитывать цикл», drawn as «Тихие часы»; off. The other fields show only while it is on (below; frame 85). |
| «Резервные копии» | «Последняя копия: сегодня, 03:00» (label **pending**; value in P-7 style, lower case after the colon as in P-16.3); before the first copy «Последняя копия: нет»; Button «Скачать архив» (download, default). |
| (phase M) «Агенты» | The Agent token list (below). |
| «Безопасность» | Button «Выйти на всех устройствах» (log-out, default). |
| «О программе» | «Версия 1.0.0» (label **pending**), 13/20 dimmed. |

Telegram states (P-16.1; `TelegramStatus.state`), mockup bot `microjira_home_bot`:

| State | Status line | Actions |
|---|---|---|
| `linked` | circle-check `--mj-final`, «Подключено: @owner» | «Отправить тест», «Отключить» |
| `not_configured` | info dimmed, «Бот не настроен»; hint 12/18 dimmed «Укажите токен в переменной MICROJIRA_TELEGRAM_TOKEN и перезапустите сервер.» (**pending**) | none |
| `token_invalid` | triangle-alert `--mj-overdue`, «Токен недействителен» | none |
| `none` | no icon; dimmed text «Не подключено» | «Подключить Telegram» (send, filled) |
| `pending` | Mantine `Loader` size xs, «Ожидание подключения…» | Button «Открыть в Telegram» (send, filled; opens `https://t.me/microjira_home_bot?start=<code>`; **pending**) and a 160 px QR code of the same link (`react-qr-code`; the mockup encodes `https://t.me/microjira_home_bot?start=MOCKCODE`), black on a white 8 px padded square with a 1 px border in both themes |
| `blocked` | triangle-alert `--mj-overdue`, «Бот заблокирован в Telegram» | «Отключить» |

«Отправить тест» answers with a notification: «Тестовое сообщение отправлено» (green, circle-check) or «Не удалось отправить тестовое сообщение» (red, triangle-alert); when Telegram rejects the URL button: «Telegram не принимает этот адрес в кнопке — ссылки будут приходить текстом» (P-16.5).

Telegram additions (phase T, P-26.1, P-26.3). Only in the `linked` state (12.1 #20: both settings act only through a Linked chat), 16 px apart:

- «Задачи из Telegram» (input label): two `Select`s side by side, 196 px each, 8 px apart, aria-labels «Проект» and «Колонка» (existing labels): the Projects in sidebar order, then the Columns of the chosen Project in Board order. Seed: «Дом», «Сделать» (the P-26.1 default).
- «Кнопки в напоминаниях» (input label) with the description «До 6 кнопок, по две в ряд». Then, for «До срока» and for «Срок наступил», a sub-label (12/18 500 dimmed) and under it:
  - a 2-column grid, 480 px (the Owner widened it from 400 on 2026-10-26, task 048 part A, so «В следующую колонку» fits its item), 8 px gaps, of the chosen buttons in order, left to right, then top to bottom, as the Bot shows them. Each item: 36 px, the default Button look (`--mj-input-bg`, 1 px `--mj-input-border`, radius 10), padding 0 4 0 12: label 12/18 · flexible gap · ActionIcons size sm: arrow-left (aria-label «Сдвинуть влево»; disabled on the first item), arrow-right («Сдвинуть вправо»; disabled on the last), x («Убрать») (existing labels reused);
  - 8 px under the grid: `Select`, 196 px, placeholder «Добавить кнопку», options = the P-26.3 buttons not chosen yet, in P-26.3 order; hidden at 6 buttons.
  - Each change saves at once.
  - Seed (the P-16.3 defaults, frame 80): «До срока»: «Готово», «Открыть»; «Срок наступил»: «Готово», «На завтра», «Открыть».
- Mobile (< 48em, **decision**): the two «Задачи из Telegram» Selects stack at full width; the button grid is full width with one item per row, in the same order; the «Добавить кнопку» Select is full width.
- Frame 84 (design-only data): «Задачи из Telegram» «Дом» · «Сделать»; «До срока»: «Готово», «Через 1 ч», «Открыть»; «Срок наступил»: «Готово», «На завтра», «Через 1 ч», «В план на сегодня», «В следующую колонку», «Открыть» (six: no «Добавить кнопку»).

«Теги» (phase B, P-23):

- Rows in name order, 40 px, 1 px bottom border, hover `--mj-row-hover` (as the list rows of section 10): name (13/20 500, 160 px, ellipsis) · details (12/18 dimmed, flexible, ellipsis) · trash ActionIcon (aria-label «Удалить»; desktop on hover and focus-within, touch layouts always). A click on the row opens 9.19 (a stretched name button, section 11). Trash: a used Tag opens 9.20, an unused one is deleted at once.
- Details (pattern «<label>: <value>», parts joined with « · », empty when neither is set): «Важность по умолчанию: Высокая»; «Несовместим с тегами: спорт, тяжёлое».
- No create button: a Tag is created in the Task modal (8.8) or in a Day rule or the Cycle mapping (9.18, below).
- Empty: «Тегов пока нет», 13/20 dimmed.
- Seed: «выходной»; «дача»; «дом»; «здоровье» «Важность по умолчанию: Высокая»; «нет сил» «Несовместим с тегами: спорт, тяжёлое»; «работа»; «спорт»; «тяжёлое».

«Цикл» (phase D, P-29). While «Учитывать цикл» is on, under the switch, 12 px apart:

- «Обычная длина цикла» and «Обычная длительность»: `NumberInput`s side by side, 120 px each, rightSection «д» (the P-24 day unit reused).
- «Даты цикла» (input label): rows 32 px, newest first: the period as the Timesheet week label («16–19 сент.»; without an end «с 16 сент.», the pattern of 9.17), 13/20 · pencil and trash ActionIcons size sm (as the Time entry rows). Under them Button «+ Начало цикла» (subtle, compact-sm, plus): it adds a row with the two `DatePickerInput`s «Начало» (required) and «Конец» (optional) of 9.18, saved once «Начало» is set; pencil turns a row into the same inputs (**decision**).
- Tag mapping: label «Дни менструации → тег …» and under it a `TagsInput` with `maxTags={1}`, 200 px (as 9.18); label «За N дней до начала → тег …», with N the current value in its one/few/many form (P-29; the letter N while empty), and under it a `NumberInput` (80 px, aria-label «Число дней») and a `TagsInput` (200 px, `maxTags={1}`) side by side, 8 px apart.
- Button «Удалить все данные цикла» (variant default, red text, trash) opens 9.21. It shows while any Cycle data exists, with the switch on or off (12.1 #28).
- Seed (frame 80): off, no data: only the switch.
«Агенты» (phase M, P-30), between «Резервные копии» and «Безопасность» (P-18):

- Description under the title, 12/18 dimmed: «ИИ-агент работает с проектами и задачами по запросу. Адрес для подключения: http://192.168.1.10:8080/mcp» (the address is «Адрес приложения» + `/mcp`).
- Rows in creation order, 40 px, 1 px bottom border, hover `--mj-row-hover`, as the «Теги» rows: name (13/20 500, 160 px, ellipsis) · details (12/18 dimmed, flexible, ellipsis): «Создан 4 окт.» · «Использован сегодня, 10:42» or «Не использовался» (dates as P-7) · trash ActionIcon (aria-label «Отозвать»; desktop on hover and focus-within, touch layouts always). The row itself has no click. Trash opens 9.24.
- Under the rows, 12 px: Button «Создать токен» (default, plus) opens 9.22. At 20 tokens it is hidden and the hint «Можно создать до 20 токенов» (12/18 dimmed) stands in its place.
- Empty: «Токенов пока нет», 13/20 dimmed, then the Button.
- Mobile (< 48em): the same rows; details wrap under the name when they do not fit (**decision**).
- Seed (frame 80): «Claude Code» «Создан 4 окт.» · «Использован сегодня, 10:42»; «Codex» «Создан 12 окт.» · «Не использовался».

- Frame 85 (design-only data, also used by frame 19): on; «Обычная длина цикла» 28; «Обычная длительность» 4; «Даты цикла» «16–19 сент.», «19–22 авг.», «22–25 июля» (the P-7 month form of the product, task 050); «Дни менструации → тег …» = «нет сил»; «За N дней до начала → тег …» empty. The prediction gives 14–17 Oct (D+0 to D+3) the predicted Tag «нет сил».

### 10.6 Not found (P-19)

AppShell with the sidebar; no page title, no active item. Main area: `EmptyState` file-question-mark «Страница не найдена», centered at one third of the height. No button: the sidebar is the way out.

### 10.7 Day plan `/plan` (phases C1, C2, D; P-24, P-25, P-29)

```
header 48  | План                                            [+ Новая задача] [(*)] |
toolbar 36 | [<]   Сегодня   [>]                 [* Предложить план] [Правила дней] |
day header | (работа)                                           3 ч 30 мин из 4 ч  |
           | [==========================================------]                  |
blocks     | ! Конфликты (2)                                 phase D, when any     |
           | * Предложенный план                    [Принять всё]  phase C2        |
           | | Дом  Записаться к стоматологу  (Не сделано 13 окт.) [Принять] [Убрать]|
           | Не сделано раньше (1)                           only on today          |
           |   Дом  Записаться к стоматологу ^  Вчера     [На сегодня] [Убрать из плана]
           | План (4)                                       [Добавить из пула]      |
           |   Работа  Подготовить отчёт за квартал ^  [17 окт., 12:00]  Запас 3 д  2 ч 30 мин
```

- A list page (section 10): content up to 960 px, padding 24; group header bars and rows as there. Page title «План» (6.1).
- Toolbar, controls 36 px, 8 px apart (as the Timesheet, 10.4): ActionIcon chevron-left (aria-label «Предыдущий день») · day label (13/20 600, centered, 120 px; the P-7 date display: «Сегодня», «Завтра», «Вчера», «20 окт.») · ActionIcon chevron-right («Следующий день») · flexible gap · (phase C2) Button «Предложить план» (default, sparkles; disabled on a past date) · Button «Правила дней» (default, calendar-cog; opens 9.17).
- Day header, 12 px under the toolbar, 28 px high: the date's Tags as Tag chips (7.3) in name order, then (phase D) the predicted Cycle Tags, which read «≈ нет сил» · flexible gap · the capacity «3 ч 30 мин из 4 ч» (13/20 500, tabular figures; P-24), in `--mj-overdue` when the total exceeds the Day capacity. 8 px under it a `Progress.Root` size sm (5 px), radius xl, as the Task modal bar (8.1): one primary section = total / capacity; over capacity a primary section = capacity / total and a `--mj-overdue` section for the rest. A Day capacity of 0 gives an empty track.
- Then, 16 px apart, in this order: Conflicts (phase D), Plan draft (phase C2), «Не сделано раньше (N)», «План (N)». A block with nothing in it is hidden; «План (N)» shows even at 0 while any other block shows, because it holds «Добавить из пула». With nothing at all: the empty state below.
- Row, desktop: 40 px, 56 px with a warning line. Project (8 px dot + name, 12/18 dimmed, 120 px) · Title (13/20 500, flexible, ellipsis) with the Importance icon (7.3) 6 px after it · Deadline chip (Card style, 128 px; empty without a Deadline) · Slack (12/18, 96 px: «Запас 3 д» dimmed, «Не успеть к сроку» `--mj-overdue`, «Просрочена» `--mj-overdue` for an Overdue Task; empty without a Deadline) · remaining work (12/18 dimmed, 96 px, right-aligned: «2 ч 30 мин»; «без оценки» when the Task has no Estimate) (columns of 12.1 #22). A click on the row opens the Task modal (stretched Title button, section 11). A Completed row: opacity `--mj-completed-opacity`, circle-check 14 `--mj-final` before the Title, grey chip, no Slack, no remaining work, no warning line (P-24).
- Warning line (P-24): under the Title, 12/18 `--mantine-color-orange-text`, triangle-alert 12, the P-24 texts joined with « · »: «План позже срока», «Не подходит по тегам: дача», «Несовместимо с тегом дня: нет сил», «Не помещается в день — разбейте задачу». Over capacity shows only in the day header.
- «Не сделано раньше (N)», only on today: rows Project · Title (+ Importance icon) · the old Plan date (12/18 dimmed, 96 px, P-7: «Вчера») · Deadline chip · Buttons compact-sm, always visible, 8 px apart: «На сегодня» (default), «Убрать из плана» (subtle).
- «План (N)»: at the right end of its header bar Button «Добавить из пула» (compact-sm, subtle, list-plus 14; opens 9.16; disabled on a past date). Rows in the P-24 order.
- (phase C2) Plan draft (P-25), shown after «Предложить план» or for the morning draft of today. Header bar fill `--mantine-color-blue-light` (section 2): sparkles 14 primary + «Предложенный план» (13/20 600) · Button «Принять всё» (compact-sm, filled, check-check 14) at the right. Rows in draft order: Project · Title · Deadline chip · reason chip (128 px; empty when none applies) · remaining work · Buttons «Принять» (compact-sm, default) and «Убрать» (compact-sm, subtle). Each draft row has a 2 px primary bar inside its left edge (height = row − 8 px, radius 1): Pencil has no dashed stroke (section 2). Reason chip: the Tag chip shape (7.3) on `--mantine-color-blue-light`, text 11/16 500 in text color: «Не сделано 13 окт.», «Запас 2 д», «Высокая важность», «Тег дня: работа»; a Slack below 0 reads «Не успеть к сроку» and an Overdue Task «Просрочена», both in `--mj-overdue`. A Task larger than the whole Day capacity: no primary bar, the warning line «Не помещается в день — разбейте задачу», only «Убрать» (12.1 #24). No candidate: the header bar and one 40 px line «Нечего предложить» (12/18 dimmed).
- (phase D) Conflicts (P-29): on every date while a Conflict exists (12.1 #23). Header bar fill `--mantine-color-orange-light`: triangle-alert 14 + «Конфликты (2)», both `--mantine-color-orange-text`. Rows: Project · Title · Plan date (12/18 dimmed, 96 px, the P-7 display: «Завтра», «16 окт.») · warning line · Buttons compact-sm at the right: «Перенести на 19 окт.» (default; hidden when no date suits), «Вернуть в пул» (subtle), «Отменить» (subtle; hidden when the Project has no Final column of the kind cancellation).
- Empty (frame 15): the toolbar and the day header stay; 64 px under them `EmptyState` calendar-days «На этот день задач нет» with Button «Добавить из пула» (default, list-plus; hidden on a past date).
- Mobile (< 48em): one column, padding 16. The toolbar takes two rows, 8 px apart: row 1 = «‹», day label (flexible, centered), «›»; row 2 = «Предложить план» and «Правила дней», half width each. Rows become two lines (56 px): Title (13/20 500) with the Importance icon; under it dot + Project · chip · Slack (or reason chip) · remaining work (11/16 dimmed). The warning line and the row Buttons (compact-sm, 8 px apart) add a line each. No drag & drop (P-24).

Day plan data (seed, frame 14, D+0 «Сегодня»): day header «работа», «3 ч 30 мин из 4 ч», bar 87.5 %. «Не сделано раньше (1)»: «Дом» · «Записаться к стоматологу» (Importance icon) · «Вчера» · no chip.

| «План (4)» | Project | Deadline chip | Slack | Remaining work |
|---|---|---|---|---|
| «Подготовить отчёт за квартал» (Importance icon) | Работа | «17 окт., 12:00» | «Запас 3 д» | «2 ч 30 мин» |
| «Починить кран на кухне» | Дом | orange «Сегодня, 18:00» | «Запас 0 д» | «30 мин» |
| «Выбрать плитку для ванной» | Ремонт | «16 окт.» | «Запас 3 д» | «без оценки» |
| «Заменить лампочку в коридоре» (Completed, dimmed) | Дом | grey «12 окт.» | — | — |

Plan draft data (seed, frame 16, D+1 «Завтра»): day header «работа», «0 мин из 4 ч», empty track; «План (0)» with «Добавить из пула»; no «Не сделано раньше».

| «Предложенный план» | Project | Deadline chip | Reason chip | Remaining work |
|---|---|---|---|---|
| «Записаться к стоматологу» (Importance icon) | Дом | — | «Не сделано 13 окт.» | «без оценки» |
| «Оплатить коммунальные услуги» | Дом | red «Вчера» | red «Просрочена» | «без оценки» |
| «Купить продукты на неделю» | Дом | «Завтра» | «Запас 2 д» | «без оценки» |
| «Настроить резервное копирование ноутбука» | Работа | «21 окт.» | «Запас 7 д» | «2 ч» |
| «Разобрать входящую почту…» | Работа | — | «Тег дня: работа» | «без оценки» |

Conflicts data (design-only, frame 19, today): seed plus the Cycle data of frame 85 (10.5: predicted «нет сил» on 14–17 Oct), plus design-only Plan dates: «Оплатить коммунальные услуги» on D+0; «Разобрать входящую почту…» on D+1 with the extra Tag «тяжёлое».

- Day header: «работа», «≈ нет сил»; «4 ч из 4 ч», full bar.
- «Конфликты (2)»: «Работа» · «Разобрать входящую почту…» · «Завтра» · «Несовместимо с тегом дня: нет сил» · «Перенести на 19 окт.», «Вернуть в пул», «Отменить»; «Ремонт» · «Покрасить стены в спальне» · «16 окт.» · «Несовместимо с тегом дня: нет сил» · «Перенести на 18 окт.», «Вернуть в пул» (no «Отменить»: «Ремонт» has no cancellation column).
- «Не сделано раньше (1)» as frame 14.
- «План (5)»: «Подготовить отчёт за квартал», «Оплатить коммунальные услуги» (red «Вчера», red «Просрочена», «без оценки», warning line «План позже срока»), «Починить кран на кухне», «Выбрать плитку для ванной», «Заменить лампочку в коридоре»; the other values as frame 14.

### 10.8 Statistics `/stats` (phase E, P-28)

```
header 48 | Статистика                                     [+ Новая задача] [(*)] |
toolbar   | [ 4 недели | 8 недель | 12 недель ]                                   |
          | +- Время по тегам -------------------------------- (o) По проектам -+ |
          | | Задача с несколькими тегами учитывается целиком в каждом теге      | |
          | | 16 ч -                                                             | |
          | |  8 ч -                                                ##   ##      | |
          | |      24 авг.  31 авг.  ...                           5 окт. 12 окт.| |
          | | [#] тяжёлое 10 ч 30 мин  [#] работа 7 ч 15 мин  [#] дача 5 ч  ...  | |
          | +--------------------------------------------------------------------+ |
          | +- Выполнено за неделю ----------+ +- Выполнено после срока ---------+ |
          | +- Точность оценок --------------+                                     |
```

- Content up to 960 px, padding 24, left-aligned (as the list pages). Page title «Статистика». The route loads lazily with its chart packages (section 11).
- Toolbar: `SegmentedControl` size sm (36 px; override 3.1): «4 недели», «8 недель», «12 недель»; «8 недель» by default.
- Blocks, 16 px under the toolbar and 16 px apart: «Время по тегам» full width; under it a 2-column grid, 16 px gap: «Выполнено за неделю», «Выполнено после срока»; then «Точность оценок» in the left column (**decision**). Each block: the Statistics block surface (section 2), padding 16; title (h3, 14/20 600) at the top left; the chart 12 px under the title (or under the note).
- Charts: `@mantine/charts` `BarChart`. Bars at most 24 px wide, oldest week at the left; top end radius 4. Axis ticks 11/16 dimmed, tabular figures; horizontal grid lines only, solid 1 px `--mj-border` (no dashes: `strokeDasharray` off; Pencil has no dashed stroke); no vertical grid. X ticks: the Monday of each ISO week in the day-month form of P-7 («12 окт.»; the year only when not the current one), never «Сегодня», «Завтра» or «Вчера». Tooltip on hover and keyboard focus of a bar: the chart tooltip surface (section 2), padding 8 12, 12/18: the week label as the Timesheet («5–11 окт.»), then the values.
- «Время по тегам»: `Switch` size sm «По проектам» at the right end of the title row. Under the title, 4 px, the note «Задача с несколькими тегами учитывается целиком в каждом теге» (12/18 dimmed). `BarChart` `type="stacked"`, height 220; y ticks are durations (P-9: «4 ч», «8 ч»). Series from the bottom up: the Tags by Spent time in the period, most first (at most 6), then «Другое», then «Без тегов»; colors `--mj-chart-1` … `--mj-chart-6` by that position (Tags have no color, P-23), «Другое» `--mj-chart-other`, «Без тегов» `--mj-chart-none`. A series with 0 in the period is left out. Stacked segments are 2 px apart (code: segment stroke 2 px in `--mj-card-bg`). With «По проектам» on: the 6 Projects with the most Spent time, from the bottom up in sidebar order, each in its Project dot color (`--mj-dot-<color>`), then «Другое»; no «Без тегов» (12.1 #25).
- Legend of «Время по тегам», 12 px under the chart, items wrap 16 px apart: a 10 px square (radius 2) in the series color, the name (12/18 text) and the series total for the period (12/18 dimmed, P-9). It names every shown series (the relief for the light colors, 3.2). The tooltip lists the series with a value in that week, top of the stack first.
- «Выполнено за неделю»: `BarChart`, height 180, one series `--mj-chart-1`, y = Tasks (whole numbers); tooltip: week label, count.
- «Выполнено после срока»: `BarChart`, height 180, `--mj-chart-1`, y = share 0–100 % («50 %»); a week without a Completed Task (kind completion) that has a Deadline has no bar; tooltip: week label and «0 из 3» (the count pattern of P-3).
- «Точность оценок»: `BarChart`, height 180, `--mj-chart-1`, one bar per calendar month that overlaps the period, oldest at the left; y = the median Spent time / Estimate as a percent («88 %»); x tick = the month («Октябрь»; with the year only when not the current year, «Декабрь 2025») and under it the Task count, 11/16 dimmed («2 задачи», P-20 forms). A month without such Tasks has no bar and no count.
- A block without data in the period keeps its title and shows «Нет данных за этот период» (12/18 dimmed), centered, in place of the chart (and the legend).
- Too little data (frame 73): with no Time entry and no Task Completed in a Final column of the kind completion in the period, the toolbar stays and `EmptyState` chart-column «Пока мало данных» sits 64 px under it (12.1 #25).
- Mobile (< 48em): one column, padding 16; the `SegmentedControl` full width; blocks full width (358 px); chart heights 200 and 160; the legend wraps.

Statistics data (seed, frame 72, «8 недель» = W35–W42, x ticks «24 авг.», «31 авг.», «7 сент.», «14 сент.», «21 сент.», «28 сент.», «5 окт.», «12 окт.»; only the last two weeks have values):

- «Время по тегам» (y 0–16 ч, ticks every 4 ч): «тяжёлое» (`--mj-chart-1`) 7 ч 30 мин / 3 ч; «работа» (`-2`) 0 / 7 ч 15 мин; «дача» (`-3`) 2 ч / 3 ч; «дом» (`-4`) 0 / 40 мин (W41 / W42). Legend: «тяжёлое» «10 ч 30 мин», «работа» «7 ч 15 мин», «дача» «5 ч», «дом» «40 мин». No «Другое», no «Без тегов» (0). «По проектам» off.
- «Выполнено за неделю»: W41 3, W42 1 (y 0–4).
- «Выполнено после срока»: W41 0 % («0 из 3»), W42 0 % («0 из 1»): zero bars draw nothing; other weeks have no bar.
- «Точность оценок»: «Август», «Сентябрь» without a bar; «Октябрь» 88 %, «2 задачи».

## 11. Component map

Packages: only A-2 (`@mantine/core`, `hooks`, `dates`, `notifications`, `modals`, `form`, `tiptap` 9.7.2, `lucide-react`, `react-qr-code`, `@dnd-kit/*`). No `@mantine/dropzone`, `spotlight`, `carousel` or `charts`. (phase E) The ban on charts is lifted for `/stats` only: `@mantine/charts` and its peer `recharts`, at the exact pins that the phase E task adds to A-2, imported only by the lazy `/stats` route. "Tasks" are the planned task numbers of the task plan; `docs/tasks/README.md` is authoritative once it exists.

| Element | Component | Key props, notes | P-n | Tasks |
|---|---|---|---|---|
| App frame | `AppShell` | `layout="alt"`; navbar 240, breakpoint sm, collapsed on mobile; header 48 | P-19 | 003 |
| Sidebar items | `NavLink` | leftSection icon or dot; rightSection `Badge`; override in 3.1 | P-2, P-8, P-19 | 003, 010 |
| Overdue badges | `Badge` | size sm, variant filled, color red, `circle` | P-2, P-8 | 010, 023 |
| Mobile navigation | `Burger` + `Drawer` | Drawer left, floating glass panel 232 wide (6.2) | P-19 | 003 |
| Theme control | `ActionIcon` + `Menu` (`Menu.RadioGroup`, `Menu.RadioItem`) | `useMantineColorScheme` | P-19 | 003 |
| Page title | `Title order={1}` | 20/28; mobile 16/24 | P-19 | 003 |
| Board search | `TextInput` | leftSection search, rightSection `CloseButton` | P-12 | 020 |
| Due filter | `Chip.Group` + `Chip` | single, size sm, variant outline; `onClick` clears the active value | P-12 | 020 |
| Board, Column, Card, ghost column, quick add | custom (CSS Modules) + `@dnd-kit` | 7.1–7.3 | P-3 to P-6 | 012, 014 |
| Deadline chip | custom `DeadlineChip` (Card CSS Module), also used by Agenda rows | 7.3, 10.2 | P-7 | 014, 023 |
| Column, Card, Project, Agenda menus | `Menu` (`Menu.CheckboxItem`; `Menu.Sub` on desktop only) | 9.2–9.5 | P-3, P-5, P-8, P-13, P-14 | 010, 012, 014, 023 |
| Tooltips | `Tooltip` | Final icon, Muted icon, theme control, swatches, every ⋯ («Действия») | P-3 | 012, 014 |
| Mobile Column tabs | `Tabs` inside `Scroller` | `Tabs.List` with `flex-wrap: nowrap` | P-19 | 030 |
| Task modal | `Modal` | size 960, `fullScreen` below 48em, custom header | P-15 | 015 |
| Breadcrumb | `Breadcrumbs` | separator «/» | P-15 | 015 |
| Description | `RichTextEditor` (@mantine/tiptap) | variant subtle, sticky toolbar, Lucide `icon` per control, `labels` from ru.ts, override in 3.1; TaskList through `getTaskListExtension(TaskList)` from @mantine/tiptap (a plain `TaskList` renders bullets and native checkboxes) | P-10 | 016 |
| «Колонка» | `Select` | | P-15 | 015 |
| «Срок» | `Button` + `Popover` + `DatePicker` (`presets`) + `Switch` + `TimeInput` | 8.2 | P-7 | 015 |
| «Не напоминать», «Уведомления», «Тихие часы» | `Switch` | | P-15, P-18 | 015, 025 |
| Estimate and duration | `TextInput` + `Button` size compact-xs for presets | presets are actions, not toggles | P-9 | 018 |
| Spent / Estimate bar | `Progress.Root` + `Progress.Section` | two sections on overrun | P-9 | 018 |
| Time entry date | `DatePickerInput` | `maxDate` = today; `valueFormatter` from lib/dates | P-9 | 018 |
| Small confirms | `Popover` | Time entry and Attachment delete | P-9, P-11 | 017, 018 |
| Attachments | `FileButton`, `SimpleGrid`, `AspectRatio`, `Image` | | P-11 | 017 |
| Lightbox | `Modal` | size auto | P-11 | 017 |
| Banners | `Alert` | variant light; radius 0 for app banners | P-13, P-15, P-19 | 015, 021, 031 |
| Dialogs | `Modal` size md (440); `modals.openConfirmModal` size sm (380) | 9.1 | P-2 to P-14 | 010, 012, 014, 021, 022 |
| Project color | `ColorSwatch` ×8 | Mantine `CheckIcon` inside the selected one | P-2 | 010 |
| Project dot | `ColorSwatch` size 8, `withShadow={false}`, color `var(--mj-dot-<color>)` (§3.2) | sidebar items, Agenda and Timesheet rows, Timesheet Project Select options; 6.1, 10.2, 10.4 | P-2 | 010, 019, 023 |
| Lists | `Table` (Archive); rows of `Group`, a div (Agenda, Timesheet) | 10.2–10.4. Agenda: the Title is an `UnstyledButton` whose `::after` covers the row (stretched link; the row has `position: relative`); ⋯ sits above it (`position: relative; z-index: 1`). Timesheet: only the Title is an `UnstyledButton`; pencil and trash are its siblings. Archive: the Title cell holds an `UnstyledButton`, so the keyboard can open the row. A `<button>` row around the ⋯, pencil or trash buttons is invalid HTML (React logs a DOM-nesting error). The `::after` and row hover rules live in `theme/global.css` | P-8, P-9, P-13 | 019, 021, 023 |
| Group header bar | `Group` `h={32}` `px={10}` `bg="var(--mj-column-bg)"` `bdrs="sm"` (4 px), `justify="space-between"` | Agenda groups, Timesheet days; 10 | P-8, P-9 | 019, 023 |
| Empty states | `EmptyState` (Mantine 9) | `icon`, `title`, actions | P-8, P-9, P-12, P-13, P-19 | various |
| Loading | `Skeleton` | 7.5 | — | 012 |
| Notifications | `notifications.show` | Mantine default position | P-5, P-15, P-16.5 | various |
| Login | `Paper withBorder`, `PasswordInput`, `Button` | 10.1 | P-17 | 008 |
| Settings | `Select` (searchable), `TextInput`, `TimeInput`, `Switch`, `Button`, `Loader` | 10.5 | P-16.1, P-18 | 009, 024, 025, 027 |
| QR code | `react-qr-code` | 160 px | P-16.1 | 024 |

Planned rows (phases A–D). "Tasks" holds the phase letter until the task files exist.

| Element | Component | Key props, notes | P-n | Tasks |
|---|---|---|---|---|
| Sidebar «План», «Статистика» | `NavLink` | 6.1 | P-19 | C1, E |
| Board Tag filter | `Select` | size xs, radius xl, searchable, clearable, leftSection tag; `?tag=` | P-12 | B |
| Tag chip, «+N», reason chip | custom `TagChip` (Card CSS Module), also used by the Day plan header and rows | 7.3, 10.7; «+N» with a `Tooltip` | P-23, P-25 | B, C2 |
| Importance and Recurrence icons | Lucide icon + `Tooltip` | 7.3 | P-23, P-27 | B, P |
| Pool icon | Lucide `Inbox` + `Tooltip` | Column header, mobile tab | P-3 | C1 |
| Column menu: Pool flag, Final kind | `Menu.CheckboxItem`; `Menu.RadioGroup` + `Menu.RadioItem` | 9.2 | P-3, P-6 | C1, E |
| «Перенести срок» | `Menu.Sub` (desktop); `Menu.Label` + items (touch) | 9.15 | P-7 | R |
| «Теги» (Task modal, Day rule, Cycle mapping) | `TagsInput` | `maxTags` 10 (Task) or 1 (Day rule, Cycle); `Pill` override 3.1 | P-23, P-24, P-29 | B, C1, D |
| «Важность», Tag default Importance, Statistics period | `SegmentedControl` | override 3.1; size xs `fullWidth` in dialogs and the Task modal, size sm on `/stats` | P-23, P-28 | B, E |
| «Несовместим с тегами» | `MultiSelect` | searchable; `Pill` override | P-23 | B |
| «План» picker | `Button` + `Popover` + `DatePicker` (`presets`, `minDate`); from the Card a `Modal` size auto | 8.6 | P-24 | C1 |
| «Повтор» picker | `Button` + `Popover` + `Radio.Group` + `Chip` (multiple) + `NumberInput` | 8.7 | P-27 | P |
| Weekday chips | `Chip.Group` multiple | 8.7, 9.18 | P-24, P-27 | C1, P |
| Day plan page | group header bars, list rows (`UnstyledButton` stretched Title), `Progress.Root`, `Button`, `ActionIcon`, `EmptyState` | 10.7 | P-24 | C1 |
| Plan draft and Conflicts blocks | group header bar (light variant fill) + rows | 10.7 | P-25, P-29 | C2, D |
| «Добавить из пула» | `Modal` md, `TextInput`, `Checkbox` rows inside `ScrollArea` | 9.16 | P-24 | C1 |
| «Правила дней», Day rule editor | `Modal` md, `Modal.Stack`, `TextInput`, `Popover` (delete), `Chip.Group`, `DatePickerInput` ×2 | 9.17, 9.18 | P-24 | C1 |
| Tag edit, Tag delete | `Modal` md; `modals.openConfirmModal` sm without a title | 9.19, 9.20 | P-23 | B |
| Settings «Теги» | list rows (stretched name `UnstyledButton`), `ActionIcon` | 10.5 | P-23 | B |
| Settings «Архив» | `Select` with description | 10.5 | P-13 | A |
| Settings Telegram additions | `Select` ×2; button grid of `Group`s with `ActionIcon`s; `Select` to add | 10.5 | P-26.1, P-26.3 | T |
| Settings «Цикл» | `Switch`, `NumberInput`, rows, `DatePickerInput` ×2, `TagsInput`, `Button` | 10.5, 9.21 | P-29 | D |
| Statistics charts | `BarChart` of `@mantine/charts` (`type="stacked"` for «Время по тегам»); custom legend | 10.8; lazy route | P-28 | E |
| Statistics blocks | `Paper`-like `div` with the Statistics block glass (section 2), `Switch` «По проектам», `SimpleGrid` cols 2 (1 on mobile) | 10.8 | P-28 | E |
| Archived save notification | `notifications.show` (red) | 8.9 | P-15 | A |

## 12. Not in product.md or seed.md

**Approved** on 2026-10-13 together with the specs: the rules of 12.1 are now in product.md and seed.md; the errata of 12.3 are fixed there, except those under "Open"; the strings of 12.2 are approved UI copy (product.md points here for them). Wherever the brief still says "pending" or "new", read "approved", except next to a phase mark: the rows and strings of phases A–D (12.1 from #16, 12.2 "Planned copy") are **pending** until the Owner reviews their frames.

### 12.1 Rules and values

| # | Topic | This brief | Gap in | Frames |
|---|---|---|---|---|
| 1 | Estimate set, no Time entries | Card and Agenda row «0 мин / 4 ч», default color; Task modal «Затрачено» «0 мин» | P-9 (no rule, no zero format) | 10, 20, 21, 39, 55 |
| 2 | Archive row without Time entries | «—» | P-13 | 60 |
| 3 | Muted on a Card | bell-off, Tooltip «Не напоминать» | P-6, P-9 (Card content) | 22, 39 |
| 4 | Overrun in an Agenda row | red, as on the Card (**decision**) | P-8 | 10 |
| 5 | Completed Card with an overrun | stays red under the 0.6 opacity; P-9 has no exception, P-6 greys only the chip (**decision**) | — | 22, 39 |
| 6 | Timesheet days without Time entries | hidden; the week total stays | P-9 | 70 |
| 7 | Timesheet day header | «Пн, 12 окт.» (the P-8 sub-header format) with the day total at the right | P-9 | 70 |
| 8 | Timesheet week label | «12–18 окт.»; «28 сент. – 4 окт.» across months; the year only when not the current year | P-9 | 70, 71 |
| 9 | Clearing the due filter | a click on the checked chip clears it and removes `due` from the URL | P-12 (one chip at a time, no way to clear; P-5 still says «Сбросьте фильтр») | 23 |
| 10 | Archive page title | «<Project> / Архив», the Project name a link | P-13 | 60, 61 |
| 11 | Entry points to Project edit, Archive and Project delete | Project ⋯ menu next to the Board title (9.5) | P-2, P-13, P-19 (no control opens them) | 33 and every Board frame |
| 12 | «Создана» date | seed `createdAt` = now − 240 h for every Task, shown «4 окт.» (earlier than every `completedAt` and Time entry) | seed.md (no `createdAt`) | 50–55 |
| 13 | Deleting an empty Column | no dialog | P-3 (dialog only when Tasks exist) | — |
| 14 | «Удалить» in the Card ⋯ menu | a second place to delete a Task, with the P-4 confirm | P-4, P-5 (P-5 lists the Card menu without it) | 29 |
| 15 | Final flag change on a Column without Tasks | applies at once, no dialog (**decision**: the P-6 dialog would read «0 задач …») | P-6 | — |
| 16 | (phase R) Agenda row ⋯ | always shown: «Перенести срок» applies to every Agenda row; only «Готово» hides without a Final column (9.4) | P-8 (the v1 decision hid the ⋯) | 11 |
| 17 | (phases B, P) Card meta row and Tags | Importance icon first, Recurrence icon before Muted; Tags on their own row; «+N» Tooltip lists the rest (7.3) | P-23, P-27 (no place given) | 20–22, 39 |
| 18 | (phase E) Final kind change | applies at once, no dialog; both kinds show the same header icon (7.2, 9.2) | P-6 | 28 |
| 19 | (phases C1, D) A Tag for a Day rule or the Cycle mapping | the Tag field creates a new Tag on Enter, as the Task modal input (9.18, 10.5); else a Tag that no Task has could not get a Day rule | P-23 (only the Task modal creates a Tag) | 18, 85 |
| 20 | (phase T) Telegram additions in Settings | shown only in the `linked` state (10.5) | P-18, P-26 | 80, 84 |
| 21 | (phase B) Tag delete confirm | no title: the P-23 string is the text (9.20) | P-23 | 83 |
| 22 | (phase C1) Day plan rows | columns Deadline chip, Slack, remaining work («без оценки»); a warning line under the Title; the old Plan date in «Не сделано раньше»; no row ⋯ menu (10.7) | P-24 | 14, 19 |
| 23 | (phase D) Conflicts block | at the top of the page on every date while a Conflict exists; «Перенести на …» hidden when no date suits (10.7) | P-29 | 19 |
| 24 | (phase C2) Plan draft Task too large for the day | listed without the primary bar, with the warning line and only «Убрать» (10.7) | P-25 | — |
| 25 | (phase E) Statistics | series order and colors by Spent time in the period; zero series left out; «По проектам»: 6 Projects in their dot colors, then «Другое», no «Без тегов»; a block without data shows a text; the page shows `EmptyState` without Time entries and completions (10.8) | P-28 | 72, 73 |
| 26 | (phase C1) «В план…» from the Card | a `Modal` titled «План» with the picker; a pick saves and closes (8.6) | P-24 | — |
| 27 | (phase P) «Повтор» picker | N starts at 1; «По дням недели» saves once a weekday is checked (8.7) | P-27 | 47 |
| 28 | (phase D) «Цикл» section | fields hidden while off; «Удалить все данные цикла» shown while data exists, on or off; dates newest first (10.5) | P-29 | 80, 85 |
| 29 | (phase C1) «Правила дней» | changes save at once, no footer; a rule is deleted through a confirm Popover (9.17) | P-24 | 18 |
| 30 | (phase B) Settings «Теги» | rows with details; no create button (10.5) | P-23 | 80 |

### 12.2 New copy

One row per string. The frames show it; `ru.ts` gets it only after approval.

| String | Where | Frames |
|---|---|---|
| «Проекты» | sidebar section label | every frame with the sidebar, 94 |
| «Проектов пока нет»; «Создать проект» | no-Projects state | 13 |
| «Не удалось загрузить доску»; «Повторить» | Board load error; «Повторить» also after «Не сохранено» | 26 |
| «Редактировать проект»; «Удалить проект» | Project ⋯ menu; «Редактировать проект» is also the edit title | 33 |
| «Новый проект» | Project modal title (create) | 40 |
| «Сохранить» | Project modal button (edit); link editor | — |
| «Отмена» | every dialog and confirm popover | 30, 31, 32, 40, 41, 57, 58, 59 |
| «Удалить проект?»; «Проект, его задачи, записи времени и вложения будут удалены навсегда.»; «Введите название проекта» | Project delete | 41 |
| «Синий», «Голубой», «Бирюзовый», «Зелёный», «Жёлтый», «Оранжевый», «Красный», «Фиолетовый» | color swatch tooltips and aria-labels (blue … grape) | 40 |
| «Открыть» | Card ⋯ menu (the word exists only as a Bot button) | 29 |
| «Удалить колонку?» | Column delete title | 30 |
| «Перенести 1 задачу в:» / «Перенести 2 задачи в:» / «Перенести 5 задач в:» | agreed forms of P-3 | 30 |
| «1 задача станет выполненной» / «2 задачи станут выполненными» / «5 задач станут выполненными» | agreed forms of P-6 | — |
| «1 задача перестанет быть выполненной» / «2 задачи перестанут быть выполненными» / «5 задач перестанут быть выполненными»; «, из них 1 вернётся из архива» / «, из них 2 вернутся из архива» / «, из них 5 вернутся из архива» (dropped when none) | agreed forms of P-6 | 31 |
| «Подтвердить» | Final flag confirm button | 31 |
| «Архивировать 1 задачу?» / «Архивировать 2 задачи?» / «Архивировать 5 задач?» | «Архивировать все» confirm title (P-13 gives none) | 32 |
| «Переместить в проект» | move dialog title | 58 |
| «Итого за неделю» | Timesheet week total | 70 |
| «Предыдущая неделя»; «Следующая неделя» | aria-labels of «‹» «›» | 70 |
| «Общие»; «Telegram» | Settings section titles | 80 |
| «Последняя копия»; «Версия» | Settings labels | 80 |
| «с»; «до» | quiet hours range | 80 |
| «Открыть в Telegram» | Telegram `pending` state button | 81 |
| «Укажите токен в переменной MICROJIRA_TELEGRAM_TOKEN и перезапустите сервер.» | «Бот не настроен» hint (P-16.1 asks for a hint, gives no text) | 81 |
| «Тема» | theme control tooltip and aria-label | every desktop frame |
| «Меню» | Burger aria-label | mobile frames |
| «Закрыть» | close buttons aria-label | 50–56 |
| «Изменить» | Time entry edit tooltip and aria-label | 50, 70 |
| «Удалить запись?» | Time entry delete popover | — |
| «Удалить вложение?» | Attachment delete popover | — |
| «Дата»; «Длительность»; «Заметка» | «Добавить время» field labels | 50, 51 |
| «24 КБ», «1,2 МБ» (size format: whole КБ below 1 МБ, one decimal with a comma from 1 МБ) | Attachment size in the panel (P-11 gives no format) | 50, 51 |
| «Жирный», «Курсив», «Зачёркнутый», «Код», «Заголовок 1», «Заголовок 2», «Заголовок 3», «Маркированный список», «Нумерованный список», «Чек-лист», «Цитата», «Блок кода», «Ссылка», «Вставить таблицу», «Вставить изображение», «Отменить», «Вернуть»; link editor «Адрес ссылки» | editor toolbar `labels` (Mantine's are English) | 50 |
| «Действия» | aria-label and Tooltip of every ⋯ ActionIcon: Card, Column, Project, Agenda row, Archive mobile row, Task modal (**pending**) | 11, 28, 29, 33 |
| «Вставить таблицу {c} × {r}» | editor `labels`: `tableInsertLabel(c, r)` (aria-label of each cell of the table-size grid) (**pending**). The link popover has no new-tab toggle (8.1, P-10), so it needs no toggle labels | — |
| «Не удалось переместить задачу» (**new**) | failed move notification (P-5, 7.5) | — |
| «Тестовое сообщение отправлено»; «Не удалось отправить тестовое сообщение» (**new**) | «Отправить тест» result notifications (P-16.1, 10.5) | — |
| «Проект с таким названием уже есть» (**new**) | Project modal «Название» error (P-2, 9.6) | — |
| «Колонка с таким названием уже есть» (**new**) | Column rename and ghost column input error (P-3, 7.2) | — |
| «нет» (**new**) | «Последняя копия: нет» before the first backup (10.5) | — |
| «Проверьте введённые данные» (`validation_failed`); «Требуется вход» (`unauthorized`); «Не найдено» (`not_found`); «Порядок изменился, повторите действие» (`anchor_not_found`); «Такое название уже есть» (`name_taken`, fallback where no context-specific string above applies); «Не больше 20 колонок» (`too_many_columns`); «Последнюю колонку нельзя удалить» (`last_column`); «В колонке есть задачи» (`column_not_empty`); «Колонка не финальная» (`column_not_final`); «Задача ещё не выполнена» (`task_not_completed`); «Не больше 100 вложений» (`too_many_attachments`); «Не удалось связаться с Telegram» (`telegram_error`); «Функция ещё не готова» (`not_implemented`); «Ошибка сервера» (`internal`) | error dictionary `errors.<code>` for A-7 codes that product.md leaves without text (task 006) | — |
| «Обязательное поле» (`required`); «Слишком длинное значение» (`too_long`); «Неверный формат» (`invalid_format`); «Недопустимое значение» (`out_of_range`); «Дата не может быть в будущем» (`in_future`); «Такое значение уже есть» (`duplicate`) | field error dictionary `errors.field.<code>` (task 006) | — |
| «Что-то пошло не так» | crash screen text above the «Обновить» button (task 031) | — |
| «➡️ Перенесено на завтра» | Bot line after «На завтра» for a date-only Deadline (P-16.4 gives the timed form only; task 026) | — |

Existing strings reused in a new place (**decision**, no approval needed): «Название» as the placeholder of quick add and of the ghost column; «Описание» as the editor placeholder; «Без срока» in an empty «Срок»; «Финальная колонка» as a dialog title; «Название», «Выполнена», «Затрачено» as Archive table headers; «Новая задача» as the aria-label of the mobile button; «Ничего не найдено» for an Archive search without a match; «Поиск» as the aria-label of the mobile search ActionIcon; «Удалить» as the aria-label of the icon-only trash buttons (Time entry, Attachment).

Planned copy (phases A–D). Every string below is approved: the Owner approved it by reviewing the frames of tasks 045–050 (the lines under the table), and none stays open. Strings that product.md defines (P-3 to P-29) are not repeated here, except the ones it marked pending, which the planning session did not word.

| String | Where | Frames |
|---|---|---|
| «Все теги»; «Фильтр по тегу» | (phase B) Board Tag filter placeholder; its aria-label (7.1) | 34 |
| «Добавить тег» | (phase B) Task modal «Теги» placeholder (8.8) | 45, 50 |
| «Не больше 10 тегов» | (phase B) «Теги» error at 10 Tags (8.8) | — |
| «Редактировать тег» | (phase B) Tag edit title (9.19) | 82 |
| «Важность по умолчанию» | (phase B) Tag edit field label; Settings Tag row details (9.19, 10.5) | 80, 82 |
| «Тег с таким названием уже есть» | (phase B) Tag name error (9.19) | — |
| «Важность по умолчанию: Высокая»; «Несовместим с тегами: спорт, тяжёлое» (pattern «<label>: <value>», parts joined with « · ») | (phase B) Settings Tag row details (10.5) | 80 |
| «Тегов пока нет» | (phase B) Settings «Теги» without Tags (10.5) | — |
| «Не запланирована» | (phase C1) Task modal «План» without a Plan date (8.1) | 46, 50 |
| «Предыдущий день»; «Следующий день» | (phase C1) Day plan «‹» «›» aria-labels (10.7) | 14 |
| «На этот день задач нет» | (phase C1) Day plan `EmptyState` (10.7) | 15 |
| «В пулах нет задач» | (phase C1) «Добавить из пула» without Tasks (9.16) | — |
| «Правил пока нет» | (phase C1) «Правила дней» without rules (9.17) | — |
| «Удалить правило?» | (phase C1) Day rule delete Popover (9.17) | — |
| «Новое правило дня» | (phase C1) Day rule editor title, new rule (9.18) | — |
| «Дни недели» | (phase C1) Day rule weekday field label (9.18) | 18 |
| «Начало»; «Конец»; «Без конца» | (phases C1, D) Day rule date fields and the «Конец» placeholder (9.18); Cycle date rows (10.5) | 18 |
| «с 16 окт.» | (phases C1, D) an open date range: Day rule details, Cycle date row (pattern: «с» + the day-month form of P-7, never «Сегодня», «Завтра» or «Вчера», 9.17) | — |
| «Предложенный план» | (phase C2) Plan draft block title (10.7) | 16 |
| «Нечего предложить» | (phase C2) Plan draft without candidates (10.7) | — |
| «До 6 кнопок, по две в ряд» | (phase T) «Кнопки в напоминаниях» description (10.5) | 80, 84 |
| «Добавить кнопку» | (phase T) «Кнопки в напоминаниях» add Select placeholder (10.5) | 80, 84 |
| «Без повтора» | (phase P) Task modal «Повтор» without a Recurrence; the first option of the picker (8.1, 8.7) | 47, 50 |
| «Число дней» | (phases P, D) the N field of «Через N дней после выполнения» (8.7); aria-label of the N field of the Cycle mapping (10.5) | 47 |
| «Задача с несколькими тегами учитывается целиком в каждом теге» | (phase E) Statistics note under «Время по тегам» (10.8) | 72 |
| «Нет данных за этот период» | (phase E) a Statistics block without data (10.8) | — |
| «Пока мало данных» | (phase E) Statistics `EmptyState` (10.8) | 73 |
| «12 окт.» (the Monday of the week); «Октябрь», «Декабрь 2025» (the year only when not the current one); «50 %», «88 %» | (phase E) Statistics axis and value formats (10.8) | 72 |
| «Даты цикла»; «Начало цикла» | (phase D) Cycle date list label; its add Button «+ Начало цикла» (10.5) | 85 |
| «Удалить все данные цикла?» | (phase D) Cycle data delete confirm title (9.21) | — |
| (phase M) «Агенты»; «ИИ-агент работает с проектами и задачами по запросу. Адрес для подключения: <адрес>/mcp» | Settings section title and description (10.5, P-30) | 80 |
| (phase M) «Создан 4 окт.»; «Использован сегодня, 10:42»; «Не использовался»; «Отозвать»; «Токенов пока нет» | Agent token row, trash aria-label, empty list (10.5) | 80 |
| (phase M) «Создать токен»; «Можно создать до 20 токенов»; «Можно создать не больше 20 токенов» | Button, its hint at 20, the error `too_many_agent_tokens` (10.5, 9.22) | 80, 86 |
| (phase M) «Новый токен»; «Например, Claude Code» | create dialog title, name placeholder (9.22) | 86 |
| (phase M) «Токен создан»; «Скопируйте токен сейчас: потом его не будет видно.»; «Токен»; «Команда для Claude Code»; «Скопировать»; «Готово» | created dialog (9.23) | 87 |
| (phase M) «Отозвать токен «Codex»?»; «Агент с этим токеном потеряет доступ.»; «Отозвать» | revoke confirm (9.24) | 88 |

Approved by the Owner on 2026-11-15 (task 080): the phase M Settings section «Агенты» with «ИИ-агент работает с проектами и задачами по запросу. Адрес для подключения: <адрес>/mcp», the rows «Создан 4 окт.», «Создан 12 окт.», «Использован сегодня, 10:42», «Не использовался», the trash aria-label «Отозвать», «Токенов пока нет», «Создать токен», «Можно создать до 20 токенов» and the error «Можно создать не больше 20 токенов»; the create dialog «Новый токен» with «Например, Claude Code» and the value «Cursor»; the created dialog «Токен создан», «Скопируйте токен сейчас: потом его не будет видно.», «Токен», «Команда для Claude Code», «Скопировать», «Готово», the value `mj_MOCKtokenMOCKtokenMOCKtokenMOCKtokenMOCKtok` and the command `claude mcp add --transport http microjira http://192.168.1.10:8080/mcp --header "Authorization: Bearer mj_MOCKtokenMOCKtokenMOCKtokenMOCKtokenMOCKtok"`; the revoke dialog «Отозвать токен «Codex»?», «Агент с этим токеном потеряет доступ.» and «Отозвать» (frames 80, 86, 87, 88, all registered variants).

Approved by the Owner on 2026-10-23 (planning session, Q37), so no longer pending: the Bot result lines and «Задача уже в последней колонке» (P-16.4), «✅ План принят» (P-16.4), «Сначала создайте проект в microjira» (P-26.1), «На сегодня ничего нет» (P-26.2), the count part «настройках цикла» (P-23) and the Cycle delete text «Данные цикла будут удалены навсегда. Ежедневные резервные копии хранят их до 7 дней, скачанные архивы — до их удаления.» (9.21). Worded by the Owner on 2026-10-24 (open decision F-8): «Черновик плана уже устарел» (P-16.4).

Approved by the Owner on 2026-10-25 (task 045 part A): the Settings section «Архив» of 10.5 (phase A, P-13): its place after «Уведомления», «Архивировать выполненные задачи» as a 200 px `Select` with «Никогда», «Через 3 дня», «Через 7 дней», «Через 14 дней», «Через 30 дней», the value «Через 7 дней», the description «Выполненная задача уходит в архив, если её не меняли столько дней. Проверка — в полночь.» under the input, 400 px wide (frame 80); the save on a Task archived meanwhile of 8.9 (phase A, P-15): the red notification «Задача ушла в архив. Изменения не сохранены.» with triangle-alert over the Archived view of 55 (frame 48).

Approved by the Owner on 2026-10-25 (task 045 part B): «Перенести срок» of 9.15 (phase R, P-7) with calendar-chevrons-right: in the Card ⋯ menu right after «Открыть», a desktop `Menu.Sub` of 180 px with «На завтра», «На понедельник», «Через неделю» (frames 29, 35), on a touch layout a `Menu.Label` with the three items inline above «Переместить» (frame 29 mobile); in the Agenda row ⋯ menu after «Готово» (frame 11), and the rule 12.1 #16: from phase R every Agenda row has the ⋯, only «Готово» needs a Final column (9.4).

Approved by the Owner on 2026-10-25 (task 046 part A): the Card Tag row of 7.3 (phase B, P-23): pill chips 18 px, radius 9, 11/16 dimmed on `--mj-chip-bg`, at most 3 in name order, then «+N» with a Tooltip of the other names, comma-separated, 4 px under the meta row or 6 px under the Title (frames 20, 21, 22, 34, 39); the Importance icon chevrons-up 12 in text color first in the meta row, Tooltip and aria-label «Высокая важность» (§5, 7.3; frames 20, 21, 39); the Board Tag filter of 7.1 and 7.6 (phase B, P-12): a 160 px pill `Select` with tag 14, «Все теги», aria-label «Фильтр по тегу», searchable and clearable, 16 px after the due chips, the value in `?tag=<id>`, combinable with a due chip, «3 из 4» counts and the drag & drop hint while a Tag is chosen (frames 20, 21, 22, 34).

Approved by the Owner on 2026-10-25 (task 046 part B): the Task modal rows «Важность» and «Теги» of 8.1 and 8.8 (phase B, P-23) between «Срок» and «Не напоминать»: the label «Важность» on its own 24 px line, a full-width `SegmentedControl` xs «По тегам», «Низкая», «Обычная», «Высокая»; «Теги» 8 px under it, a `TagsInput` with Tag pills, suggestions in name order, «Добавить тег» while empty, the errors «Слишком длинное значение» and «Не больше 10 тегов» (frames 45, 50); the `SegmentedControl` and `Pill` overrides of 3.1; the Settings section «Теги» of 10.5 after «Уведомления» and before «Архив»: 40 px rows, name 160 px, details «<label>: <value>» joined with « · », trash on hover (touch: always), «Тегов пока нет» (frame 80); the Tag edit dialog 9.19 «Редактировать тег» with «Название», «Важность по умолчанию» («Нет», «Низкая», «Обычная», «Высокая»), «Несовместим с тегами» (`MultiSelect`, chevron-down), «Тег с таким названием уже есть» (frame 82); the Tag delete confirm 9.20 without a title, «Тег используется в 6 задачах и 1 правиле дня. Удалить?» (frame 83). The 0 px gap between «Колонка» and «Срок» (v1) is task 068.

Approved by the Owner on 2026-10-26 (task 047 part A): the sidebar item «План» of 6.1 (phase C1, P-19) with calendar-days after «Сроки», no Badge, on every frame with the sidebar or the mobile Drawer (frames 10, 14, 21, 80, 94 and the others); the Day plan page of 10.7 (phase C1, P-24): the toolbar «‹» «Сегодня» «›» with the aria-labels «Предыдущий день», «Следующий день», «Предложить план» (phase C2, drawn) and «Правила дней»; the day header with the date's Tag chips and «3 ч 30 мин из 4 ч» over the capacity bar; the group titles as the P-24 strings in one text («Не сделано раньше (1)», «План (4)»); the rows of 12.1 #22: Project · Title with the Importance icon · Deadline chip · «Запас N д» · remaining work or «без оценки», the dimmed Completed row with circle-check, the «Не сделано раньше» row with the old Plan date, «На сегодня» and «Убрать из плана»; the mobile two-line rows (frame 14 D/L, D/D, M/L, M/D); `EmptyState` calendar-days «На этот день задач нет» with «Добавить из пула» (frame 15); the dialog 9.16 «Добавить из пула» with «Поиск», rows Checkbox · Title · dot + «Дом · Сделать» · chip, «В пулах нет задач», «Добавить» (frame 17); the dialog 9.17 «Правила дней» without a footer (12.1 #29), «Время на задачи в день», rows with the details «Пн, Вт, Ср, Чт, Пт», «Сб, Вс · 2 ч», «16–18 окт.», pencil and trash, «Правил пока нет», «Удалить правило?», «+ Правило дня»; the editor 9.18 «Правило дня» / «Новое правило дня» as a second centered Modal over 9.17 with «Тег», «Дни недели», «Начало», «Конец», «Без конца», «Своё время на задачи» (frame 18).

Approved by the Owner on 2026-10-26 (task 047 part B): the Pool icon of 7.2 and 7.6 (phase C1, P-3): inbox 14, dimmed, in the place of the Final icon, Tooltip «Задачи из этой колонки предлагаются для плана», on «Бэклог» of «Работа» and «Сделать» of «Дом», in the mobile tab «Сделать 4» too (frames 20, 21); the Column ⋯ item «Пул для плана» of 9.2, a `Menu.CheckboxItem` under «Финальная колонка», disabled on a Final column (frame 28), checked on the Pool column, whose «Финальная колонка» is disabled (frame 36); the Card ⋯ item «В план…» of 9.3 with calendar-plus, after «Перенести срок» and before «Переместить» (frame 29 D/L, M/L), which opens the picker of 8.6 in a centered `Modal` titled «План» (12.1 #26); the Task modal row «План» of 8.1 after «Срок», a Button with calendar-days and «Не запланирована» (frame 50 D/L, D/D, M/L, M/D); the «План» popover of 8.6 with the presets «Сегодня», «Завтра», «Понедельник», «Убрать», «Октябрь 2026», the days before today disabled, no day selected (frame 46). The 0 px gap between «Срок» and «План» is task 068.

Approved by the Owner on 2026-10-26 (task 048 part A): the Telegram additions of 10.5 (phase T, P-26.1, P-26.3), only in the `linked` state (12.1 #20), 16 px under the actions: «Задачи из Telegram» with the Selects «Проект» and «Колонка», 196 px each, 8 px apart, «Дом» · «Сделать»; «Кнопки в напоминаниях» with the description «До 6 кнопок, по две в ряд», the sub-labels «До срока» and «Срок наступил» (12/18 500 dimmed), a 2-column grid of 480 px (changed from 400) with 8 px gaps of bot button items (36 px, the default Button look, label 12/18, ActionIcons sm with arrow-left «Сдвинуть влево», arrow-right «Сдвинуть вправо», x «Убрать», 14 dimmed; a disabled arrow in the stock Mantine style), «Добавить кнопку» as a 196 px `Select` 8 px under the grid, hidden at 6; on mobile the Selects stack and the grid has one item per row, full width (frame 80 D/L, D/D, M/L, M/D); the frame 84 data with three «До срока» buttons and six «Срок наступил» buttons (frame 84).

Approved by the Owner on 2026-10-26 (task 048 part B): the Card Recurrence icon of 7.3 (phase P, P-27): repeat 12, dimmed, icon only, Tooltip and aria-label «Повтор», between Spent time / Estimate and Muted, only on a Task with a Recurrence, on «Оплатить коммунальные услуги» (frames 21 D/L, M/L, M/D, 39 D/L, D/D); the Task modal row «Повтор» of 8.1 after «Срок» and before «План», a Button like «Срок» with repeat 16 and the rule label, «Без повтора» without a Recurrence (frame 50 D/L, D/D, M/L, M/D); the «Повтор» popover of 8.7, 288 px, bottom-end, padding 12: a vertical `Radio.Group` 10 px apart with «Без повтора», «Каждый день», «По дням недели», «Каждый месяц», «Через N дней после выполнения» with the current N in its one/few/many form («Через 1 день после выполнения» by default), the weekday Chips and the N field «Число дней» (an aria-label) 8 px under their option while it is checked, and the rules 12.1 #27 (frame 47 with «Каждый месяц» checked).

Approved by the Owner on 2026-10-26 (task 049 part A): the Plan draft block of 10.7 (phase C2, P-25) between Conflicts and «Не сделано раньше»: the 32 px header bar on `--mantine-color-blue-light` with sparkles 14 primary and «Предложенный план», Button «Принять всё» (compact-sm, filled, check-check 14) at the right; rows in draft order Project · Title with the Importance icon · Deadline chip · reason chip · remaining work, «Принять» (compact-sm, default) and «Убрать» (compact-sm, subtle); the 2 px primary bar inside the left edge of a placed row; the reason chip in the Tag chip shape on `--mantine-color-blue-light`, 11/16 500 in text color, «Не сделано 13 окт.», «Запас 2 д», «Тег дня: работа», and «Просрочена» / «Не успеть к сроку» in `--mj-overdue` on the same fill (README §3 26); «План (0)» with «Добавить из пула» while the draft shows (frame 16); the rule 12.1 #24 and «Нечего предложить» as 10.7 words them.

Approved by the Owner on 2026-10-26 (task 049 part B): the sidebar item «Статистика» of 6.1 (phase E, P-19) with chart-column after «Журнал времени», no Badge, on every frame with the sidebar or the mobile Drawer (frames 10, 21, 72, 80, 94 and the others); the chart variables `--mj-chart-1` … `-6`, `--mj-chart-other`, `--mj-chart-none` of 3.2; the Statistics page of 10.8 (phase E, P-28): `SegmentedControl` sm «4 недели», «8 недель», «12 недель»; the Statistics block glass of section 2 with the h3 title row; «Время по тегам» with `Switch` sm «По проектам» at the right, the note «Задача с несколькими тегами учитывается целиком в каждом теге», a stacked `BarChart` (220 px; mobile 200) with bars at most 24 px, the top segment radius 4, segments 2 px apart, horizontal solid 1 px `--mj-border` grid lines, ticks 11 dimmed, the x ticks «24 авг.» … «12 окт.» and the y ticks «0 мин», «4 ч» … «16 ч» (README §3 27), the legend of 10 px squares with names and totals; «Выполнено за неделю» (0–4), «Выполнено после срока» (0 %, 50 %, 100 %; tooltip «0 из 3»), «Точность оценок» with the month ticks «Август», «Сентябрь», «Октябрь» and «2 задачи» under them, «88 %» (180 px; mobile 160); the tooltip on the chart tooltip glass with the Timesheet week label (frame 72 D/L, D/D, M/L, a full-page capture); `EmptyState` chart-column «Пока мало данных» and the rule 12.1 #25 (frame 73); «Нет данных за этот период» and «По проектам» as 10.8 words them; the Column ⋯ kind items of 9.2 (phase E, P-6), a `Menu.RadioGroup` «Выполнено», «Отменено» right under «Финальная колонка» on a Final column, and the rule 12.1 #18 (frame 28).

Approved by the Owner on 2026-10-26 (task 050): the Conflicts block of 10.7 (phase D, P-29) at the top of the Day plan on every date while a Conflict exists (12.1 #23): the 32 px header bar on `--mantine-color-orange-light` with triangle-alert 14 and «Конфликты (2)» in `--mantine-color-orange-text`; rows Project · Title with the warning line · Plan date (96 px, P-7) · «Перенести на 19 окт.» (compact-sm, default; the P-7 date in lower case, hidden when no date suits), «Вернуть в пул» and «Отменить» (compact-sm, subtle; «Отменить» hidden without a cancellation column); the predicted Cycle Tag chip «≈ нет сил» after the date's Tags in the day header (frame 19); the Settings section «Цикл» of 10.5 after «Архив»: `Switch` «Учитывать цикл», off with no data (frame 80 D/L, D/D, M/L, M/D); on: «Обычная длина цикла» and «Обычная длительность» (`NumberInput` 120 px, «д»), «Даты цикла» newest first with the dates as the Timesheet week label, «+ Начало цикла», «Дни менструации → тег …» (`TagsInput` 200 px), «За N дней до начала → тег …» with «Число дней» (80 px) and a `TagsInput` (200 px), «Удалить все данные цикла» (default, red text, trash) while Cycle data exists (12.1 #28) (frame 85); the 9.21 title «Удалить все данные цикла?». With this line no planned string or value of phases A–D stays pending.

Existing strings reused in a new place (phases A–D, **decision**): «Высокая важность» as the Tooltip and aria-label of the Card Importance icon; the P-24 day unit «д» («Запас 3 д») as the rightSection of «Обычная длина цикла» and «Обычная длительность»; «Повтор» as the Tooltip of the Card `repeat` icon; «План» as the title of the Card «В план…» picker; «Добавить из пула» and «Правила дней» as dialog titles; «Правило дня» as the title of an existing Day rule and, with plus, as the add Button; «Тег», «Название», «Проект», «Колонка» as field labels and aria-labels; «Нет» for no default Importance; «Поиск» and «Ничего не найдено» in «Добавить из пула»; «Изменить», «Удалить», «Отмена», «Сохранить», «Создать», «Добавить»; «Сдвинуть влево», «Сдвинуть вправо», «Убрать» as aria-labels in «Кнопки в напоминаниях»; «Слишком длинное значение» for a Tag name over 40 characters; the Timesheet week label («5–11 окт.»), the count pattern «0 из 3» (P-3) and the «2 задачи» forms (P-20) in Statistics; the P-15 string «Задача ушла в архив. Изменения не сохранены.» for the error `task_archived`. The other error codes of phases A–D get their dictionary texts with their API change.

### 12.3 Errata found while writing this brief

Fix them in the owning file (this brief already uses the corrected values):

- product.md P-8: the sub-header example «Пн, 20 окт.» has the wrong weekday for 2026 (20 Oct 2026 is a Tuesday). Frames use «Пн, 19 окт.» (seed D+5).
- product.md P-8: «Готово» cites "P-13 rule for which Column"; the rule is P-16.4 (leftmost Final column, at the end).
- product.md P-6: "a Completed Card is muted" collides with the glossary term **Muted**; "dimmed" is meant.
- architecture.md A-14.10: "Icons: `lucide-react` only" does not say that icons drawn inside Mantine components stay as shipped, and "Font: Inter" does not name the CSS family `'Inter Variable'` or `headings.fontFamily`. Sections 3.1 and 5 of this brief state both.

Open (found after the approval; not yet fixed in architecture.md):

- A-14.7: register TaskList as `getTaskListExtension(TaskList)` from @mantine/tiptap; a plain `TaskList` lacks Mantine's checklist class and renders bullets and native checkboxes.
- A-14.8: the `KeyboardSensor` needs `keyboardCodes: { start: ['Space'], cancel: ['Escape'], end: ['Space', 'Tab'] }`, and each drag source is its own activator node (section 2). The default codes start a drag on Enter and call `preventDefault`, so Enter neither opens a Card nor follows a sidebar link.
- A-15: capture only the variants in the README Files column (section 13 limits dark variants to the Board, the Task modal and Settings, R14); skip design-only rows and the planned rows (State starts with `(phase X)`) of a phase the product does not have yet.

Open (planning session 2026-10-23, phases A–D):

- A-2 pins `@mantine/charts` 9.7.2 and `recharts` 3.10.1 (the Owner, 2026-10-26, task 049 part B; section 11).
- product.md P-23 lets only the Task modal input create a Tag; 9.18 and 10.5 also create one in a Day rule and in the Cycle mapping (12.1 #19). Once the Owner approves, P-23 should say so.
- Section 13 also gives dark variants to frames 14 and 72 (planning decision Q31), beyond the R14 rule that A-15 cites.
- (phase A) Auto-archive runs in its own background loop (the A-6 pattern), never inside the Reminders Tick, as one idempotent statement that also sets `version + 1` and `updated_at` (P-13). architecture.md does not say so yet.

## 13. Frame manifest

- IDs `NN-screen-state` are frozen: task files, `docs/design/README.md` and the screenshot spec (A-15) cite them.
- Variants: `D/L` = desktop 1440×900 light, `D/D` = desktop dark, `M/L` = mobile 390×844 light, `M/D` = mobile dark. Dark variants exist only for the Board, the Task modal and Settings (R14 decision), and (planning decision Q31, 2026-10-23) for the Day plan (14) and Statistics (72).
- Data: seed names (section 7.7, 8.5, 10), `now` = Wed 2026-10-14 11:00 Europe/Moscow. `<Работа>` in a route = that Project's id.
- "How to reach" works on a freshly seeded Instance unless the row says otherwise; "design-only" rows are not part of the screenshot spec. In the mockup app a design-only row is a registry entry with its own `element` (a sheet component rendered with the product providers) instead of a route, and the state of each item is in the sheet's code.
- The theme control shows «Авто» (sun-moon) on every frame; a dark variant is «Авто» with the OS in dark mode (Playwright `colorScheme: 'dark'`).
- (phases A–D) A phase letter in Tasks marks a planned frame or a planned change; the phase task file does not exist yet. Its data is the seed.md "Planning data", which the seed command writes once that phase is built; until then "How to reach" holds only for the v1 part of a changed row. Every frame with the sidebar also gets «План» (C1) and «Статистика» (E), 6.1. (phases C1, C2, E) Day rule weekdays and ISO weeks follow the real calendar (A-15: the server clock is real), so rows 14, 15, 16 and 72 match the values of 10.7 and 10.8 only when the run's local date is a Wednesday (seed.md, Expected derived values); on other days only the layout holds.
- (phase M) Agent access (P-30, ADR 0009): frame 80 gains «Агенты», and 86–88 are new. The design task 080 draws them as planned overrides (section 14), in one Part, after the order of phases A–D.
- (phases A–D) Mockup order (ADR 0008): the new and changed frames in phase order A → R → B → C1 → T → P → C2 → E → D, with an Owner review after each Part (section 14). A shared part (the sidebar items «План» and «Статистика»; the Card Tag row, Importance and Recurrence icons; the Pool icon in the Column header and the mobile tab; the Task modal rows «Повтор», «План», «Важность», «Теги»; the reason chip; the light variant group header bars; the Day plan rows; the bot button item; the Statistics block with its chart, legend and tooltip; the chart variables) is built in the task whose phase first shows it, in the planned override of the product module that owns it; Mantine inputs (`SegmentedControl`, `TagsInput`, `MultiSelect`, `NumberInput`, `Radio`, `Chip`) are used stock. Tasks 045–050 (`docs/tasks/README.md`) did this work in this order; the order is done (task 050, 2026-10-26).

| ID | Route + query | State, how to reach | Variants | Shows | P-n | Tasks |
|---|---|---|---|---|---|---|
| 01-login-default | `/login` | logged out | D/L, M/L | 10.1 panel | P-17 | 008 |
| 02-login-error | `/login` | a wrong password | D/L | error «Неверный пароль» | P-17 | 008 |
| 03-login-throttled | `/login` | 6th wrong password within 15 min (429). The throttle then blocks logins from 127.0.0.1 for up to 15 min (A-8): log in before 02 and reuse that session (Playwright `storageState`) for every logged-in row | D/L | error «Слишком много попыток. Повторите через 12 мин.» | P-17 | 008 |
| 10-agenda-default | `/` | seed | D/L, M/L | 10.2 table; sidebar badges «Сроки» 3, each Project 1 | P-8, P-19 | 023 |
| 11-agenda-row-menu | `/` | ⋯ of «Купить краску» open | D/L | the «Купить краску» row in hover state; menu «Готово»; (phase R) and «Перенести срок» with its chevron, sub-menu closed (9.4) | P-8; P-7 | 023, R |
| 12-agenda-empty | `/` | seed, then «Готово» on every Agenda row; this changes data, so it runs on its own freshly seeded Instance | D/L | `EmptyState` «Ближайших сроков нет»; no badges | P-8 | 023 |
| 13-agenda-no-projects | `/` | fresh Instance, no seed | D/L | `EmptyState` «Проектов пока нет» + «Создать проект»; sidebar without Projects; «Новая задача» disabled | P-2, P-8 | 010, 023 |
| 14-plan-today | `/plan` | seed (values only on a Wednesday) | D/L, D/D, M/L, M/D | 10.7 Day plan data: toolbar «‹ Сегодня ›», «Предложить план», «Правила дней»; day header «работа», «3 ч 30 мин из 4 ч»; «Не сделано раньше (1)» with «На сегодня», «Убрать из плана»; «План (4)» with Slack, «без оценки» and the dimmed Completed «Заменить лампочку в коридоре»; «Добавить из пула»; sidebar «План» active | P-24, P-25 | C1, C2 |
| 15-plan-empty | `/plan` | seed, then «›» clicked once (values only on a Wednesday) | D/L | label «Завтра»; day header «работа», «0 мин из 4 ч», empty track; `EmptyState` «На этот день задач нет» + «Добавить из пула» | P-24 | C1 |
| 16-plan-draft | `/plan` | seed, «›» clicked once, then «Предложить план»; the draft is stored, so this runs on its own freshly seeded Instance (values only on a Wednesday) | D/L | 10.7 Plan draft data: «Предложенный план» with five Tasks and their reason chips, «Принять всё», «Принять», «Убрать»; «План (0)» with «Добавить из пула» | P-25 | C2 |
| 17-plan-add-pool | `/plan` | seed, «Добавить из пула» clicked, then «Разобрать балкон» and «Настроить резервное копирование ноутбука» checked | D/L | 9.16 with five rows, two checked; «Добавить» enabled | P-24 | C1 |
| 18-plan-day-rules | `/plan` | seed, «Правила дней» clicked, then the pencil of «выходной» | D/L | 9.17 with «4 ч» and three rules under 9.18: «Правило дня», pill «выходной», «Сб», «Вс» checked, no dates, «2 ч» | P-24 | C1 |
| 19-plan-conflicts | design-only (`/plan`, today) | — | D/L | 10.7 Conflicts data: day header «работа», «≈ нет сил», «4 ч из 4 ч»; «Конфликты (2)» with «Перенести на 19 окт.», «Перенести на 18 окт.», «Вернуть в пул», one «Отменить»; «План (5)» with the warning line «План позже срока» | P-24, P-29 | D |
| 20-board-work | `/projects/<Работа>` | seed | D/L, D/D | 7.7 «Работа» at scroll position 0: four full Columns, «Готово» cut at the right edge, horizontal scrollbar, 3-line clamp; title «Работа» + ⋯; search; «Новая задача»; (phases B, C1) the 7.7 planned additions: «работа» Tag rows, two Importance icons, the Pool icon on «Бэклог»; the Tag filter «Все теги» in the toolbar | P-3 to P-7, P-9, P-12; P-23 | 012, 014, 018, 020, B, C1 |
| 21-board-home | `/projects/<Дом>` | seed | D/L, M/L, M/D | 7.7 «Дом» with the ghost «+ Колонка»; mobile: tabs «Сделать 4», «В работе 1», «Готово 1» (check), «+ Колонка», «Сделать» shown; (phases B, C1, P) the 7.7 planned additions: Tag rows, the Importance icon on «Записаться к стоматологу», repeat on «Оплатить коммунальные услуги», the Pool icon on «Сделать» (also in the mobile tab «Сделать 4»); the Tag filter after the chips | P-3, P-19; P-23, P-27 | 012, 014, 030, B, C1, P |
| 22-board-renovation | `/projects/<Ремонт>` | seed | D/L | 7.7 «Ремонт»: Muted «Купить краску», 3 Attachments, Completed «Демонтаж старой плитки» with red overrun; ghost column cut at the right edge (48 px visible), horizontal scrollbar; (phase B) Tag rows on «Покрасить стены в спальне» and «Демонтаж старой плитки»; no Pool column | P-6, P-9; P-23 | 014, 018, B |
| 23-board-filter-overdue | `/projects/<Дом>?due=overdue` | chip «Просрочено» clicked | D/L | chip checked; hint «Сбросьте фильтр, чтобы перетаскивать задачи»; «Сделать» «1 из 4» with «Оплатить коммунальные услуги»; «В работе» «0 из 1»; «Готово» «0 из 1» | P-5, P-12 | 020 |
| 24-board-search-empty | `/projects/<Дом>?q=пылесос` | search without a match | D/L | search field «пылесос»; hint; `EmptyState` «Ничего не найдено» | P-12 | 020 |
| 25-board-loading | `/projects/<Работа>` | `getBoard` delayed (Playwright route) | D/L | 7.5 skeleton | — | 012 |
| 26-board-error | `/projects/<Работа>` | `getBoard` answers 500 (Playwright route) | D/L | «Не удалось загрузить доску», «Повторить» | — | 012 |
| 27-board-quick-add | `/projects/<Дом>` | «+ Добавить задачу» of «Сделать» clicked | D/L | focused input with placeholder «Название» under «Разобрать балкон» | P-4 | 014 |
| 28-board-column-menu | `/projects/<Дом>` | ⋯ of «Готово» | D/L | 9.2: «Переименовать», «Финальная колонка» checked, «Сдвинуть влево», «Сдвинуть вправо» disabled, «Архивировать все», «Удалить»; (phases E, C1) «Выполнено» checked and «Отменено» under «Финальная колонка», «Пул для плана» disabled | P-3, P-13; P-6 | 012, 021, C1, E |
| 29-board-card-menu | `/projects/<Работа>` | ⋯ of «Написать ТЗ на лендинг», «Переместить» hovered | D/L, M/L | 9.3; desktop sub-menu of six Columns with «Сделать» disabled; «Выше» on, «Ниже» disabled; no «В архив»; mobile: tab «Сделать 2» tapped first and selected, ⋯ of «Написать ТЗ на лендинг» open, inline list «Бэклог», «Сделать» (disabled), «В работе», «На проверке», «Готово», «Отменено»; (phases R, C1) «Перенести срок» with its chevron (mobile: label and three inline items) and «В план…» after «Открыть» | P-5, P-14; P-7, P-24 | 014, 030, R, C1 |
| 30-board-column-delete | `/projects/<Дом>` | «Удалить» on «Сделать» | D/L | 9.11: «Удалить колонку?», «Перенести 4 задачи в:», Select «В работе», «Отмена», «Удалить» | P-3 | 012 |
| 31-board-final-confirm | `/projects/<Дом>` | «Финальная колонка» unchecked on «Готово» | D/L | 9.10: «2 задачи перестанут быть выполненными, из них 1 вернётся из архива», «Отмена», «Подтвердить» | P-6 | 012 |
| 32-board-archive-all | `/projects/<Дом>` | «Архивировать все» on «Готово» | D/L | 9.13: «Архивировать 1 задачу?», «Отмена», «В архив» | P-13 | 021 |
| 33-board-project-menu | `/projects/<Дом>` | Project ⋯ in the header | D/L | 9.5: «Редактировать проект», «Архив», «Удалить проект» | P-2, P-13 | 010 |
| 34-board-tag-filter | `/projects/<Дом>?tag=<дом>` | Tag «дом» chosen in the Tag filter | D/L | Tag filter «дом» with its clear button; hint «Сбросьте фильтр, чтобы перетаскивать задачи»; «Сделать» «3 из 4» without «Записаться к стоматологу»; «В работе» «1 из 1»; «Готово» «1 из 1» | P-12, P-23 | B |
| 35-card-postpone | `/projects/<Дом>` | ⋯ of «Оплатить коммунальные услуги», «Перенести срок» hovered | D/L | 9.3 with «Перенести срок» and its sub-menu «На завтра», «На понедельник», «Через неделю» (9.15) | P-5, P-7 | R |
| 36-column-menu-pool | `/projects/<Дом>` | ⋯ of «Сделать» | D/L | 9.2: «Переименовать», «Финальная колонка» disabled, «Пул для плана» checked, «Сдвинуть влево» disabled, «Сдвинуть вправо», «Удалить»; the inbox icon in the «Сделать» header | P-3 | C1 |
| 39-card-states | design-only sheet | — | D/L, D/D | Cards on a Column background (7.3): no meta («Записаться к стоматологу»); Overdue («Оплатить коммунальные услуги»); Due today with full meta («Починить кран на кухне»); checklist («Купить продукты на неделю»); zero Spent time («Разобрать балкон»); Muted («Купить краску»); overrun («Обновить презентацию для клиента»); Completed («Заменить лампочку в коридоре»); Completed + overrun («Демонтаж старой плитки»); Completed without meta («Перейти на новую CRM»); 3-line clamp («Разобрать входящую почту…»); hover with ⋯ and keyboard focus (both «Написать ТЗ на лендинг»); drag: placeholder of «Созвон с подрядчиком», its moving copy 16 px right of and below it. Frame 1440×900, body background, 16 px padding; four Column-background panels (300 px, radius 8, padding 6, no header) 12 px apart, four Cards per panel in the listed order (the fourth panel: focus and drag); no captions (the state goes only into Pencil layer names). (phases B, P) Every Card shows its 7.7 planned additions: the Tag rows, the Importance icon («Обновить презентацию для клиента»), repeat («Оплатить коммунальные услуги»). The no-meta Card becomes «Заказать доставку мебели» (no Tags), because «Записаться к стоматологу» now has the Importance icon and a Tag. «Разобрать балкон» is drawn with two design-only Tags more («дача», «спорт»), so it shows «выходной», «дача», «дом», «+2» | P-6, P-7, P-9; P-23, P-27 | 014, B, P |
| 40-project-new | `/` | «+ Проект» clicked | D/L | 9.6: «Новый проект», empty fields, blue selected, «Отмена», «Создать» | P-2 | 010 |
| 41-project-delete | `/projects/<Ремонт>` | Project ⋯ → «Удалить проект» | D/L | 9.7 with an empty field, «Удалить» disabled | P-2 | 010 |
| 45-task-tags | `/projects/<Работа>?task=<Написать ТЗ на лендинг>` | Card clicked, «Теги» input clicked, «д» typed | D/L | 8.8: pill «работа», typed «д», suggestions «выходной», «дача», «дом», «здоровье» | P-23 | B |
| 46-task-plan-picker | as 45 | «План» clicked | D/L | 8.6: presets «Сегодня», «Завтра», «Понедельник», «Убрать»; «Октябрь 2026», days before 14 Oct disabled, no day selected | P-24 | C1 |
| 47-task-recurrence | `/projects/<Дом>?task=<Оплатить коммунальные услуги>` | Card clicked, «Повтор» clicked | D/L | 8.7: «Каждый месяц» checked; the row reads «Каждый месяц» | P-27 | P |
| 48-task-auto-archived | `/projects/<Дом>?task=<Заменить лампочку в коридоре>` | Card clicked; in a second tab Card ⋯ → «В архив»; then the Title edited here and saved with Enter. This changes data, so it runs on its own freshly seeded Instance | D/L | 8.9: red notification «Задача ушла в архив. Изменения не сохранены.»; the Archived view with «Задача в архиве», «Восстановить», «Удалить» | P-13, P-15 | A |
| 50-task-modal | `/projects/<Работа>?task=<Написать ТЗ на лендинг>` | Card clicked | D/L, D/D, M/L, M/D | 8.5 row 1; (phases P, C1, B) the planned rows of 8.5: «Без повтора», «Не запланирована», «По тегам», «работа» | P-9 to P-11, P-15; P-23, P-24, P-27 | 015, 016, 017, 018, B, C1, P |
| 51-task-modal-checklist | `/projects/<Дом>?task=<Починить кран на кухне>` | Card clicked | D/L | 8.5 row 2 | P-10, P-15 | 016 |
| 52-task-deadline-picker | as 51 | «Срок» clicked | D/L | 8.2: 14 Oct selected, «Указать время» on, «18:00» | P-7 | 015 |
| 53-task-overrun | `/projects/<Работа>?task=<Обновить презентацию для клиента>` | Card clicked | D/L | 8.5 row 3 | P-9 | 018 |
| 54-task-conflict | as 50 | Title saved from a second tab, then edited here; this changes data, so it runs on its own freshly seeded Instance | D/L | Title saved from the second tab: «Написать ТЗ на лендинг (v2)»; Title edited here and saved with Enter (plain text again): «Написать ТЗ на лендинг для акции»; conflict `Alert` with «Загрузить новую версию», «Перезаписать»; indicator «Не сохранено» without «Повторить» | P-15 | 015 |
| 55-task-archived | `/projects/<Дом>/archive?task=<Вызвать мастера по стиральной машине>` | Archive row clicked | D/L | 8.5 row 4 | P-13 | 021 |
| 56-task-lightbox | as 50 | thumbnail «макет-лендинга.png» clicked | D/L | 8.4 | P-11 | 017 |
| 57-task-delete | as 50 | ⋯ → «Удалить» | D/L | 9.12: «Удалить задачу?», «Записи времени (1) и вложения (2) тоже будут удалены.» | P-4 | 014 |
| 58-task-move-project | as 50 | ⋯ → «Переместить в проект…» | D/L | 9.9: «Проект» «Дом», «Колонка» «Сделать», «Отмена», «Переместить» | P-14 | 022 |
| 59-task-new | `/projects/<Работа>` | «Новая задача» clicked | D/L | 9.8: «Название» empty and focused, «Проект» «Работа», «Колонка» «Бэклог» | P-4 | 014 |
| 60-archive-list | `/projects/<Дом>/archive` | seed | D/L, M/L | 10.3 | P-13 | 021 |
| 61-archive-empty | `/projects/<Работа>/archive` | seed | D/L | `EmptyState` «В архиве пусто» | P-13 | 021 |
| 70-timesheet-week | `/time?week=2026-W42` | seed | D/L, M/L | 10.4 table, «Итого за неделю» «10 ч 55 мин» | P-9 | 019 |
| 71-timesheet-empty | `/time?week=2026-W43` | seed | D/L | label «19–25 окт.»; `EmptyState` «За эту неделю записей нет» | P-9 | 019 |
| 72-stats-default | `/stats` | seed (values only on a Wednesday) | D/L, D/D, M/L | 10.8 Statistics data: «8 недель»; «Время по тегам» with the note, four series and the legend; «По проектам» off; «Выполнено за неделю», «Выполнено после срока», «Точность оценок»; sidebar «Статистика» active | P-28 | E |
| 73-stats-empty | `/stats` | fresh Instance, no seed | D/L | «8 недель»; `EmptyState` «Пока мало данных» | P-28 | E |
| 80-settings | `/settings` | seed; Telegram `linked` needs a fake Bot API (`MICROJIRA_TELEGRAM_API_URL`), else the screenshot shows the real state. Before the capture, set «Адрес приложения» to «http://192.168.1.10:8080» through the Settings API and place a backup dated today 03:00 in the backup directory; else the frame shows the browser address and «Последняя копия: нет» | D/L, D/D, M/L, M/D | 10.5; each variant is one full-page frame: 1440 or 390 wide, height = content height (desktop ≈ 1120 in v1; taller with the phase sections). (phases T, B, A, D) «Задачи из Telegram» «Дом» · «Сделать» and «Кнопки в напоминаниях» with the defaults; «Теги» with the eight seed rows; «Архив» «Через 7 дней»; «Цикл» with the switch off only; (phase M) «Агенты» with the two seed rows | P-16.1, P-18; P-13, P-23, P-26, P-29, P-30 | 009, 024, 025, 027, A, B, T, D, M |
| 81-settings-telegram-states | design-only sheet | — | D/L | the «Telegram» section five times: `not_configured`, `token_invalid`, `none`, `pending` (button + QR), `blocked`. Frame 1440 wide, height = content, body background, no app shell; the five sections stacked in a 640 px column at 24 px padding, 32 px apart; no captions (the state goes only into Pencil layer names, as 39) | P-16.1 | 024 |
| 82-settings-tag-edit | `/settings` | seed, the «нет сил» row clicked | D/L | 9.19: «Редактировать тег», «нет сил», «Нет», pills «спорт», «тяжёлое», «Отмена», «Сохранить» | P-23 | B |
| 83-settings-tag-delete | `/settings` | seed, trash of «работа» | D/L | 9.20: «Тег используется в 6 задачах и 1 правиле дня. Удалить?», «Отмена», «Удалить» | P-23 | B, C1 |
| 84-settings-bot-buttons | design-only sheet | — | D/L | the «Telegram» section in the `linked` state with the additions of 10.5 and the frame 84 data: «До срока» three buttons and «Добавить кнопку», «Срок наступил» six buttons. Frame as 81: 1440 wide, height = content, body background, no app shell, a 640 px column at 24 px padding, no captions | P-26.1, P-26.3 | T |
| 85-settings-cycle | design-only sheet | — | D/L | the «Цикл» section on, with the frame 85 data of 10.5. Frame as 81 | P-29 | D |
| 86-settings-agent-token-new | `/settings` | seed, «Создать токен» clicked, «Cursor» typed | D/L | 9.22 with «Cursor», «Создать» enabled | P-30 | M |
| 87-settings-agent-token-created | design-only (`/settings`) | — | D/L, M/L | 9.23 with the frame 87 value and the Claude Code command; the value is random in the product, so the frame is design-only | P-30 | M |
| 88-settings-agent-token-revoke | `/settings` | seed, trash of «Codex» | D/L | 9.24 «Отозвать токен «Codex»?», «Отмена», «Отозвать» | P-30 | M |
| 90-not-found | `/nope` | any unknown path | D/L | 10.6 | P-19 | 003 |
| 91-banner-offline | `/projects/<Дом>` | network off (Playwright `setOffline`) | D/L | red banner «Нет связи с сервером» above the «Дом» Board | P-19 | 031 |
| 92-banner-new-version | `/projects/<Дом>` | `getMeta` version differs from the build (route mock) | D/L | blue banner «Доступна новая версия» + «Обновить» | P-19 | 031 |
| 93-tz-hint | `/` | browser zone Europe/Berlin (Playwright `timezoneId`) | D/L | Agenda with the sidebar hint «Время показано в поясе Europe/Moscow» | P-7 | 009 |
| 94-mobile-drawer | `/` | Burger tapped | M/L | drawer over the Agenda: wordmark, theme control, close; items of 6.1 | P-19 | 003 |

The Variants column is what a frame has; the repo stores no PNG of it (section 14).

## 14. Mockup app and hand-back

Since 2026-10-25 the frames of section 13 are pages of the mockup app `web/mockups/` (ADR 0008): the real pages and components of `web/src`, with the theme of `web/src/theme`, on fixtures recorded from the seed at the seed `now`. The Owner guide is the root `README.md`, section «Макеты» (gallery, frame page, fixtures, "Add a frame", screenshots).

Build order in the mockup app:

1. Tokens: section 3 as built in `web/src/theme` is the only token source. A token of a planned phase (the chart variables of 3.2) is a planned override of the theme module.
2. Components: the product components and stock Mantine 9.7.2. A planned part is built in the planned override of the product module that owns it (section 13, "Mockup order").
3. The frames of section 13: one registry entry per ID in `web/mockups/src/frames/`, in section 13 order, with the variants of the Variants column. A frame name is `<ID> <D|M> <light|dark>`.

Rules: glass styling on the surfaces of section 2 through shared tokens (3.2) and shared classes; Mantine component structure stays stock (no re-built components, no per-component inline colors). Custom layouts exist only on the Board, Column and Card. No string outside product.md and section 12.2. No data outside seed.md and this brief.

Hand-back, committed (no PNG: Owner decision of 2026-10-23; `go tool task mockups:shots` writes one PNG per registered frame variant into the git-ignored `web/mockups/__screens__/`):

- The frames: the registry entries in `web/mockups/src/frames/`, the planned overrides and planned data under `web/mockups/planned/`, the request list `web/mockups/fixtures/requests.json` and the recordings that `go tool task mockups:fixtures` writes from it (generated, never hand-edited).
- `README.md` with four parts:
  1. Frame table `| ID | Files | Route + query | State | Components (Mantine / Board / Column / Card) | Icons |`, one row per ID of section 13 in the same order. Files lists the variants a frame has (`desktop.light`, `desktop.dark`, `mobile.light`, `mobile.dark`; a sheet: `design-only`). `registry.test.ts` checks the registry against this table (IDs, order, variants), and the A-15 screenshot spec captures only the variants in Files (12.3, Open), so Route + State must be reproducible as section 13 says.
  2. Theme reference `| Name | createTheme key or --mj-* | Light | Dark |`, equal to section 3. The Name column keeps the variable names of the archived `design.pen`. On a conflict this brief wins.
  3. "Deviations from brief.md": each deviation with its reason, or "None".
  4. "Copy from brief §12.2": equal to section 12.2 (some of its strings are now also in product.md); any other string not in product.md is a deviation.
- The `.pen` files in `docs/design/` are an archive (ADR 0008): no session opens them (R14).

### Mockup session rules (045–050, 080)

Tasks 045–050 and 080 (phase M) cite these rules; they hold for every Part. Shell lines run with the Bash tool (Git Bash) from the repo root.

1. **Runner.** The Claude Code skill `/design-mockup-task` (`.claude/skills/design-mockup-task/`), with the Owner in the session: one task, Part by Part, on its branch `task/NNN-slug`. A task may branch from the previous design task's branch while that one waits in `review` (`docs/tasks/README.md`, phase 8). The task-orchestrator, the DeepSeek autopilot and the pi loop never run these tasks. No `.pen` file is opened (R14).
2. **Start check**, before the first edit of each Part: `git status --porcelain` prints nothing, and `go tool task mockups` serves the gallery on `http://localhost:5174` with a thumbnail in every registered cell (the dev server captures the missing ones; «Refresh thumbnails» recaptures the cells the filter shows), no problem badge on a cell and no `[thumbnails]` or `[mockups]` line in the dev server terminal. A dirty tree: stop and let the Owner choose; keep is allowed only for edits of this task.
3. **Planned overrides only under `web/mockups/planned/`.** A planned feature is drawn in a file `web/mockups/planned/src/<path>` that replaces `web/src/<path>` in the mockup build only. It imports the original through `@product/<path>` and exports every name of the module it replaces (`web/mockups/src/planned.test.ts`). Planned types come from the `docs/spec/api-planned.md` blocks and stay next to the override; pending strings go into a planned override of `web/src/i18n/ru.ts`; planned answers (fields the server does not have yet) come from the frame's `overrides` or from planned data under `web/mockups/planned/`. A frame that one task adds and a later task changes (80, 29, 50) is changed through the same override.
4. **No product change.** No file under `web/src/` changes, nothing in `web/src/api/gen`, `internal/` or `api/`. `web/mockups/fixtures/recorded/` changes only through `go tool task mockups:fixtures`, after a new entry in `requests.json`. A frame that needs a product change is a question to the Owner.
5. **v1 frames stay as they are.** An override adds the planned UI and keeps the v1 parts of its module unchanged: a frame or a Card without the planned data looks as before. Before the review, check in the gallery every registered frame that renders a changed module, with the planned data and without it.
6. **Registry and names.** A new frame is a `FrameDef` in `web/mockups/src/frames/` with its §13 ID, variants, `url`, `instance`, `overrides` and `play` steps (README «Макеты», "Add a frame"). Its README §1 row goes in with the entry, in §13 order: `registry.test.ts` checks the order. A design-only row has its own `element`, a sheet component; the state of each item is in its code, never in a caption.
7. **Content** comes only from brief.md, product.md and seed.md (section 1), at the seed `now` Wed 2026-10-14 11:00 Europe/Moscow. A value the brief lacks: choose the most conservative one, draw it, record it with its reason in README §3 "Deviations", and tell the Owner. A string that is in neither product.md nor section 12.2 is not drawn; ask the Owner.
8. **Variants:** only those of the §13 Variants column. A dark variant is the same frame entry with the dark color scheme; it uses the same components and tokens.
9. **Gate before the review:** `go tool task verify` passes (it runs `tsc -b`, Biome and the mockup guard tests), and `go tool task mockups:shots` exits 0 (no `[mockups]` warning, no page error).
10. **Review in the gallery.** At the end of each Part, check every new or changed frame variant yourself in the gallery and the live viewer against its §13 row and the seed values. Copy the `mockups:shots` PNG of every new or changed variant into `<repo>/docs/tasks/NNN-screens/part-<X>/` (`<repo>` = `git rev-parse --show-toplevel`; 050: `<repo>/docs/tasks/050-screens/`), which git ignores; `mockups:shots` empties its own folder on each run. Give the Owner each frame name with its absolute PNG path and its viewer link `http://localhost:5174/#/view/<ID>/<variant>` (`d-light`, `d-dark`, `m-light`, `m-dark`). Change what the Owner asks and repeat rules 9 and 10; the Part ends with the Owner's explicit approval. No PNG goes into the repo.
11. **After the approval:**
    - brief: remove the **pending** marks of the values and strings that the Part's phases own and that the Owner approved (sections 5 to 10, rows of 12.1 and 12.2 with those phase marks; a mark inside a section whose heading carries the phase counts too). Under 12.2 add one line «Approved by the Owner on <date> (task NNN part X): …», as the Q37 line (050: «(task 050)»). A value the Owner changed goes into the brief with the change.
    - README: §1 Files, Components and Icons for every new or changed frame (the format of this section); §2 every new token; §3 the deviations.
    - Make no other edit after the approval: a change request reopens the review (rule 10).
12. **Commit per Part, the approval at a commit.** One commit holds the Part's overrides, registry entries, request list and recordings, `docs/design/README.md`, `docs/design/brief.md` and any other file the task names for that Part. The first Part also carries the index status `in-progress`; the last Part carries the task file with its Report and the index status `review`. The commit body records `Approved by the Owner:` (date), `Frames:` (IDs and variants), `Decisions:` and `PNG:` (the paths). This commit is the approved state of its frames (ADR 0008): the web task of the phase moves each override into the product and proves the frames look the same by screenshots of both commits. Message: the one the task file names, with `[task-NNN part X]` (050, which has one Part: `[task-050]`).

## 15. Implementation notes (Mantine 9.7.2, checked against the packages)

- Font: import `@fontsource-variable/inter` once in `theme/global.css`; its CSS family is `'Inter Variable'` and it includes the Cyrillic subsets. Set both `fontFamily` and `headings.fontFamily`.
- Mantine 9 defaults differ from older docs: `defaultRadius` `'md'` with md = 8 px, `fontWeights.medium` = 600, `primaryShade` `{ light: 6, dark: 8 }`. Section 3.1 overrides all three.
- `black` is the light text color. `primaryShade.dark = 5` makes every filled color shade 5 in dark, so the red Badge is red.5 there: the custom tuples of 3.1 put `#FF453A` at red.5.
- Mantine derives the filled hover from the next shade. In dark the next shade of blue.5 is blue.6 = the light primary, so `cssVariablesResolver` sets `--mantine-color-blue-filled-hover` for dark (3.1).
- Mantine paints `body` with `--mantine-color-body`, which is translucent now: the wallpaper's `background-image` layers paint over it (section 2). `AppShell` navbar and header read `--mantine-color-body` and borders by default; 6.1 makes both transparent and borderless.
- `backdrop-filter` needs `-webkit-backdrop-filter` beside it for Safari; it works without a secure context. A blurred element creates a stacking context and a containing block for fixed children: keep Mantine portals (`withinPortal`, the default) for Menus, Popovers and Modals, so a glass Card or sidebar never clips them.
- `--mantine-color-<color>-text` resolves to shade 4 in dark: state text uses the `--mj-*` variables (3.2).
- `InputWrapper` description and error are 10 px at size sm, the `NavLink` hover is gray.0 (the sidebar color), and the subtle gray `ActionIcon` hover in dark is `darken(gray.9, 0.3)`, almost black: the overrides of 3.1 fix all three.
- Also checked: `EmptyState` sizes its icon in CSS (48 px at md); RichTextEditor subtle controls are 32 px with 20 px icons and a 12 px toolbar gap; `--mantine-color-anchor` is shade 4 in dark; the checklist style needs `getTaskListExtension`; the `NavLink` left-section gap is 12 px; @dnd-kit/core 6.3.1 `KeyboardSensor` starts on Space and Enter by default. Sections 2, 3.1, 3.2 and 11 handle each.
- `Chip.Group` in single mode never clears its value, and a checked radio fires no change event: give each `Chip` an `onClick` that removes `due` when its value is the active one (12.1 #9).
- `Tabs.List` wraps by default: set `flex-wrap: nowrap` and wrap it in `Scroller` for the mobile Column tabs.
- A `backdrop-filter` on an element makes it the backdrop root of its descendants' `backdrop-filter`. `Menu.Sub` renders its dropdown inside the parent dropdown, so a filter on the parent element would leave the sub-dropdown blurring only the parent. The Menu dropdown therefore carries `mj-glass-layer` (global.css): fill, filter and the 1 px edge sit on a `::before` layer behind the content (the element keeps the shadow and a transparent border), and the sub-dropdown blurs the page.
- `Menu.Sub` opens only on hover or ArrowRight: list the Columns inline on touch layouts (9.3).
- `@mantine/tiptap` ships its own Tabler-style toolbar icons and English `labels`: pass a Lucide component through each control's `icon` prop and Russian `labels` from `ru.ts` (12.2).
- `EmptyState`, `Scroller`, `Menu.CheckboxItem`, `Menu.RadioItem`, `DatePicker` `presets` and `DatePickerInput` `valueFormatter` exist in 9.7.2.
- lucide-react 1.55.0: `Trash2` is an alias of `Trash`; `Ellipsis`, `CircleCheck` and `TriangleAlert` are the canonical names; Lucide has no brand icons (no Telegram), so Telegram actions use `Send`.
- (phases A–D) Also in 9.7.2 and lucide-react 1.55.0: `TagsInput` (`maxTags`, `allowDuplicates`, `acceptValueOnBlur`), `SegmentedControl` (`fullWidth`; root gray.1 / dark.8 in CSS, indicator through `--sc-color`, override 3.1), `Pill` (gray.1 / dark.7), `MultiSelect`, `NumberInput`, `Modal.Stack`; the icons `CalendarDays`, `ChartColumn`, `Inbox`, `ChevronsUp`, `Repeat`, `Tag`, `CalendarChevronsRight`, `CalendarPlus`, `ListPlus`, `CalendarCog`, `Sparkles`, `CheckCheck`. `@mantine/charts` 9.7.2 with `recharts` 3.10.1 (A-2): `BarChart` `gridAxis="x"` draws the horizontal grid lines only, `strokeDasharray` takes `none`, `maxBarWidth` limits the bar width, `barProps` takes a `shape` per series (the top segment radius of a stack), `tooltipProps.content` replaces the tooltip; task 049 checked them.

## 16. Motion

From the «Motion / macOS glass» sheet of `design.pen`: «Smooth, physical, quiet». Springs for things you touch, a short ease-out for things that appear, no bounce on text. Library: `motion` (A-2); it animates `transform` and `opacity` only. `backdrop-filter` and blur never animate (60 fps on a page served from a NAS over the LAN).

Tokens:

| Token | Value | Used for |
|---|---|---|
| `spring.snappy` | spring, response 0.30 s, damping 0.86 | press, hover, Switch, Chip |
| `spring.smooth` | spring, response 0.45 s, damping 1.0 (no overshoot) | Modal, Drawer, Task modal |
| `ease.out` | 180 ms, `cubic-bezier(.2,.8,.2,1)` | Menu, Popover, Tooltip |
| `ease.inOut` | 240 ms, `cubic-bezier(.4,0,.2,1)` | Column reorder, layout shifts |
| `fade` | 120 ms, linear | overlay dim; every transform under reduced motion |

"Response" and "damping" are the SwiftUI spring terms of the sheet: response = the period of the undamped spring, damping = the damping ratio. In `motion` they map to `{ type: 'spring', visualDuration: <response>, bounce: 1 - <damping> }` (**decision**, 041 checks it against the sheet).

Sequences (times from the start):

1. Modal opens (`spring.smooth`; the overlay fades on its own 120 ms `fade` track; close runs the same path in 180 ms):

   | 0 ms | 80 ms | 160 ms | 240 ms |
   |---|---|---|---|
   | scale .96, y +12, opacity 0 | scale .98, opacity .6 | scale 1.005, blur 40 (static) | rest, scale 1 |

2. Card drag (lift on `spring.snappy`, follow the pointer 1:1, settle on `spring.smooth`; sibling Cards slide with `ease.inOut`; the drag placeholder of 7.3 stays):

   | 0 ms | 120 ms | drag | drop + 300 ms |
   |---|---|---|---|
   | rest | lift, scale 1.03 | tilt 2°, shadow blur 40 | settle, scale 1 |

3. Menu pops (`ease.out` from the anchor corner; the items do not animate on their own):

   | 0 ms | 60 ms | 120 ms | 180 ms |
   |---|---|---|---|
   | scale .92, opacity 0 | scale .97, opacity .7 | scale 1 | rest |

4. Hover & press (`spring.snappy`; hover lifts 1 px and brightens the glass; press scales to .98):

   | rest | hover | press | release |
   |---|---|---|---|
   | `--mj-card-bg`, y 0 | `--mj-card-hover`, y −1, shadow blur 24 | scale .98 | spring back |

Reduced motion: under `prefers-reduced-motion: reduce` every transform becomes a 120 ms `fade` crossfade (opacity only); nothing scales, moves or tilts. Drag still follows the pointer: that is input, not animation.
