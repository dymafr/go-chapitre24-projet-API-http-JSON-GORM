package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// -------------------------------------------------------------------------
// HELPERS GÉNÉRIQUES
// -------------------------------------------------------------------------

// decodeJSON est un helper générique pour décoder n'importe quelle réponse JSON.
// Il remplace parseResponse et évite la duplication de code.
func decodeJSON[T any](t *testing.T, body io.Reader) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(body).Decode(&v); err != nil {
		t.Fatalf("échec du décodage JSON: %v", err)
	}
	return v
}

// newTestServer initialise le store, les handlers et le routeur.
func newTestServer() (*TodoStore, *TodoHandlers, http.Handler) {
	store, _ := NewTodoStore()
	handlers := NewTodoHandlers(store)
	router := CreateRouter(handlers)
	return store, handlers, router
}

// -------------------------------------------------------------------------
// TESTS UNITAIRES (TABLE-DRIVEN)
// On teste via router.ServeHTTP pour valider le routing ET la logique.
// -------------------------------------------------------------------------

func TestCreateTodo(t *testing.T) {
	_, _, router := newTestServer()

	tests := []struct {
		name           string
		body           string
		wantCode       int
		wantStatusJSON string // optionnel : vérification du champ "status"
	}{
		{
			name:           "Success - Valid JSON",
			body:           `{"title":"Acheter du pain","done":false}`,
			wantCode:       http.StatusCreated,
			wantStatusJSON: "ok",
		},
		{
			name:     "Failure - Invalid JSON",
			body:     `{invalid-json`,
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "Failure - Missing Title",
			body:     `{"done":false}`,
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			// Appel via le routeur : valide que la route "POST /todos" existe
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("Code HTTP: attendu %d, obtenu %d", tt.wantCode, rec.Code)
			}

			if tt.wantStatusJSON != "" {
				resp := decodeJSON[ApiResponse](t, rec.Body)
				if resp.Status != tt.wantStatusJSON {
					t.Errorf("Status JSON: attendu %q, obtenu %q", tt.wantStatusJSON, resp.Status)
				}
			}
		})
	}
}

func TestGetTodo(t *testing.T) {
	store, _, router := newTestServer()

	// Préparation : On insère un Todo pour avoir un Id valide
	todo, _ := store.Create(context.Background(), TodoInput{Title: "Test", Done: false})
	validId := strconv.Itoa(todo.Id)

	tests := []struct {
		name     string
		path     string
		wantCode int
	}{
		{
			name:     "Success - Existing Id",
			path:     "/todos/" + validId,
			wantCode: http.StatusOK,
		},
		{
			name:     "Failure - Non-existing Id",
			path:     "/todos/99999",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "Failure - Invalid Id Format",
			path:     "/todos/abc",
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("Code HTTP pour %s: attendu %d, obtenu %d", tt.path, tt.wantCode, rec.Code)
			}
		})
	}
}

func TestDeleteTodo(t *testing.T) {
	store, _, router := newTestServer()

	todo, _ := store.Create(context.Background(), TodoInput{Title: "À supprimer", Done: false})
	idStr := strconv.Itoa(todo.Id)

	t.Run("Success Delete", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/todos/"+idStr, nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("Code HTTP attendu %d, obtenu %d", http.StatusOK, rec.Code)
		}

		// Vérification directe dans le store (état)
		if _, exists := store.Get(context.Background(), todo.Id); exists {
			t.Error("Le todo devrait avoir disparu du store")
		}
	})

	t.Run("Delete Non-existent", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/todos/99999", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("Code HTTP attendu %d, obtenu %d", http.StatusNotFound, rec.Code)
		}
	})
}

// -------------------------------------------------------------------------
// TESTS D'INTÉGRATION (Lifecycle complet)
// Utilise un vrai serveur TCP local via httptest.NewServer
// -------------------------------------------------------------------------

func TestIntegration_TodoLifecycle(t *testing.T) {
	_, _, router := newTestServer()

	// Lance un vrai serveur HTTP sur un port aléatoire local
	ts := httptest.NewServer(router)
	defer ts.Close()

	client := ts.Client()
	baseURL := ts.URL + "/todos"

	// 1. CREATE
	var createdTodo Todo
	t.Run("1. Create Todo", func(t *testing.T) {
		body := `{"title":"Integration Test","done":false}`
		resp, err := client.Post(baseURL, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("POST status: attendu %d, obtenu %d", http.StatusCreated, resp.StatusCode)
		}

		apiResp := decodeJSON[ApiResponse](t, resp.Body)

		jsonData, _ := json.Marshal(apiResp.Data)
		json.Unmarshal(jsonData, &createdTodo)

		if createdTodo.Id == 0 {
			t.Fatal("Id du todo ne devrait pas être 0")
		}
	})

	// 2. LIST
	t.Run("2. List Todos", func(t *testing.T) {
		resp, err := client.Get(baseURL)
		if err != nil {
			t.Fatalf("GET error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET status: attendu %d, obtenu %d", http.StatusOK, resp.StatusCode)
		}

		// On vérifie juste que ça décode
		_ = decodeJSON[ApiResponse](t, resp.Body)
	})

	// 3. GET Single
	t.Run("3. Get Created Todo", func(t *testing.T) {
		url := fmt.Sprintf("%s/%d", baseURL, createdTodo.Id)
		resp, err := client.Get(url)
		if err != nil {
			t.Fatalf("GET Id error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET Id status: attendu %d, obtenu %d", http.StatusOK, resp.StatusCode)
		}
	})

	// 4. DELETE
	t.Run("4. Delete Todo", func(t *testing.T) {
		url := fmt.Sprintf("%s/%d", baseURL, createdTodo.Id)
		req, _ := http.NewRequest(http.MethodDelete, url, nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("DELETE error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("DELETE status: attendu %d, obtenu %d", http.StatusOK, resp.StatusCode)
		}
	})

	// 5. VERIFY DELETE
	t.Run("5. Verify Deletion", func(t *testing.T) {
		url := fmt.Sprintf("%s/%d", baseURL, createdTodo.Id)
		resp, err := client.Get(url)
		if err != nil {
			t.Fatalf("GET check error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("Devrait être 404 après suppression, obtenu %d", resp.StatusCode)
		}
	})
}
