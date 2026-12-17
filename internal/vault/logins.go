package vault

import (
	"database/sql"
	"errors"
	"passfish/internal/models"
	"passfish/internal/passwords"
	"passfish/internal/stringutils"
	"slices"
	"time"
)

type Login struct {
	Title    string
	Username string
	LastUsed time.Time
}

func (v *Vault) Find(title string) (Login, error) {
	cred, err := v.lookup(title)
	if err != nil {
		return Login{}, err
	}
	return toLogin(cred), nil
}

// Logins returns every login, most recently used first.
func (v *Vault) Logins() ([]Login, error) {
	titles, err := v.db.GetTitles()
	if err != nil {
		return nil, err
	}

	logins := make([]Login, 0, len(titles))
	for _, title := range titles {
		login, err := v.Find(title)
		if err != nil {
			return nil, err
		}
		logins = append(logins, login)
	}

	slices.SortStableFunc(logins, func(a, b Login) int {
		return b.LastUsed.Compare(a.LastUsed)
	})
	return logins, nil
}

// Search returns up to n login titles, closest to query first.
func (v *Vault) Search(query string, n int) ([]string, error) {
	titles, err := v.db.GetTitles()
	if err != nil {
		return nil, err
	}
	return stringutils.FindTopMatches(titles, query, n), nil
}

func (v *Vault) Add(title, username, password string) error {
	if v.key == nil {
		return ErrLocked
	}
	for _, value := range []string{title, username, password} {
		if err := ValidateRequired(value); err != nil {
			return err
		}
	}
	_, err := v.lookup(title)
	if err == nil {
		return ErrExists
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	return v.db.InsertCredentials(models.BaseCredentials{
		Title:    title,
		Username: username,
		Password: passwords.Encrypt(password, v.key),
	})
}

// Reveal decrypts the login's password and records the access.
func (v *Vault) Reveal(title string) (Login, string, error) {
	if v.key == nil {
		return Login{}, "", ErrLocked
	}
	cred, err := v.lookup(title)
	if err != nil {
		return Login{}, "", err
	}
	password, err := cred.DecryptPassword(v.key)
	if err != nil {
		return Login{}, "", err
	}

	// Failing to record the access, as on a read-only vault, must not keep the
	// user from their password.
	_ = v.db.MarkAccessed(title)
	return toLogin(cred), password, nil
}

func (v *Vault) Remove(title string) error {
	if _, err := v.lookup(title); err != nil {
		return err
	}
	return v.db.DeleteCredentials(title)
}

func (v *Vault) lookup(title string) (*models.Credentials, error) {
	cred, err := v.db.GetCredentials(title)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return cred, err
}

func toLogin(cred *models.Credentials) Login {
	return Login{
		Title:    cred.Base.Title,
		Username: cred.Base.Username,
		LastUsed: cred.LastAccessed,
	}
}
