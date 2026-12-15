import { useState, useEffect } from "react";
import { useAuth } from "../context/AuthContext";
import { EditIcon } from "../components/icons";
import { PlateButton } from "../components/PlateButton";

// ---------------------------------------------------------------------------
// Validation helpers (mirrors backend rules)
// ---------------------------------------------------------------------------

function validateUserId(id: string): string | null {
  if (id.length === 0) return null; // empty is handled by `required`
  if (id !== id.trim()) return "User ID must not start or end with a space";
  return null;
}

function validateDisplayName(name: string): string | null {
  if (name.length === 0) return null; // empty is handled by `required`
  if (name.trim() === "") return "Display name must contain at least one non-space character";
  return null;
}

// ---------------------------------------------------------------------------
// Shared input border helper
// ---------------------------------------------------------------------------

type FieldState = "empty" | "invalid" | "valid";

function borderClass(state: FieldState, overrideValid?: string): string {
  if (state === "invalid") return "border-red-500";
  if (state === "valid") return overrideValid ?? "border-green-500";
  return "border-gray-600";
}

// ---------------------------------------------------------------------------
// Login / Register form
// ---------------------------------------------------------------------------

type LoggedOutTab = "login" | "register";

// For user ID availability: invalid format takes priority over taken/free.
type UserIdState = "empty" | "invalid" | "checking" | "free" | "taken";

function LoginRegister() {
  const { login, register, checkUserIdFree } = useAuth();

  const [tab, setTab] = useState<LoggedOutTab>("login");
  const [error, setError] = useState<string | null>(null);

  // Login form
  const [loginUserId, setLoginUserId] = useState("");
  const [loginUserIdState, setLoginUserIdState] = useState<FieldState>("empty");

  // Register form
  const [regUserId, setRegUserId] = useState("");
  const [regUserIdState, setRegUserIdState] = useState<UserIdState>("empty");
  const [regDisplayName, setRegDisplayName] = useState("");
  const [regDisplayNameState, setRegDisplayNameState] = useState<FieldState>("empty");

  // Validate login user ID immediately on change
  function handleLoginUserIdChange(value: string) {
    setLoginUserId(value);
    if (!value) { setLoginUserIdState("empty"); return; }
    setLoginUserIdState(validateUserId(value) ? "invalid" : "valid");
  }

  // Validate register display name immediately on change
  function handleRegDisplayNameChange(value: string) {
    setRegDisplayName(value);
    if (!value) { setRegDisplayNameState("empty"); return; }
    setRegDisplayNameState(validateDisplayName(value) ? "invalid" : "valid");
  }

  // Register user ID: validate format immediately, then debounce availability check
  useEffect(() => {
    setRegUserIdState("empty"); // eslint-disable-line react/set-state-in-effect -- synchronous state reset before async debounce is intentional
    if (!regUserId) return;

    const formatError = validateUserId(regUserId);
    if (formatError) {
      setRegUserIdState("invalid");
      return;
    }

    setRegUserIdState("checking");
    const timeout = setTimeout(async () => {
      const free = await checkUserIdFree(regUserId);
      setRegUserIdState(free ? "free" : "taken");
    }, 400);

    return () => clearTimeout(timeout);
  }, [regUserId, checkUserIdFree]);

  async function handleLogin(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      await login(loginUserId);
    } catch {
      setError("Login failed — check your user ID.");
    }
  }

  async function handleRegister(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      await register(regUserId, regDisplayName);
    } catch {
      setError("Registration failed — user ID may already be taken.");
    }
  }

  // Map UserIdState → FieldState for borderClass
  const regUserIdFieldState: FieldState =
    regUserIdState === "free" ? "valid"
    : regUserIdState === "taken" || regUserIdState === "invalid" ? "invalid"
    : "empty";

  return (
    <div className="metal-panel border-2 border-[#707070] max-w-sm">
      {/* Tab strip */}
      <div className="flex border-b border-[#585858]">
        <button
          onClick={() => { setTab("login"); setError(null); }}
          className={`px-5 py-3 text-sm transition-colors ${
            tab === "login"
              ? "text-white border-b-2 border-purple-400 -mb-px"
              : "text-gray-500 hover:text-gray-300"
          }`}
        >
          Log In
        </button>
        <button
          onClick={() => { setTab("register"); setError(null); }}
          className={`px-5 py-3 text-sm transition-colors ${
            tab === "register"
              ? "text-white border-b-2 border-purple-400 -mb-px"
              : "text-gray-500 hover:text-gray-300"
          }`}
        >
          Register
        </button>
      </div>

      <div className="p-6">
        {tab === "login" && (
          <form onSubmit={handleLogin} className="flex flex-col gap-3">
            <div>
              <input
                className={`w-full p-2 bg-gray-900 text-white border transition-colors ${borderClass(loginUserIdState)}`}
                placeholder="User ID"
                value={loginUserId}
                onChange={(e) => handleLoginUserIdChange(e.target.value)}
                required
              />
              {loginUserIdState === "invalid" && (
                <p className="mt-1 text-xs text-red-400">{validateUserId(loginUserId)}</p>
              )}
            </div>
            <button className="p-2 bg-purple-700 hover:bg-purple-600 text-white transition-colors" type="submit">
              Log In
            </button>
          </form>
        )}

        {tab === "register" && (
          <form onSubmit={handleRegister} className="flex flex-col gap-3">
            <div>
              <input
                className={`w-full p-2 bg-gray-900 text-white border transition-colors ${borderClass(regUserIdFieldState)}`}
                placeholder="User ID"
                value={regUserId}
                onChange={(e) => setRegUserId(e.target.value)}
                required
              />
              {regUserIdState === "invalid" && (
                <p className="mt-1 text-xs text-red-400">{validateUserId(regUserId)}</p>
              )}
              {regUserIdState === "taken" && (
                <p className="mt-1 text-xs text-red-400">User ID already taken</p>
              )}
              {regUserIdState === "free" && (
                <p className="mt-1 text-xs text-green-400">User ID available</p>
              )}
              {regUserIdState === "checking" && (
                <p className="mt-1 text-xs text-gray-400">Checking...</p>
              )}
            </div>
            <div>
              <input
                className={`w-full p-2 bg-gray-900 text-white border transition-colors ${borderClass(regDisplayNameState)}`}
                placeholder="Display Name"
                value={regDisplayName}
                onChange={(e) => handleRegDisplayNameChange(e.target.value)}
                maxLength={50}
                required
              />
              {regDisplayNameState === "invalid" && (
                <p className="mt-1 text-xs text-red-400">{validateDisplayName(regDisplayName)}</p>
              )}
            </div>
            <button className="p-2 bg-purple-700 hover:bg-purple-600 text-white transition-colors" type="submit">
              Register
            </button>
          </form>
        )}

        {error && <p className="mt-3 text-red-400 text-sm">{error}</p>}
      </div>
    </div>
  );
}

