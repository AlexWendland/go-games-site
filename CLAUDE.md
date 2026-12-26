# go-games-site

## UI design aesthetic

The site's visual language is modelled on the **Devil's Plan** (Netflix Korean reality show) game-explanation screen style: an industrial concrete wall with physical metal signs bolted to it and text either stamped on those signs or carved directly into the wall.

The UI is written in react using tailwind css. Use tailwind css for as much as possible. Instead of defining custom colours in tailwind css instead use the preset colours in main.css.

### Background

`ui/public/background_wall.jpg` is the active background. Applied in `main.css`. It is a grey concrete wall.

Text and components should either look carved into the background or floating ontop.

### Harsh and hard aesthetic

The look is industrial which normally has hard lines and darker colours. Icons and pictures should be angular and use shadow.

### Typography

Two fonts, used for distinct purposes:

- **`Sedgwick Ave Display`** (graffiti/display) — page headings and site name only. Applied via `font-display` Tailwind class. Text should also carry the `.text-carved` treatment (see below).
- **`Special Elite`** (typewriter/serif) — all body and UI text. Set as `--font-sans` in the theme, applied to `body`.

### Text treatments

**Text on concrete** — use `.text-carved`. Colour is `rgba(0,0,0,0.62)`. Use for page headings, section labels, lobby IDs, and any helper text outside a panel.

**Text on a metal panel** — always white or light grey (`text-white`, `text-gray-100`, `text-gray-300`). Never darken this text.

### Metal panels (`.metal-panel` CSS class)

All containers (cards, player rows, navbar, game cells) use `.metal-panel`. Do **not** use `bg-gray-800` or any flat dark background.

**Borders:**
- **Navbar**: `border-b-2 border-[#707070]`
- **Cards / game tiles**: `border-2 border-[#707070]`
- **Smaller panels**: `border border-[#585858]`
- Never use `ring-*` or `shadow-*` — `.metal-panel`'s `box-shadow` handles depth.

**No semi-transparent backgrounds.** All panel backgrounds must be fully opaque — no `/40`, `/30`, or any opacity modifier on background colors (except the active player highlight which uses `bg-purple-900`).

### Color palette

Custom scales are defined in `main.css`. Key roles:

| Role | Value |
|---|---|
| Concrete background | `background_wall.jpg` / fallback `#5a5a5a` |
| Metal panel | `.metal-panel` gradient (~`#2e2e2e`–`#464646`) |
| Primary accent | Purple (`purple-600` buttons, `purple-200`/`purple-300` text on metal, `purple-900` active state) |
| Secondary accent | Gold — `text-gold-300` / `text-gold-200` |
| Text on concrete | `.text-carved` (`rgba(0,0,0,0.62)` + text-shadow) |
| Text on metal | `text-white` / `text-gray-100` |
| Active player | `bg-purple-900 border-purple-600` |

### Avoid

- Any `rounded-*` class
- `ring-*` glow or focus rings
- `shadow-lg`, `shadow-md` etc. — use the `box-shadow` in `.metal-panel` instead
- Semi-transparent backgrounds (`bg-*/40`, `bg-*/30`, etc.)
- Gradients you write by hand — `.metal-panel` is the only gradient in the UI
- Glassmorphism / backdrop-blur effects
- Using colours that are not defined in main.css.

## Mobile first

Design for a phone first (360px wide, touch only), then enhance for larger screens.

- **Base classes are the phone layout.** Unprefixed Tailwind classes target the smallest screen; add `sm:`/`md:`/`lg:` only to enhance for wider screens. Never use `max-sm:`-style variants to patch a desktop layout down (`max-w-*` widths are fine).
- **No horizontal page scroll at 360px.** Use `w-full max-w-*` rather than fixed widths, and `min-w-0` / `truncate` / `break-words` on text that could overflow (names, IDs).
- **Touch targets.** Buttons and links are at least 44×44px (`min-h-11 min-w-11`). Dense game grids (e.g. a 10×10 board) may go smaller but never below 24×24px.
- **Never rely on hover.** Tailwind v4's `hover:` only applies on devices that can hover, so on phones it does nothing. Anything shown or explained on hover needs a tap equivalent, and pressed feedback should use `active:` too.
- **Forms.** Inputs use `text-base` (16px) or larger — smaller text makes iOS Safari zoom in on focus. Set the right `type`, `inputMode` and `autoComplete` so the correct keyboard appears.
- **Full-height layouts** use `dvh` (`min-h-dvh`), not `vh`, so mobile browser toolbars do not hide content.
- **Menus and dialogs** fit inside a 360px viewport and can be closed by tapping, not only with Escape or hover.

## Frontend testing

Tests use Vitest with React Testing Library in jsdom. Run them with `make ui-test`. Test files sit next to the code they test as `*.test.ts` / `*.test.tsx`.

- **Logic goes in pure functions.** Decisions about what to show (e.g. history mode, winning line) belong in a plain `.ts` function the component calls, tested table-driven with no React. Most frontend tests should be this kind.
- **Component tests check what the user sees.** Render with props and query by role, label or text (`getByRole("button", { name: /winning/ })`). Never assert on class names, internal state or hook calls. If a visual state cannot be queried, give it an accessible label rather than testing CSS.
- **Mock only the network edge.** Do not `vi.mock` our own hooks or modules; mock the WebSocket/fetch instead.
- **No snapshot tests.**

## Before saying a task is done

1. Run the pre-commit hooks on your changed files:

   ```
   pre-commit run --files $(git diff --name-only)
   ```

   Fix any failures before continuing.

2. For any significant Go implementation work, spawn a code review subagent:

   ```
   Agent(subagent_type: "go-code-reviewer", ...)
   ```

3. For any significant TypeScript/React work, spawn a UI review subagent:

   ```
   Agent(subagent_type: "ui-reviewer", ...)
   ```

   Wait for the results of whichever reviewers you spawned. Address any important findings before reporting the task complete.

4. Start up the front and backend then try the features out you have built using the chrome skill. Check UI changes at a 360px-wide viewport as well as desktop. Also try some standard actions to make sure they still work - such as registering a user, signing in, viewing the profile, starting a game lobby.

## Before opening a PR

Run `make coverage-check` to confirm coverage has not dropped below the committed baseline in `.coverage-baseline`. This is enforced by CI and will block the PR if it fails.

To update the baseline after intentionally improving coverage, run `make coverage-check`, then update `.coverage-baseline` with the new total and commit it in the same PR.

## Notes

- Keep the Openapi spec up to date on the backend.
