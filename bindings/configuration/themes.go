package configuration

// GetChatThemes lists the chat themes, built-in and user, default first.
// Each call re-reads the user themes folder.
func (c *Configuration) GetChatThemes() []ChatTheme {
	return c.app.ChatThemes()
}

// OpenThemesFolder creates the user themes folder if needed and opens it
// in the OS file manager. It does not wait for the file manager.
func (c *Configuration) OpenThemesFolder() error {
	dir, err := c.app.ThemesFolder()
	if err != nil {
		return err
	}
	return openFolder(dir)
}
