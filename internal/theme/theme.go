package theme

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ErrInvalidValue is wrapped by [Store.Theme] when a theme value is not
// safe to place in CSS or has the wrong shape.
var ErrInvalidValue = errors.New("theme: invalid value")

// Value is one CSS value from a theme file. In JSON it is a string or a
// number; a number keeps its literal text (for example 700 or 1.4).
type Value string

// UnmarshalJSON accepts a JSON string or number.
func (v *Value) UnmarshalJSON(b []byte) error {
	return decodeValue(b, (*string)(v), "")
}

// Length is a CSS length from a theme file. In JSON it is a string used as
// written, or a number taken as pixels (6 becomes "6px").
type Length string

// UnmarshalJSON accepts a JSON string or a number of pixels.
func (l *Length) UnmarshalJSON(b []byte) error {
	return decodeValue(b, (*string)(l), "px")
}

func decodeValue(b []byte, dst *string, unit string) error {
	b = bytes.TrimSpace(b)
	if string(b) == "null" {
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, dst)
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("want string or number: %w", err)
	}
	*dst = n.String() + unit
	return nil
}

// Font is one font slot: a family name and a CSS font-weight.
type Font struct {
	// Family is a font family name such as "Manrope".
	Family string `json:"family"`
	// Weight is a CSS font-weight such as 700.
	Weight Value `json:"weight"`
}

// BadgeFont is the badge font slot with badge-only text settings.
type BadgeFont struct {
	Font
	// LetterSpacing is a CSS letter-spacing such as "0.08em".
	LetterSpacing Value `json:"letter_spacing"`
	// Transform is a CSS text-transform such as "uppercase".
	Transform Value `json:"transform"`
}

// Fonts groups the font slots under the "fonts" key.
type Fonts struct {
	// Username styles author names.
	Username Font `json:"username"`
	// Message styles message text.
	Message Font `json:"message"`
	// Badge styles role badges.
	Badge BadgeFont `json:"badge"`
}

// Sizes groups lengths under the "sizes" key.
type Sizes struct {
	// Message is the message font size.
	Message Length `json:"message"`
	// Username is the author name font size.
	Username Length `json:"username"`
	// Badge is the badge font size.
	Badge Length `json:"badge"`
	// LineHeight is a CSS line-height; a number stays unitless.
	LineHeight Value `json:"line_height"`
	// MessageGap is the space between rows.
	MessageGap Length `json:"message_gap"`
	// BadgePadding is the badge CSS padding.
	BadgePadding Length `json:"badge_padding"`
	// BadgeRadius is the badge border radius.
	BadgeRadius Length `json:"badge_radius"`
}

// Role holds the colors for one chat role.
type Role struct {
	// Name is the author name color.
	Name Value `json:"name"`
	// BadgeBg is the badge background.
	BadgeBg Value `json:"badge_bg"`
	// BadgeText is the badge text color.
	BadgeText Value `json:"badge_text"`
}

// Roles groups role colors under "colors.roles".
type Roles struct {
	// Owner is the channel owner.
	Owner Role `json:"owner"`
	// Moderator is a chat moderator.
	Moderator Role `json:"moderator"`
}

// Colors groups colors under the "colors" key.
type Colors struct {
	// Message is the message text color.
	Message Value `json:"message"`
	// Usernames is the author name palette, picked by a hash of the name.
	Usernames []Value `json:"usernames"`
	// Roles holds owner and moderator colors.
	Roles Roles `json:"roles"`
}

// Row styles one chat row under the "row" key.
type Row struct {
	// Background is a CSS background; "transparent" turns it off.
	Background Value `json:"background"`
	// Padding is the row CSS padding.
	Padding Length `json:"padding"`
	// Radius is the row border radius.
	Radius Length `json:"radius"`
}

// Page styles the page behind the rows under the "page" key.
type Page struct {
	// Background is the page CSS background color when it is opaque.
	Background Value `json:"background"`
	// Transparent drops the page background so OBS shows what is below.
	Transparent bool `json:"transparent"`
}

// Effects groups motion and shadow under the "effects" key.
type Effects struct {
	// TextShadow is a CSS text-shadow, or "none".
	TextShadow Value `json:"text_shadow"`
	// Enter is a CSS animation shorthand for new rows.
	Enter Value `json:"enter"`
	// ExpireSeconds fades rows out after this many seconds; 0 is off.
	ExpireSeconds float64 `json:"expire_seconds"`
}

// Theme is one parsed theme file with defaults filled in.
type Theme struct {
	// Name is the file name without ".json". It is not read from JSON.
	Name string `json:"-"`
	// Fonts holds the font slots.
	Fonts Fonts `json:"fonts"`
	// Sizes holds font sizes and spacing.
	Sizes Sizes `json:"sizes"`
	// Colors holds text and role colors.
	Colors Colors `json:"colors"`
	// Row styles one chat row.
	Row Row `json:"row"`
	// Avatar shows the author picture when true.
	Avatar bool `json:"avatar"`
	// Effects holds shadow and animation settings.
	Effects Effects `json:"effects"`
	// Page styles the page background.
	Page Page `json:"page"`
}

