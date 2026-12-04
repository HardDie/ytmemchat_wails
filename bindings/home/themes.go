package home

// ChatURLWithTheme is the Chat URL with ?theme=<name>. Empty, default,
// invalid, or unknown names give the plain Chat URL.
func (h *Home) ChatURLWithTheme(name string) string {
	return h.app.ChatURLWithTheme(name)
}

// GetChatTheme is the saved chat theme, resolved against the current list.
// A saved theme whose file is gone gives "default". The saved name is kept.
// The theme is picked and saved in the Configuration pane.
func (h *Home) GetChatTheme() string {
	return h.app.ChatTheme()
}
