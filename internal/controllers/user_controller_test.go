package controllers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/judasangel/user-api/internal/controllers"
	"github.com/judasangel/user-api/internal/models"
	"github.com/judasangel/user-api/internal/repository"
)

const validUser = `{"name":"Ana","surname":"García","email":"ana@example.com"}`

// newTestRouter builds the user endpoints on a fresh in-memory repository.
// Rate limiting is not applied here, so the tests are not blocked by it.
func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	uc := controllers.NewUserController(repository.NewMemoryUserRepository())
	router := gin.New()
	router.GET("/users", uc.GetUsers)
	router.GET("/users/:id", uc.GetUser)
	router.POST("/users", uc.CreateUser)
	router.PUT("/users/:id", uc.UpdateUser)
	router.DELETE("/users/:id", uc.DeleteUser)
	return router
}

// send performs a request against the router and returns the recorded response.
func send(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// decode parses the JSON body of a response into v.
func decode(t *testing.T, w *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatalf("invalid JSON response %q: %v", w.Body.String(), err)
	}
}

// TestUserEndpoints_StatusCodes checks the HTTP status for each endpoint and case.
// Every case gets its own router, so the cases do not affect each other.
func TestUserEndpoints_StatusCodes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{"create valid user", http.MethodPost, "/users", validUser, http.StatusCreated},
		{"create without email", http.MethodPost, "/users", `{"name":"Ana","surname":"García"}`, http.StatusBadRequest},
		{"create with invalid email", http.MethodPost, "/users", `{"name":"Ana","surname":"García","email":"no-es-email"}`, http.StatusBadRequest},
		{"get unknown user", http.MethodGet, "/users/99", "", http.StatusNotFound},
		{"get with non-numeric id", http.MethodGet, "/users/abc", "", http.StatusBadRequest},
		{"update unknown user", http.MethodPut, "/users/99", validUser, http.StatusNotFound},
		{"delete unknown user", http.MethodDelete, "/users/99", "", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newTestRouter()

			w := send(router, tt.method, tt.path, tt.body)
			if w.Code != tt.want {
				t.Errorf("expected status %d, got %d (body: %s)", tt.want, w.Code, w.Body.String())
			}
		})
	}
}

// TestCreateThenGet checks that a created user can be read back unchanged.
func TestCreateThenGet(t *testing.T) {
	router := newTestRouter()

	var created models.User
	decode(t, send(router, http.MethodPost, "/users", validUser), &created)

	var got models.User
	decode(t, send(router, http.MethodGet, "/users/1", ""), &got)

	if got != created {
		t.Errorf("expected %+v, got %+v", created, got)
	}
}

// TestUpdateChangesUser checks that PUT replaces the stored data.
func TestUpdateChangesUser(t *testing.T) {
	router := newTestRouter()
	send(router, http.MethodPost, "/users", validUser)

	w := send(router, http.MethodPut, "/users/1",
		`{"name":"Ana","surname":"López","email":"ana@example.com"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var updated models.User
	decode(t, w, &updated)
	if updated.ID != 1 || updated.Surname != "López" {
		t.Errorf("unexpected user after update: %+v", updated)
	}
}

// TestDeleteRemovesUser checks that a deleted user can no longer be read.
func TestDeleteRemovesUser(t *testing.T) {
	router := newTestRouter()
	send(router, http.MethodPost, "/users", validUser)

	if w := send(router, http.MethodDelete, "/users/1", ""); w.Code != http.StatusNoContent {
		t.Fatalf("expected status %d on delete, got %d", http.StatusNoContent, w.Code)
	}
	if w := send(router, http.MethodGet, "/users/1", ""); w.Code != http.StatusNotFound {
		t.Errorf("expected status %d after delete, got %d", http.StatusNotFound, w.Code)
	}
}

// TestGetUsersReturnsAll checks that the list endpoint returns every stored user.
func TestGetUsersReturnsAll(t *testing.T) {
	router := newTestRouter()
	send(router, http.MethodPost, "/users", validUser)
	send(router, http.MethodPost, "/users", `{"name":"Luis","surname":"Pérez","email":"luis@example.com"}`)

	var users []models.User
	decode(t, send(router, http.MethodGet, "/users", ""), &users)

	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}