// DefaultName is the name of the theme that matches the classic look.
const DefaultName = "default"

// Default returns a fresh copy of the built-in default theme. Its values
// match the chat page look before themes existed.
func Default() *Theme {
	return &Theme{
		Name: DefaultName,
		Fonts: Fonts{
			Username: Font{Family: "Inter", Weight: "700"},
			Message:  Font{Family: "Inter", Weight: "400"},
			Badge: BadgeFont{
				Font:          Font{Family: "Inter", Weight: "400"},
				LetterSpacing: "normal",
				Transform:     "uppercase",
			},
		},
		Sizes: Sizes{
			Message:      "16px",
			Username:     "16px",
			Badge:        "0.7em",
			LineHeight:   "normal",
			MessageGap:   "12px",
			BadgePadding: "2px 5px",
			BadgeRadius:  "4px",
		},
		Colors: Colors{
			Message:   "#efeff1",
			Usernames: []Value{"#9147ff"},
			Roles: Roles{
				Owner:     Role{Name: "#9147ff", BadgeBg: "#ffd700", BadgeText: "#000000"},
				Moderator: Role{Name: "#9147ff", BadgeBg: "#e91916", BadgeText: "#efeff1"},
			},
		},
		Row: Row{
			Background: "rgba(255, 255, 255, 0.2)",
			Padding:    "8px",
			Radius:     "6px",
		},
		Avatar: true,
		Effects: Effects{
			TextShadow:    "none",
			Enter:         "slideDown 0.3s ease",
			ExpireSeconds: 0,
		},
		Page: Page{Background: "#18181b"},
	}
}

// Parse decodes a theme file over [Default], fills empty values from it,
// and checks every value. name must pass [ValidName].
func Parse(name string, data []byte) (*Theme, error) {
	if !ValidName(name) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidName, name)
	}
	t := Default()
	t.Colors.Usernames = nil
	if err := json.Unmarshal(data, t); err != nil {
		return nil, fmt.Errorf("theme %q: %w", name, err)
	}
	t.Name = name
	if err := t.fill(Default()); err != nil {
		return nil, fmt.Errorf("theme %q: %w", name, err)
	}
	return t, nil
}

// field is one string-valued theme setting with its CSS variable name.
type field struct {
	css string
	v   *string
}

// fields lists every plain value with its variable name, in output order.
func (t *Theme) fields() []field {
	s := func(v *Value) *string { return (*string)(v) }
	l := func(v *Length) *string { return (*string)(v) }
	f, z, c := &t.Fonts, &t.Sizes, &t.Colors
	return []field{
		{"fonts-username-weight", s(&f.Username.Weight)},
		{"fonts-message-weight", s(&f.Message.Weight)},
		{"fonts-badge-weight", s(&f.Badge.Weight)},
		{"fonts-badge-letter-spacing", s(&f.Badge.LetterSpacing)},
		{"fonts-badge-transform", s(&f.Badge.Transform)},
		{"sizes-message", l(&z.Message)},
		{"sizes-username", l(&z.Username)},
		{"sizes-badge", l(&z.Badge)},
		{"sizes-line-height", s(&z.LineHeight)},
		{"sizes-message-gap", l(&z.MessageGap)},
		{"sizes-badge-padding", l(&z.BadgePadding)},
		{"sizes-badge-radius", l(&z.BadgeRadius)},
		{"colors-message", s(&c.Message)},
		{"colors-roles-owner-name", s(&c.Roles.Owner.Name)},
		{"colors-roles-owner-badge-bg", s(&c.Roles.Owner.BadgeBg)},
		{"colors-roles-owner-badge-text", s(&c.Roles.Owner.BadgeText)},
		{"colors-roles-moderator-name", s(&c.Roles.Moderator.Name)},
		{"colors-roles-moderator-badge-bg", s(&c.Roles.Moderator.BadgeBg)},
		{"colors-roles-moderator-badge-text", s(&c.Roles.Moderator.BadgeText)},
		{"row-background", s(&t.Row.Background)},
		{"row-padding", l(&t.Row.Padding)},
		{"row-radius", l(&t.Row.Radius)},
		{"effects-text-shadow", s(&t.Effects.TextShadow)},
		{"effects-enter", s(&t.Effects.Enter)},
		{"page-background", s(&t.Page.Background)},
	}
}

// families lists the font family slots with their variable names.
func (t *Theme) families() []field {
	return []field{
		{"fonts-username-family", &t.Fonts.Username.Family},
		{"fonts-message-family", &t.Fonts.Message.Family},
		{"fonts-badge-family", &t.Fonts.Badge.Family},
	}
}

