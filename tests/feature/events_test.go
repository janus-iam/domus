package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func eventsClient(t *testing.T, table string) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{
		"CLICKHOUSE_URL": "https://events.example.test", "CLICKHOUSE_USER": "default",
		"CLICKHOUSE_PASSWORD": "test-secret", "CLICKHOUSE_DATABASE": "keycloak_events", "CLICKHOUSE_EVENTS_TABLE": table,
	}))
}

func TestEventsBindOnlyAuthenticatedSubject(t *testing.T) {
	c := eventsClient(t, "keycloak_events.events")
	fake := httpclienttest.New(c).PreventStrayRequests().Respond("events.example.test*",
		httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			u, err := url.Parse(req.URL)
			if err != nil {
				t.Fatal(err)
			}
			sub := u.Query().Get("param_userId")
			wantLimit := map[string]string{"kc-alice": "500", "kc-bob": "1", "kc-joe": "100", "kc-jane": "100"}[sub]
			if wantLimit == "" || u.Query().Get("param_limit") != wantLimit || u.Query().Get("database") != "keycloak_events" ||
				req.Method != http.MethodPost || !req.HasHeader("Authorization", "Basic ZGVmYXVsdDp0ZXN0LXNlY3JldA==") ||
				!strings.Contains(string(req.Body), "FROM keycloak_events.events WHERE user_id = {userId:String} ORDER BY time DESC LIMIT {limit:UInt32} FORMAT JSONEachRow") {
				t.Errorf("unexpected ClickHouse query: %s %s %s", req.Method, req.URL, req.Body)
			}
			return httpclienttest.Text(fmt.Sprintf(`{"id":"evt-%s","time":"2026-12-05 20:00:00","user_id":"%s","type":"LOGIN","details":"{}","nats_seq":"12345678901234567","ingested_at":"2026-12-05 20:00:01"}`+"\n", sub, sub))
		}))
	for _, tc := range []struct{ sub, query string }{
		{"kc-alice", "?limit=501&user_id=kc-bob"}, {"kc-bob", "?limit=0"}, {"kc-joe", ""}, {"kc-jane", "?limit=bad"},
	} {
		u := c.Create(factories.User, func(user *models.User) { user.KeycloakID = &tc.sub })
		c.ActingAs(&u).Get("/events"+tc.query).AssertOK().AssertInertia("Events").
			AssertProp("keycloakUserId", tc.sub).AssertProp("table", "keycloak_events.events").
			AssertProp("rows.0.id", "evt-"+tc.sub).AssertProp("rows.0.user_id", tc.sub).
			AssertProp("rows.0.nats_seq", "12345678901234567").AssertProp("error", nil)
	}
	fake.AssertSentCount(4)
}

func TestUnlinkedAccountDoesNotQueryClickHouse(t *testing.T) {
	c := eventsClient(t, "events")
	fake := httpclienttest.New(c).PreventStrayRequests()
	user := c.Create(factories.User)
	c.ActingAs(&user).Get("/events?param_userId=anything").AssertOK().AssertInertia("Events").
		AssertProp("keycloakUserId", nil).AssertProp("rows", []any{}).AssertProp("error", nil)
	fake.AssertNothingSent()
}

func TestClickHouseFailuresDoNotLeakData(t *testing.T) {
	for _, tc := range []struct {
		name, table, body string
		status            int
	}{
		{"upstream failure", "events", "internal timeout", 502},
		{"bad response", "events", "not-json", 200},
		{"cross-user row", "events", `{"user_id":"someone-else","time":"x","ingested_at":"x","details":"{}"}`, 200},
		{"invalid table", "events;invalid", "", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := eventsClient(t, tc.table)
			fake := httpclienttest.New(c).PreventStrayRequests().Respond("events.example.test*", httpclienttest.Text(tc.body).WithStatus(tc.status))
			user := c.Create(factories.User, func(u *models.User) { u.KeycloakID = new("kc-me") })
			c.ActingAs(&user).Get("/events").AssertOK().AssertInertia("Events").AssertProp("rows", []any{}).
				AssertProp("error", "Unable to load events right now. Please try again later.")
			if tc.name == "invalid table" {
				fake.AssertNothingSent()
			} else {
				fake.AssertSentCount(1)
			}
		})
	}
}
