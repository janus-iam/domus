package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestHealthEndpoints(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
	client.WithHeader("Origin", "https://example.test").GetJSON("/api/health").AssertOK().
		AssertHeader("Access-Control-Allow-Origin", "*").AssertHeaderMissing("Access-Control-Allow-Credentials").AssertJSON(map[string]string{
		"status": "ok", "framework": "laravel-go", "version": laravel.Version,
	})
	client.GetJSON("/api/missing").AssertNotFound()
}
