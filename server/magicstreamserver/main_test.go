package main_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	main "github.com/gauravjain98/magicStreamLearning/server/magicstreamserver"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func GetTestUserToken(t *testing.T, router *gin.Engine, role string) string {
	t.Helper()

	roleUserMap := map[string]struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{
		"ADMIN": {
			Email:    "bobjones@hotmail.com",
			Password: "Password1!",
		},
		"USER": {
			Email:    "craigdenton@hotmail.com",
			Password: "Password1!",
		},
	}
	user, err := json.Marshal(roleUserMap[strings.ToUpper(role)])
	if err != nil {
		t.Fatalf("failed to parse user object")
	}
	req := httptest.NewRequest(
		http.MethodPost,
		"/login/",
		strings.NewReader(string(user)),
	)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login failed, got %d: %s", w.Code, w.Body.String())
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to parse login response: %v", err)
	}

	token, ok := body["token"].(string)
	if !ok || token == "" {
		t.Fatalf("token missing from response: %s", w.Body.String())
	}

	return token

}

var testClient *mongo.Client

func TestMain(m *testing.M) {
	testClient := database.Connect()
	code := m.Run()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	defer testClient.Disconnect(ctx)

	os.Exit(code)
}

func TestAdminReviewUpdateIntegrationAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := main.SetupRouter(testClient)

	tests := []struct {
		role string
		code int
	}{
		{
			role: "ADMIN",
			code: http.StatusOK,
		},
		{
			role: "USER",
			code: http.StatusUnauthorized,
		},
	}
	for _, test := range tests {
		testUserToken := GetTestUserToken(t, router, test.role)
		req := httptest.NewRequest(
			http.MethodPatch,
			"/movie/tt0111161",
			strings.NewReader(`{"admin_review":"great movie"}`),
		)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+testUserToken)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != test.code {
			t.Fatalf("expected %d, got %d: %s", test.code, w.Code, w.Body.String())
		}

	}
}