// familyFallback follows the theme family in every font-family variable.
// The system UI font and sans-serif cover missing text glyphs; the color
// emoji fonts come last so emoji render in color on macOS, Windows, and
// Linux. Chrome keeps walking the list after sans-serif for a glyph that
// font lacks. The last one, [EmojiFamily], ships with the app.
const familyFallback = "-apple-system, sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', '" + EmojiFamily + "'"

// EmojiFamily is the built-in color emoji font. Every theme imports it, so
// emoji render even when the system has no emoji font.
const EmojiFamily = "Noto Color Emoji"

var familyRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _-]{0,63}$`)

// fill copies empty values from def and checks every value.
func (t *Theme) fill(def *Theme) error {
	pairs := [][2][]field{{t.fields(), def.fields()}, {t.families(), def.families()}}
	for gi, p := range pairs {
		for i, f := range p[0] {
			*f.v = strings.TrimSpace(*f.v)
			if *f.v == "" {
				*f.v = *p[1][i].v
			}
			if gi == 1 && !familyRe.MatchString(*f.v) {
				return fmt.Errorf("%w: %s = %q", ErrInvalidValue, f.css, *f.v)
			}
			if err := checkValue(f.css, *f.v); err != nil {
				return err
			}
		}
	}
	var names []Value
	for _, v := range t.Colors.Usernames {
		if v = Value(strings.TrimSpace(string(v))); v == "" {
			continue
		}
		if strings.Contains(string(v), ",") {
			return fmt.Errorf("%w: colors-usernames = %q", ErrInvalidValue, v)
		}
		if err := checkValue("colors-usernames", string(v)); err != nil {
			return err
		}
		names = append(names, v)
	}
	if len(names) == 0 {
		names = def.Colors.Usernames
	}
	t.Colors.Usernames = names
	if t.Effects.ExpireSeconds < 0 {
		return fmt.Errorf("%w: effects-expire-seconds = %v", ErrInvalidValue, t.Effects.ExpireSeconds)
	}
	return nil
}

// checkValue rejects text that could leave a CSS declaration or load a
// resource: ; { } < \ url( and line breaks.
func checkValue(name, v string) error {
	if strings.ContainsAny(v, ";{}<\\\r\n") || strings.Contains(strings.ToLower(v), "url(") {
		return fmt.Errorf("%w: %s = %q", ErrInvalidValue, name, v)
	}
	return nil
}

// CSS renders the theme as a stylesheet. fontURL maps a family name to the
// URL of its font.css; it returns "" when the family has no folder, and
// then no @import is written for it. fontURL may be nil. Each family is
// imported once, and [EmojiFamily] is always imported last. A URL with a quote, backslash, or line break is skipped.
// See the package doc for the variable names.
func (t *Theme) CSS(fontURL func(family string) string) []byte {
	var b bytes.Buffer
	if fontURL != nil {
		seen := map[string]bool{}
		families := make([]string, 0, 4)
		for _, f := range t.families() {
			families = append(families, *f.v)
		}
		for _, family := range append(families, EmojiFamily) {
			slug := Slug(family)
			if seen[slug] {
				continue
			}
			seen[slug] = true
			u := fontURL(family)
			if u == "" || strings.ContainsAny(u, "\"\\\r\n") {
				continue
			}
			fmt.Fprintf(&b, "@import url(\"%s\");\n", u)
		}
	}
	b.WriteString(":root {\n")
	for _, f := range t.families() {
		fmt.Fprintf(&b, "  --chat-%s: '%s', %s;\n", f.css, *f.v, familyFallback)
	}
	for _, f := range t.fields() {
		fmt.Fprintf(&b, "  --chat-%s: %s;\n", f.css, *f.v)
	}
	names := make([]string, len(t.Colors.Usernames))
	for i, v := range t.Colors.Usernames {
		names[i] = string(v)
	}
	fmt.Fprintf(&b, "  --chat-colors-usernames: %s;\n", strings.Join(names, ", "))
	if len(names) > 0 {
		fmt.Fprintf(&b, "  --chat-colors-usernames-first: %s;\n", names[0])
	}
	display := "none"
	if t.Avatar {
		display = "block"
	}
	fmt.Fprintf(&b, "  --chat-avatar-display: %s;\n", display)
	fmt.Fprintf(&b, "  --chat-effects-expire-seconds: %s;\n",
		strconv.FormatFloat(t.Effects.ExpireSeconds, 'f', -1, 64))
	fill := string(t.Page.Background)
	if t.Page.Transparent {
		fill = "transparent"
	}
	fmt.Fprintf(&b, "  --chat-page-fill: %s;\n", fill)
	b.WriteString("}\n")
	return b.Bytes()
}
