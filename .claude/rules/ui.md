---
paths:
  - "ui/**"
---

# UI rules

## Design aesthetic

The look is modelled on the game-explanation screens of **Devil's Plan** (Netflix Korean reality show): an industrial concrete wall with metal signs bolted to it, and text either stamped on the signs or carved into the wall. Lines are hard, colours dark, icons angular and shadowed.

Style with Tailwind classes, using the fewest classes that achieve the look so they stay readable. Use colours defined in `ui/src/main.css`; the border greys `#707070` and `#585858` below are the only exceptions.

### On the concrete

The background is the concrete wall `ui/public/background_wall.jpg` (fallback `#5a5a5a`), applied in `main.css`. Text written straight on it (page headings, section labels, lobby IDs, helper text) uses `.text-carved` so it looks carved in.

### On metal panels

Containers (cards, player rows, navbar, game cells) use `.metal-panel` instead of a flat background such as `bg-gray-800`. It supplies the only gradient and the depth shadow, so `shadow-*`, `ring-*` and hand-written gradients are not used.

- Text on a panel is light: `text-white`, `text-gray-100` or `text-gray-300`.
- Borders: navbar `border-b-2 border-[#707070]`; cards and game tiles `border-2 border-[#707070]`; smaller panels `border border-[#585858]`.
- Panel backgrounds are opaque (no `/40`-style opacity modifiers, no `backdrop-blur`), so the concrete never shows through.
- Corners are square: no `rounded-*`.

### Typography

- **`Sedgwick Ave Display`** (graffiti) — page headings and the site name only, via `font-display` together with `.text-carved`.
- **`Special Elite`** (typewriter) — everything else. It is the `body` font, so no class is needed.

### Accents

- Primary: purple — `purple-600` buttons, `purple-200`/`purple-300` text on metal.
- Secondary: gold — `text-gold-300` / `text-gold-200`.
- Active player: `bg-purple-900 border-purple-600`.
- X / O players in two-player games: X purple (`text-purple-300`/`200`), O gold (`text-gold-300`/`200`).

## Mobile first

Design for a phone first (360px wide, touch only), then enhance for larger screens.

- **Base classes are the phone layout.** Unprefixed Tailwind classes target the smallest screen; add `sm:`/`md:`/`lg:` to enhance for wider screens rather than `max-sm:`-style variants to patch a desktop layout down (`max-w-*` widths are fine).
- **No horizontal page scroll at 360px.** Use `w-full max-w-*` rather than fixed widths, and `min-w-0` / `truncate` / `break-words` on text that could overflow (names, IDs).
- **Touch targets.** Buttons and links are at least 44×44px (`min-h-11 min-w-11`). Dense game grids (e.g. a 10×10 board) may go smaller, down to 24×24px.
- **Hover does nothing on phones.** Tailwind v4's `hover:` only applies on devices that can hover, so anything shown or explained on hover needs a tap equivalent, and pressed feedback uses `active:` too.
- **Forms.** Inputs use `text-base` (16px) or larger, since smaller text makes iOS Safari zoom in on focus. Set `type`, `inputMode` and `autoComplete` so the right keyboard appears.
- **Full-height layouts** use `dvh` (`min-h-dvh`) rather than `vh`, so mobile browser toolbars do not hide content.
- **Menus and dialogs** fit inside 360px and close by tapping, not only with Escape or hover.

## Frontend testing

Tests use Vitest with React Testing Library in jsdom, in `*.test.ts` / `*.test.tsx` files next to the code they test.

- **Logic goes in pure functions.** Decisions about what to show (e.g. history mode, winning line) belong in a plain `.ts` function the component calls, tested table-driven with no React. Most frontend tests should be this kind.
- **Component tests check what the user sees.** Render with props and query by role, label or text (`getByRole("button", { name: /winning/ })`), not class names, internal state or hook calls. If a visual state cannot be queried, give it an accessible label.
- **Mock only the network edge** (WebSocket/fetch), not our own hooks or modules.
- **No snapshot tests.**
