package vault

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func addLogin(t *testing.T, v *Vault, title string) {
	t.Helper()
	if err := v.Add(title, "user-"+title, "password-"+title); err != nil {
		t.Fatal(err)
	}
}

func setLastUsed(t *testing.T, v *Vault, title string, at time.Time) {
	t.Helper()
	if _, err := v.db.Conn.Exec(`update credentials set last_accessed = ? where title = ?`, at, title); err != nil {
		t.Fatal(err)
	}
}

func day(year int) time.Time {
	return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
}

func TestAddAndRevealRequireUnlock(t *testing.T) {
	v := newTestVault(t)
	if err := v.Initialize(testPassphrase); err != nil {
		t.Fatal(err)
	}

	if err := v.Add("github", "mockuser", "hunter22"); !errors.Is(err, ErrLocked) {
		t.Errorf("Add() before Unlock = %v, want ErrLocked", err)
	}
	if _, _, err := v.Reveal("github"); !errors.Is(err, ErrLocked) {
		t.Errorf("Reveal() before Unlock = %v, want ErrLocked", err)
	}
}

func TestRevealReturnsAddedLogin(t *testing.T) {
	v := newUnlockedVault(t)
	if err := v.Add("github", "mockuser", "s3cret pass"); err != nil {
		t.Fatal(err)
	}

	login, password, err := v.Reveal("github")

	if err != nil {
		t.Fatal(err)
	}
	if password != "s3cret pass" {
		t.Errorf("password = %q, want %q", password, "s3cret pass")
	}
	if login.Title != "github" || login.Username != "mockuser" {
		t.Errorf("login = %+v, want github / mockuser", login)
	}
}

func TestAddStoresPasswordEncrypted(t *testing.T) {
	v := newUnlockedVault(t)
	if err := v.Add("github", "mockuser", "s3cret pass"); err != nil {
		t.Fatal(err)
	}

	var stored string
	if err := v.db.Conn.QueryRow(`select password from credentials where title = ?`, "github").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, "s3cret pass") {
		t.Errorf("stored password contains the plaintext: %q", stored)
	}
}

func TestAddRejectsDuplicateTitle(t *testing.T) {
	v := newUnlockedVault(t)
	addLogin(t, v, "github")

	if err := v.Add("github", "someone-else", "other-password"); !errors.Is(err, ErrExists) {
		t.Fatalf("Add() of an existing title = %v, want ErrExists", err)
	}

	login, password, err := v.Reveal("github")
	if err != nil {
		t.Fatal(err)
	}
	if login.Username != "user-github" || password != "password-github" {
		t.Errorf("existing login changed to %+v / %q", login, password)
	}
}

func TestRevealRecordsAccess(t *testing.T) {
	v := newUnlockedVault(t)
	addLogin(t, v, "github")
	setLastUsed(t, v, "github", day(2020))

	if _, _, err := v.Reveal("github"); err != nil {
		t.Fatal(err)
	}

	login, err := v.Find("github")
	if err != nil {
		t.Fatal(err)
	}
	if !login.LastUsed.After(day(2020)) {
		t.Errorf("LastUsed = %v, want after %v", login.LastUsed, day(2020))
	}
}

func TestMissingLoginIsNotFound(t *testing.T) {
	v := newUnlockedVault(t)

	if _, err := v.Find("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Find() = %v, want ErrNotFound", err)
	}
	if _, _, err := v.Reveal("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Reveal() = %v, want ErrNotFound", err)
	}
	if err := v.Remove("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Remove() = %v, want ErrNotFound", err)
	}
}

func TestRemoveDeletesLogin(t *testing.T) {
	v := newUnlockedVault(t)
	addLogin(t, v, "github")

	if err := v.Remove("github"); err != nil {
		t.Fatal(err)
	}

	if _, err := v.Find("github"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Find() after Remove = %v, want ErrNotFound", err)
	}
}

func TestLoginsMostRecentlyUsedFirst(t *testing.T) {
	v := newUnlockedVault(t)
	for _, title := range []string{"aws-prod", "github", "gitlab"} {
		addLogin(t, v, title)
	}
	setLastUsed(t, v, "aws-prod", day(2024))
	setLastUsed(t, v, "github", day(2026))
	setLastUsed(t, v, "gitlab", day(2025))

	logins, err := v.Logins()
	if err != nil {
		t.Fatal(err)
	}

	var titles []string
	for _, login := range logins {
		titles = append(titles, login.Title)
	}
	if want := []string{"github", "gitlab", "aws-prod"}; !slices.Equal(titles, want) {
		t.Errorf("Logins() titles = %v, want %v", titles, want)
	}
}

func TestLoginsOfEmptyVault(t *testing.T) {
	v := newTestVault(t)

	logins, err := v.Logins()

	if err != nil || len(logins) != 0 {
		t.Errorf("Logins() = %v, %v; want empty, nil", logins, err)
	}
}

func TestSearchRanksClosestFirst(t *testing.T) {
	v := newUnlockedVault(t)
	for _, title := range []string{"aws-prod", "github", "gitlab"} {
		addLogin(t, v, title)
	}

	matches, err := v.Search("githb", 2)

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"github", "gitlab"}; !slices.Equal(matches, want) {
		t.Errorf("Search() = %v, want %v", matches, want)
	}
}

func TestAddRejectsEmptyValues(t *testing.T) {
	v := newUnlockedVault(t)
	for _, args := range [][3]string{{"", "user", "pw"}, {"github", "", "pw"}, {"github", "user", ""}} {
		if err := v.Add(args[0], args[1], args[2]); !errors.Is(err, ErrEmpty) {
			t.Errorf("Add(%q, %q, %q) = %v, want ErrEmpty", args[0], args[1], args[2], err)
		}
	}
}
