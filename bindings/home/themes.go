package home

// GetChatThemes lists the chat themes, built-in and user, default first.
// Each call re-reads the user themes folder.
func (h *Home) GetChatThemes() []ChatTheme {
	return h.app.ChatThemes()
}

// ChatURLWithTheme is the Chat URL with ?theme=<name>. Empty, default,
// invalid, or unknown names give the plain Chat URL.
func (h *Home) ChatURLWithTheme(name string) string {
	return h.app.ChatURLWithTheme(name)
}

// GetChatTheme is the saved chat theme, resolved against the current list.
// A saved theme whose file is gone gives "default". The saved name is kept.
func (h *Home) GetChatTheme() string {
	return h.app.ChatTheme()
}

// SetChatTheme saves name as the chat theme in config.json.
// Only this field changes. Invalid or unknown names return an error.
func (h *Home) SetChatTheme(name string) error {
	return h.app.SetChatTheme(name)
}

// OpenThemesFolder creates the user themes folder if needed and opens it
// in the OS file manager. It does not wait for the file manager.
func (h *Home) OpenThemesFolder() error {
	dir, err := h.app.ThemesFolder()
	if err != nil {
		return err
	}
	return openFolder(dir)
}
