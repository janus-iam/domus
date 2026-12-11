package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"app/services"
)

func TestKeycloakAdminUpdatesPictureWithServiceAccount(t *testing.T) {
	var updated map[string][]string
	mux := http.NewServeMux()
	mux.HandleFunc("POST /realms/master/protocol/openid-connect/token", func(w http.ResponseWriter, r *http.Request) {
		id, secret, _ := r.BasicAuth()
		if r.FormValue("grant_type") != "client_credentials" || id != "domus-admin" || secret != "secret" {
			t.Errorf("token request %v as %q", r.Form, id)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"access_token": "admin-token", "token_type": "Bearer"})
	})
	mux.HandleFunc("GET /admin/realms/dev/users/kc-sub", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer admin-token" {
			t.Errorf("authorization %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"id": "kc-sub", "attributes": map[string][]string{"hash": {"abc"}}})
	})
	mux.HandleFunc("PUT /admin/realms/dev/users/kc-sub", func(w http.ResponseWriter, r *http.Request) {
		var user struct {
			Attributes map[string][]string `json:"attributes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			t.Fatal(err)
		}
		updated = user.Attributes
		w.WriteHeader(http.StatusNoContent)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	admin := services.NewKeycloakAdmin(server.URL+"/realms/dev/", "domus-admin", "secret", "master")
	if err := admin.UpdatePicture(context.Background(), "kc-sub", "7.jpg?v=1"); err != nil {
		t.Fatal(err)
	}
	if got := updated["picture"]; len(got) != 1 || got[0] != "7.jpg?v=1" || updated["hash"][0] != "abc" {
		t.Fatalf("updated attributes %v", updated)
	}
}

func TestKeycloakAdminIsUnavailableWithoutServiceAccount(t *testing.T) {
	admin := services.NewKeycloakAdmin("https://auth.example.test/realms/dev", "", "", "")
	if err := admin.UpdatePicture(context.Background(), "kc-sub", "7.jpg"); err == nil {
		t.Fatal("expected an error without admin credentials")
	}
}
