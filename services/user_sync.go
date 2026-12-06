package services

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrEmailConflict = errors.New("Unable to link this account. Verify your email address in Keycloak and try again.")

// SyncUser treats the subject as the identity. Email may only establish a
// link to an unlinked account when Keycloak verified it.
func SyncUser(ctx context.Context, p KeycloakProfile) (*models.User, error) {
	if p.Subject == "" {
		return nil, errSignIn
	}
	run := func(tx context.Context) (*models.User, error) { return syncUser(tx, p) }
	user, err := db.TransactionValue(ctx, run)
	if db.IsUniqueViolation(err) {
		// Another callback can create a previously absent subject or claim an
		// email between the lookup and insert. Re-evaluate the committed rows.
		user, err = db.TransactionValue(ctx, run)
		if db.IsUniqueViolation(err) {
			return nil, ErrEmailConflict
		}
	}
	return user, err
}

func syncUser(ctx context.Context, p KeycloakProfile) (*models.User, error) {
	lookup := func(column, value string, lock bool) (*models.User, error) {
		q := model.Query[models.User]().Where(column, "=", value)
		if lock {
			q = q.LockForUpdate()
		}
		user, err := q.First(ctx)
		return auth.Found(&user, err)
	}

	user, err := lookup("keycloak_id", p.Subject, true)
	if err != nil {
		return nil, err
	}
	changes := db.Values{"name": p.Name}
	if p.Email != nil && (user == nil || user.Email != *p.Email) {
		// Only lock an email owner if we might link it. Existing subjects
		// never modify the other account; a second lock could deadlock two
		// logins whose provider supplied each other's email addresses.
		owner, err := lookup("email", *p.Email, user == nil)
		if err != nil {
			return nil, err
		}
		switch {
		case owner == nil:
			changes["email"] = *p.Email
		case user == nil && owner.KeycloakID != nil && *owner.KeycloakID == p.Subject:
			// A concurrent callback just established this same link.
			user = owner
		case user == nil:
			if !p.EmailVerified || owner.KeycloakID != nil {
				return nil, ErrEmailConflict
			}
			user = owner
			changes["keycloak_id"] = p.Subject
		}
		// If another account owns the returning subject's new email, retain
		// the subject's existing local address.
	}

	if user == nil {
		email := p.Subject + "@keycloak.local"
		if p.Email != nil {
			email = *p.Email
		}
		user = &models.User{
			Name: p.Name, Email: email, KeycloakID: &p.Subject,
			Image: p.Image, PlainEmail: p.PlainEmail, Hash: p.Hash,
		}
		if p.EmailVerified {
			now := date.Now(ctx)
			user.EmailVerifiedAt = &now
		}
		return user, model.Create(ctx, user)
	}

	if p.EmailVerified && user.EmailVerifiedAt == nil {
		changes["email_verified_at"] = date.Now(ctx)
	}
	for column, value := range map[string]*string{"image": p.Image, "plain_email": p.PlainEmail, "hash": p.Hash} {
		if value != nil {
			changes[column] = *value
		}
	}
	return user, model.Update(ctx, user, changes)
}
