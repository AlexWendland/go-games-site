import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach, vi } from "vitest";

// Vitest globals are off, so Testing Library cannot register its own cleanup.
afterEach(cleanup);
// Restore real timers even when a test using fake timers fails part way through.
afterEach(() => vi.useRealTimers());