// ---------------------------------------------------------------------------
// Account info
// ---------------------------------------------------------------------------

function AccountInfo() {
  const { auth, updateDisplayName, logout } = useAuth();

  const user = auth.status === "authenticated" ? auth.user : null;

  const [editing, setEditing] = useState(false);
  const [newDisplayName, setNewDisplayName] = useState(user?.display_name ?? "");
  const [displayNameState, setDisplayNameState] = useState<FieldState>("valid");
  const [error, setError] = useState<string | null>(null);

  if (!user) return null;
  // After this point TypeScript knows user is non-null; re-bind to satisfy the checker.
  const authenticatedUser = user;

  function handleDisplayNameChange(value: string) {
    setNewDisplayName(value);
    if (!value) { setDisplayNameState("empty"); return; }
    setDisplayNameState(validateDisplayName(value) ? "invalid" : "valid");
  }

  async function handleSave(e: React.FormEvent) {
    e.preventDefault();
    if (displayNameState === "invalid") return;
    setError(null);
    try {
      await updateDisplayName(newDisplayName);
      setEditing(false);
    } catch {
      setError("Failed to update display name.");
    }
  }

  function handleCancel() {
    setNewDisplayName(authenticatedUser.display_name);
    setDisplayNameState("valid");
    setEditing(false);
    setError(null);
  }

  const createdAt = new Date(authenticatedUser.created_at).toLocaleDateString(undefined, {
    year: "numeric",
    month: "long",
    day: "numeric",
  });

  return (
    <div className="max-w-sm flex flex-col gap-4">
      <div className="metal-panel border-2 border-[#707070]">
        {/* User ID — read only */}
        <div className="px-5 py-4 border-b border-[#585858]">
          <p className="text-xs uppercase tracking-wider text-gray-500 mb-1">User ID</p>
          <p className="text-white">{user.user_id}</p>
        </div>

        {/* Display name — editable */}
        <div className="px-5 py-4 border-b border-[#585858]">
          <p className="text-xs uppercase tracking-wider text-gray-500 mb-1">Display Name</p>
          {editing ? (
            <form onSubmit={handleSave} className="flex flex-col gap-2 mt-1">
              <input
                className={`p-2 bg-gray-900 text-white border transition-colors focus:outline-none ${borderClass(displayNameState, "border-purple-500")}`}
                value={newDisplayName}
                onChange={(e) => handleDisplayNameChange(e.target.value)}
                maxLength={50}
                autoFocus
                required
              />
              {displayNameState === "invalid" && (
                <p className="text-xs text-red-400">{validateDisplayName(newDisplayName)}</p>
              )}
              <div className="flex gap-2">
                <button
                  type="submit"
                  disabled={displayNameState === "invalid"}
                  className="px-3 py-1 bg-purple-700 hover:bg-purple-600 disabled:opacity-50 disabled:cursor-not-allowed text-white text-sm transition-colors"
                >
                  Save
                </button>
                <button
                  type="button"
                  onClick={handleCancel}
                  className="px-3 py-1 bg-gray-700 hover:bg-gray-600 text-white text-sm transition-colors"
                >
                  Cancel
                </button>
              </div>
              {error && <p className="text-red-400 text-sm">{error}</p>}
            </form>
          ) : (
            <div className="flex items-center gap-2">
              <p className="text-white">{authenticatedUser.display_name}</p>
              <button
                onClick={() => setEditing(true)}
                className="text-gray-500 hover:text-purple-400 transition-colors"
                aria-label="Edit display name"
              >
                <EditIcon size={16} />
              </button>
            </div>
          )}
        </div>

        {/* Member since */}
        <div className="px-5 py-4">
          <p className="text-xs uppercase tracking-wider text-gray-500 mb-1">Member Since</p>
          <p className="text-white">{createdAt}</p>
        </div>
      </div>

      <PlateButton onClick={logout} label="Log Out" />
    </div>
  );
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function Account() {
  const { auth } = useAuth();

  return (
    <div className="max-w-sm mx-auto px-4 py-8">
      <h1 className="text-5xl mb-8 text-center font-display text-carved">Account</h1>
      {auth.status === "loading" && <p className="text-carved text-center">Loading…</p>}
      {auth.status === "unauthenticated" && <LoginRegister />}
      {auth.status === "authenticated" && <AccountInfo />}
    </div>
  );
}
