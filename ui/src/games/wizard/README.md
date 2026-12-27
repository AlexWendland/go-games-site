# Wizard UI

Match and history pages for the Wizard card game; the rules live in the backend (`internal/game/wizard`).

Start with `Match.tsx`. Display decisions are pure functions in `status.ts` and `cards.ts`, and `useWizardWebSocket.ts` keeps the connection to the match.

History events store the backend's saved state, which is shaped differently from the live match state (`WizardSaveState` vs `WizardState` in `types.ts`); `historySummary` turns it into what the history page shows.
