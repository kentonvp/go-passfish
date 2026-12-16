package cmd

import (
	"passfish/internal/ui"
	"passfish/internal/vault"
)

// loginRows turns logins into picker rows, keeping their order.
func loginRows(logins []vault.Login) []ui.Row {
	rows := make([]ui.Row, 0, len(logins))
	for _, login := range logins {
		rows = append(rows, ui.Row{
			Title:  login.Title,
			Detail: login.Username,
			Meta:   ui.Ago(login.LastUsed),
		})
	}
	return rows
}
