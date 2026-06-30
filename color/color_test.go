package color_test

import (
	"strings"
	"testing"

	"ascii-art-web-color/color"
)

func TestResolve_NamedColor(t *testing.T) {
	code, err := color.Resolve("red")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != "red" {
		t.Errorf("expected plain CSS color name, got %q", code)
	}
}

func TestResolve_RGB(t *testing.T) {
	code, err := color.Resolve("rgb(255,0,0)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != "rgb(255,0,0)" {
		t.Errorf("unexpected RGB code: %q", code)
	}
}

func TestResolve_RGB_OutOfRange(t *testing.T) {
	_, err := color.Resolve("rgb(300,0,0)")
	if err == nil {
		t.Fatal("expected error for out-of-range rgb value, got nil")
	}
}

func TestResolve_HSL(t *testing.T) {
	code, err := color.Resolve("hsl(0,100,50)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != "hsl(0,100%,50%)" {
		t.Errorf("expected CSS hsl format, got %q", code)
	}
}

func TestResolve_HSL_OutOfRange(t *testing.T) {
	_, err := color.Resolve("hsl(400,100,50)")
	if err == nil {
		t.Fatal("expected error for out-of-range hsl value, got nil")
	}
}

func TestResolve_Unsupported(t *testing.T) {
	_, err := color.Resolve("ultraviolet")
	if err == nil {
		t.Fatal("expected error for unsupported color, got nil")
	}
}

func TestColorize(t *testing.T) {
	out, err := color.Colorize("hello", "red")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "hello") {
		t.Error("colorized output should contain original text")
	}
	if !strings.HasPrefix(out, `<span style="color:red">`) {
		t.Errorf("expected opening span tag, got %q", out)
	}
	if !strings.HasSuffix(out, "</span>") {
		t.Error("colorized output should end with closing span tag")
	}
}