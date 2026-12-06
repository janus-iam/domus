package services

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/httpclient"
)

type ClickHouse struct {
	URL, Database, Table, User, Password string
}

type KeycloakEvent struct {
	ID         *string        `json:"id"`
	Time       *string        `json:"time"`
	Type       *string        `json:"type"`
	RealmID    *string        `json:"realm_id"`
	RealmName  *string        `json:"realm_name"`
	ClientID   *string        `json:"client_id"`
	UserID     *string        `json:"user_id"`
	SessionID  *string        `json:"session_id"`
	IPAddress  *string        `json:"ip_address"`
	Error      *string        `json:"error"`
	Details    *string        `json:"details"`
	NATSSeq    jsontext.Value `json:"nats_seq"`
	IngestedAt *string        `json:"ingested_at"`
}

// The table is the only part interpolated into SQL. Accept one identifier,
// optionally qualified by a database name; bind all user data separately.
var tableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)

func (c ClickHouse) Events(ctx context.Context, subject string, limit uint32) ([]KeycloakEvent, error) {
	rows := []KeycloakEvent{}
	if subject == "" {
		return rows, nil
	}
	if !tableName.MatchString(c.Table) {
		return nil, errors.New("invalid ClickHouse events table")
	}
	sql := "SELECT id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details, nats_seq, ingested_at FROM " + c.Table +
		" WHERE user_id = {userId:String} ORDER BY time DESC LIMIT {limit:UInt32} FORMAT JSONEachRow"
	query := httpclient.Body([]byte(sql), "text/plain; charset=utf-8").Query(url.Values{
		"database": {c.Database}, "param_userId": {subject}, "param_limit": {strconv.FormatUint(uint64(max(1, min(500, limit))), 10)},
	})
	if c.User != "" {
		query = query.BasicAuth(c.User, c.Password)
	}
	res, err := query.EnsureSuccessful().Post(ctx, strings.TrimRight(c.URL, "/"))
	if err != nil {
		return nil, err
	}
	for line := range bytes.Lines(res.Body) {
		if line = bytes.TrimSpace(line); len(line) == 0 {
			continue
		}
		var row KeycloakEvent
		if err := json.Unmarshal(line, &row); err != nil {
			return nil, err
		}
		if row.UserID == nil || *row.UserID != subject || row.Time == nil || row.IngestedAt == nil || row.Details == nil {
			return nil, errors.New("invalid or unscoped ClickHouse event")
		}
		rows = append(rows, row)
	}
	return rows, nil
}
