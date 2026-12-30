// Package theme loads OBS chat themes and font folders and renders them
// as CSS. It has no HTTP and no Wails code; internal/obs serves its output.
//
// # Sources
//
// A [Store] reads an ordered list of [io/fs.FS] sources. The first source
// that has a file wins, so the user config folder goes before the built-in
// set. Inside each source the layout is:
//
//	themes/<name>.json
//	fonts/<family-slug>/font.css
//	fonts/<family-slug>/<file>.woff2 (or .woff, .ttf, .otf)
//
// Theme names, family slugs, and file names must pass [ValidName].
// [Slug] turns a family name into its folder name.
// [CheckNames] lists user files and folders whose names the store skips.
//
// # Theme file
//
// One JSON file is one theme for one canvas size. Unknown keys are
// ignored. Missing or empty keys take the value from [Default]. Sizes and
// radii given as JSON numbers are pixels; strings are used as written.
// Every value is checked before it reaches CSS; see [ErrInvalidValue].
//
//	{
//	  "fonts": {
//	    "username": {"family": "Manrope", "weight": 700},
//	    "message":  {"family": "Manrope", "weight": 500},
//	    "badge":    {"family": "Manrope", "weight": 700,
//	                 "letter_spacing": "0.08em", "transform": "uppercase"}
//	  },
//	  "sizes": {"message": 22, "username": 22, "badge": 15,
//	            "line_height": 1.4, "message_gap": 10,
//	            "badge_padding": "2px 8px", "badge_radius": 6},
//	  "colors": {
//	    "message": "#f5ece0",
//	    "usernames": ["#f2a541", "#ffcf8a"],
//	    "roles": {
//	      "owner":     {"name": "#f2a541", "badge_bg": "#f2a541", "badge_text": "#1a0f06"},
//	      "moderator": {"name": "#ffcf8a", "badge_bg": "#3a2a1e", "badge_text": "#ffcf8a"}
//	    }
//	  },
//	  "row": {"background": "transparent", "padding": 0, "radius": 0},
//	  "avatar": false,
//	  "effects": {"text_shadow": "0 2px 6px rgba(0, 0, 0, 0.6)",
//	              "enter": "slideDown 0.3s ease", "expire_seconds": 90},
//	  "page": {"background": "#18181b", "transparent": true}
//	}
//
// effects.enter is a CSS animation shorthand; its keyframe name must exist
// in chat.html. Keyframes there:
//
//	slideDown  fade in, slide down 10px (default: "slideDown 0.3s ease")
//	slideUp    fade in, slide up 8px (e.g. "slideUp 0.2s ease-out")
//	fadeIn     fade in only
//
// "none" turns the enter animation off.
//
// effects.expire_seconds 0 means rows never expire. Above 0, each row
// fades out over 400ms after that many seconds and is then removed.
//
// page.transparent true drops the page background, so OBS shows the
// scene below. page.background is the opaque page color. The chat URL
// query transparent=1 or transparent=0 overrides page.transparent.
//
// colors.usernames is a list. The chat page picks one entry per viewer by
// a stable hash of the author name, so one viewer keeps one color. Owner
// and moderator name colors win over the list.
//
// # CSS output
//
// [Theme.CSS] writes one @import per used font family that has a folder,
// then one :root rule. Each variable name is the JSON path with dots and
// underscores turned into dashes, prefixed with --chat-:
//
//	--chat-fonts-username-family       font-family list, e.g. 'Inter', -apple-system, sans-serif,
//	                                   'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji'
//	--chat-fonts-username-weight
//	--chat-fonts-message-family
//	--chat-fonts-message-weight
//	--chat-fonts-badge-family
//	--chat-fonts-badge-weight
//	--chat-fonts-badge-letter-spacing
//	--chat-fonts-badge-transform
//	--chat-sizes-message
//	--chat-sizes-username
//	--chat-sizes-badge
//	--chat-sizes-line-height
//	--chat-sizes-message-gap
//	--chat-sizes-badge-padding
//	--chat-sizes-badge-radius
//	--chat-colors-message
//	--chat-colors-usernames            comma-separated list for the name hash
//	--chat-colors-usernames-first      first list entry, for a single name color
//	--chat-colors-roles-owner-name
//	--chat-colors-roles-owner-badge-bg
//	--chat-colors-roles-owner-badge-text
//	--chat-colors-roles-moderator-name
//	--chat-colors-roles-moderator-badge-bg
//	--chat-colors-roles-moderator-badge-text
//	--chat-row-background
//	--chat-row-padding
//	--chat-row-radius
//	--chat-avatar-display              block or none
//	--chat-effects-text-shadow
//	--chat-effects-enter
//	--chat-effects-expire-seconds      unitless number, 0 = off
//	--chat-page-background             opaque page color
//	--chat-page-fill                   page background: transparent, or page.background
//
// Every family variable lists the theme family, then -apple-system and
// sans-serif for text, then the color emoji fonts. Emoji glyphs are not in
// theme fonts, so they fall back to the system color emoji font, then to
// the built-in [EmojiFamily], which every theme imports.
//
// [Default] values match the chat page look before themes existed.
package theme
