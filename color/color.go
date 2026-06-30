package color

import "fmt"

var namedColors = map[string]bool{
	"black":   true,
	"red":     true,
	"green":   true,
	"yellow":  true,
	"blue":    true,
	"magenta": true,
	"cyan":    true,
	"white":   true,
	"orange":  true,
	"pink":    true,
	"purple":  true,
}

func Colorize(text, colorName string) (string, error) {
	cssColor, err := Resolve(colorName)
	if err != nil {
		return "", err
	}
	return `<span style="color:` + cssColor + `">` + text + `</span>`, nil
}

func Resolve(colorName string) (string, error) {

	if namedColors[colorName] {
		return colorName, nil
	}

	var r, g, b int
	if n, _ := fmt.Sscanf(colorName, "rgb(%d,%d,%d)", &r, &g, &b); n == 3 {
		if validRGB(r, g, b) {
			return fmt.Sprintf("rgb(%d,%d,%d)", r, g, b), nil
		}
		return "", fmt.Errorf("rgb values must be between 0 and 255")
	}

	var h, s, l int
	if n, _ := fmt.Sscanf(colorName, "hsl(%d,%d,%d)", &h, &s, &l); n == 3 {
		if !validHSL(h, s, l) {
			return "", fmt.Errorf("hsl values must be h:0-360, s:0-100, l:0-100")
		}
		return fmt.Sprintf("hsl(%d,%d%%,%d%%)", h, s, l), nil
	}

	return "", fmt.Errorf("unsupported color: %q", colorName)
}

func validRGB(r, g, b int) bool {
	return r >= 0 && r <= 255 && g >= 0 && g <= 255 && b >= 0 && b <= 255
}

func validHSL(h, s, l int) bool {
	return h >= 0 && h <= 360 && s >= 0 && s <= 100 && l >= 0 && l <= 100
}