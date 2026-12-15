package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AlexWendland/go-games-site/internal/config"
	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/gamemanager"
)

// makeTestAuth returns an AuthService that authenticates using the domain.UserIDCookieName
// cookie directly, bypassing session validation. For use in tests only.
func makeTestAuth() AuthServiceStub {
	return AuthServiceStub{
		userFromRequest: func(r *http.Request) (*domain.User, bool) {
			c, err := r.Cookie(domain.UserIDCookieName)
			if err != nil {
				return nil, false
			}
			return &domain.User{UserId: c.Value}, true
		},
		authMiddleware: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c, err := r.Cookie(domain.UserIDCookieName)
				if err != nil || c.Value == "" {
					http.Error(w, "unauthorised", http.StatusUnauthorized)
					return
				}
				next.ServeHTTP(w, r)
			})
		},
		tokenFromRequest: func(r *http.Request) (string, bool) { return "", false },
		logIn: func(_ context.Context, _ string, _ time.Time) (*domain.User, *domain.Session, error) {
			return nil, nil, nil
		},
		logOut: func(_ context.Context, _ string) error { return nil },
	}
}

func makeTestManager(t *testing.T) *gamemanager.Manager {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return gamemanager.NewManager(ctx, gamemanager.NoOpGameStart())
}

func TestGameHandler_CreateLobby(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		userId     string
		wantStatus int
	}{
		{"success", `{"game_type":"tictactoe"}`, "player1", http.StatusCreated},
		{"unauthenticated", `{"game_type":"tictactoe"}`, "", http.StatusUnauthorized},
		{"unknown game type", `{"game_type":"chess"}`, "player1", http.StatusBadRequest},
		{"missing game_type", `{}`, "player1", http.StatusBadRequest},
		{"invalid JSON", `not json`, "player1", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, makeTestManager(t), nil)

			req := httptest.NewRequest(http.MethodPost, "/lobby", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if tt.userId != "" {
				req.AddCookie(&http.Cookie{Name: domain.UserIDCookieName, Value: tt.userId})
			}
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body: %s)", w.Code, tt.wantStatus, w.Body.String())
			}
			if tt.wantStatus == http.StatusCreated {
				var resp CreateLobbyResponse
				if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if resp.LobbyId == "" {
					t.Error("response lobby_id is empty")
				}
			}
		})
	}
}

func TestGameHandler_LobbyWebSocket_unauthenticated(t *testing.T) {
	handler := ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, makeTestManager(t), nil)

	req := httptest.NewRequest(http.MethodGet, "/lobby/any/ws", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

func TestGameHandler_LobbyWebSocket_notFound(t *testing.T) {
	handler := ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, makeTestManager(t), nil)

	req := httptest.NewRequest(http.MethodGet, "/lobby/nonexistent/ws", nil)
	req.AddCookie(&http.Cookie{Name: domain.UserIDCookieName, Value: "player1"})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestGameHandler_MatchWebSocket_unauthenticated(t *testing.T) {
	handler := ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, makeTestManager(t), nil)

	req := httptest.NewRequest(http.MethodGet, "/match/any/ws", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

func TestGameHandler_MatchWebSocket_notFound(t *testing.T) {
	handler := ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, makeTestManager(t), nil)

	req := httptest.NewRequest(http.MethodGet, "/match/nonexistent/ws", nil)
	req.AddCookie(&http.Cookie{Name: domain.UserIDCookieName, Value: "player1"})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}
