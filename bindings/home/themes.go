package home

// GetChatThemes lists the chat themes, built-in and user, default first.
// Each call re-reads the user themes folder.
func (h *Home) GetChatThemes() []ChatTheme {
	return h.app.ChatThemes()
}

// ChatURLWithTheme is the Chat URL with ?theme=<name>. Empty, default,
// invalid, or unknown names give the plain Chat URL. The choice is not saved.
func (h *Home) ChatURLWithTheme(name string) string {
	return h.app.ChatURLWithTheme(name)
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
