# go-games-site

## UI design aesthetic

The site's visual language is modelled on the **Devil's Plan** (Netflix Korean reality show, seasons 1–2) game-explanation screen style: an industrial concrete wall with physical metal signs bolted to it and text either stamped on those signs or carved directly into the wall.

### Background

`ui/public/background_wall.jpg` is the active background. Applied in `main.css` as `background-size: cover; background-attachment: fixed`. Fallback `background-color: #5a5a5a`.

### No rounding — ever

Zero border radius everywhere. Never add `rounded`, `rounded-lg`, `rounded-full`, or any variant. All UI elements are rectilinear with hard, 90-degree corners.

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
| Player 1 (X) | Purple — `text-purple-300` / `text-purple-200` |
| Player 2 (O) | Gold — `text-gold-300` / `text-gold-200` (custom scale defined in `main.css`) |
| Text on concrete | `.text-carved` (`rgba(0,0,0,0.62)` + text-shadow) |
| Text on metal | `text-white` / `text-gray-100` |
| Borders | `#707070` (prominent) / `#585858` (subtle) |
| Active player | `bg-purple-900 border-purple-600` |

### Avoid

- Any `rounded-*` class
- `ring-*` glow or focus rings
- `shadow-lg`, `shadow-md` etc. — use the `box-shadow` in `.metal-panel` instead
- Semi-transparent backgrounds (`bg-*/40`, `bg-*/30`, etc.)
- Gradients you write by hand — `.metal-panel` is the only gradient in the UI
- Glassmorphism / backdrop-blur effects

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

## Before opening a PR

Run `make coverage-check` to confirm coverage has not dropped below the committed baseline in `.coverage-baseline`. This is enforced by CI and will block the PR if it fails.

To update the baseline after intentionally improving coverage, run `make coverage-check`, then update `.coverage-baseline` with the new total and commit it in the same PR.

## Notes

- Keep the Openapi spec up to date on the backend.
