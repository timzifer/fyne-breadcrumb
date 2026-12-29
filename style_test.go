package breadcrumb

import (
	"bytes"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// drawn lays the bar out in one row and returns the renderer of step i. A
// style change rebuilds the steps, so ask again after each one.
func drawn(n *Nav, i int) *segmentRenderer {
	n.bar.Resize(fyne.NewSize(5000, n.bar.MinSize().Height))
	return test.WidgetRenderer(n.bar.steps[i]).(*segmentRenderer)
}

func themeColor(name fyne.ThemeColorName) color.NRGBA {
	s := fyne.CurrentApp().Settings()
	return color.NRGBAModel.Convert(s.Theme().Color(name, s.ThemeVariant())).(color.NRGBA)
}

func assertColor(t *testing.T, what string, got color.Color, want color.Color) {
	t.Helper()
	if g, w := color.NRGBAModel.Convert(got), color.NRGBAModel.Convert(want); g != w {
		t.Fatalf("%s = %v, want %v", what, g, w)
	}
}

func has(objs []fyne.CanvasObject, o fyne.CanvasObject) bool {
	for _, x := range objs {
		if x == o {
			return true
		}
	}
	return false
}

func iconBox() *canvas.Rectangle {
	r := canvas.NewRectangle(color.Black)
	r.SetMinSize(fyne.NewSize(30, 10))
	return r
}

var (
	darkGreen = color.NRGBA{G: 60, A: 255}
	yellow    = color.NRGBA{R: 250, G: 240, B: 40, A: 255}
)

func TestLayerColor(t *testing.T) {
	test.NewTempApp(t)
	n := New("Root", view("root"))
	l := n.Push("Alarm", view("alarm"), WithColor(darkGreen))

	r := drawn(n, 1)
	assertColor(t, "fill", r.fill, darkGreen)
	assertColor(t, "text on a dark fill", r.text.Color, color.White)
	assertColor(t, "fill of the other step", drawn(n, 0).fill, themeColor(theme.ColorNameButton))

	l.SetColor(yellow)
	r = drawn(n, 1)
	assertColor(t, "fill after SetColor", r.fill, yellow)
	assertColor(t, "text on a light fill", r.text.Color, color.Black)

	l.SetColor(nil)
	r = drawn(n, 1)
	assertColor(t, "fill after the reset", r.fill, themeColor(theme.ColorNamePrimary))
	assertColor(t, "text after the reset", r.text.Color, themeColor(theme.ColorNameForegroundOnPrimary))
}

func TestLayerNeutral(t *testing.T) {
	test.NewTempApp(t)
	n := New("Root", view("root"))
	assertColor(t, "fill of the top step", drawn(n, 0).fill, themeColor(theme.ColorNamePrimary))

	n.Layer(0).SetNeutral(true)
	r := drawn(n, 0)
	assertColor(t, "neutral fill", r.fill, themeColor(theme.ColorNameButton))
	assertColor(t, "neutral text", r.text.Color, themeColor(theme.ColorNameForeground))

	n.Layer(0).SetNeutral(false)
	assertColor(t, "fill after the reset", drawn(n, 0).fill, themeColor(theme.ColorNamePrimary))
}

func TestLayerIcon(t *testing.T) {
	test.NewTempApp(t)
	n := New("Root", view("root"), WithIcon(theme.HomeIcon(), IconLeading))

	r := drawn(n, 0)
	if r.icon == nil || !has(r.Objects(), r.icon) {
		t.Fatal("WithIcon: the step draws no icon")
	}
	if r.icon.Position().X+r.icon.Size().Width > r.text.Position().X {
		t.Fatal("a leading icon must end before the title")
	}

	n.Layer(0).SetIcon(theme.HomeIcon(), IconTrailing)
	r = drawn(n, 0)
	if r.icon.Position().X < r.text.Position().X+r.text.Size().Width {
		t.Fatal("a trailing icon must start behind the title")
	}

	n.Layer(0).SetIcon(nil, IconLeading)
	if r = drawn(n, 0); r.icon != nil || len(r.Objects()) != 2 {
		t.Fatalf("SetIcon(nil): still drawn, %d objects", len(r.Objects()))
	}
}

func TestLayerIconTint(t *testing.T) {
	test.NewTempApp(t)
	n := New("Root", view("root"), WithIcon(theme.HomeIcon(), IconLeading))
	content := func(name fyne.ThemeColorName) []byte {
		return theme.NewColoredResource(theme.HomeIcon(), name).Content()
	}
	assertTint := func(what string, name fyne.ThemeColorName) {
		t.Helper()
		if !bytes.Equal(drawn(n, 0).icon.Resource.Content(), content(name)) {
			t.Fatalf("%s: the icon is not drawn in %q", what, name)
		}
	}
	if bytes.Equal(content(theme.ColorNameError), content(theme.ColorNameForegroundOnPrimary)) {
		t.Fatal("the test cannot tell the colours apart")
	}

	assertTint("without a tint", theme.ColorNameForegroundOnPrimary)
	n.Layer(0).SetIconTint(theme.ColorNameError)
	assertTint("with a tint", theme.ColorNameError)
	n.Layer(0).SetIconTint("")
	assertTint("after the reset", theme.ColorNameForegroundOnPrimary)
}

func TestLayerIconObject(t *testing.T) {
	test.NewTempApp(t)
	obj := iconBox()
	n := New("Root", view("root"), WithIconObject(obj, IconLeading))

	r := drawn(n, 0)
	if !has(r.Objects(), obj) {
		t.Fatal("WithIconObject: the step does not draw the object")
	}
	if obj.Size() != obj.MinSize() {
		t.Fatalf("size = %v, want its own %v", obj.Size(), obj.MinSize())
	}
	if obj.Position().X+obj.Size().Width > r.text.Position().X {
		t.Fatal("a leading object must end before the title")
	}
	if mid, want := obj.Position().Y+obj.Size().Height/2, r.seg.Size().Height/2; mid != want {
		t.Fatalf("middle at %v, want that of the row, %v", mid, want)
	}

	n.Layer(0).SetIconObject(obj, IconTrailing)
	r = drawn(n, 0)
	if obj.Position().X < r.text.Position().X+r.text.Size().Width {
		t.Fatal("a trailing object must start behind the title")
	}

	n.Layer(0).SetIconObject(nil, IconLeading)
	if r = drawn(n, 0); has(r.Objects(), obj) || len(r.Objects()) != 2 {
		t.Fatal("SetIconObject(nil): the object is still drawn")
	}
}

// An icon and an icon object exclude each other: the one set last is shown.
func TestIconAndIconObjectReplaceEachOther(t *testing.T) {
	test.NewTempApp(t)
	obj := iconBox()
	n := New("Root", view("root"), WithIcon(theme.HomeIcon(), IconLeading), WithIconObject(obj, IconLeading))
	if r := drawn(n, 0); r.icon != nil || !has(r.Objects(), obj) {
		t.Fatal("the object set last must be shown alone")
	}

	n.Layer(0).SetIcon(theme.HomeIcon(), IconLeading)
	if r := drawn(n, 0); r.icon == nil || has(r.Objects(), obj) {
		t.Fatal("the icon set last must be shown alone")
	}
}

// A trailing icon stands between the title and the chevron.
func TestTrailingIconBeforeChevron(t *testing.T) {
	test.NewTempApp(t)
	n := New("Plant", view("plant"), WithChildren(func() []Entry { return []Entry{{Title: "Hall 1"}} }))
	n.Push("Hall 1", view("hall"), WithIcon(theme.HomeIcon(), IconTrailing))

	r := drawn(n, 1)
	if end := r.icon.Position().X + r.icon.Size().Width; end > r.chevron.Position().X {
		t.Fatalf("icon ends at %v, behind the start of the chevron at %v", end, r.chevron.Position().X)
	}
}

// A dropped layer can still be styled. Nothing in the bar changes until
// Forward brings the layer back, then all of it shows.
func TestStylingDroppedLayerShowsAfterForward(t *testing.T) {
	test.NewTempApp(t)
	n := New("Root", view("root"))
	l := n.Push("Detail", view("detail"))
	n.Back()
	before := n.bar.steps[0]

	l.SetIconObject(iconBox(), IconLeading)
	l.SetIcon(theme.HomeIcon(), IconTrailing)
	l.SetIconTint(theme.ColorNameError)
	l.SetNeutral(true)
	if len(n.bar.steps) != 1 || n.bar.steps[0] != before {
		t.Fatal("styling a dropped layer rebuilt the bar")
	}

	n.Forward()
	r := drawn(n, 1)
	if r.icon == nil || r.icon.Position().X < r.text.Position().X {
		t.Fatal("the trailing icon is missing after Forward")
	}
	want := theme.NewColoredResource(theme.HomeIcon(), theme.ColorNameError).Content()
	if !bytes.Equal(r.icon.Resource.Content(), want) {
		t.Fatal("the tint is missing after Forward")
	}
	assertColor(t, "neutral fill after Forward", r.fill, themeColor(theme.ColorNameButton))

	n.Back()
	before = n.bar.steps[0]
	l.SetColor(yellow)
	if n.bar.steps[0] != before {
		t.Fatal("colouring a dropped layer rebuilt the bar")
	}
	n.Forward()
	assertColor(t, "fill after Forward", drawn(n, 1).fill, yellow)
}

// Header and Body are the two halves of the widget, for a layout of one's own.
func TestHeaderAndBody(t *testing.T) {
	test.NewTempApp(t)
	light := canvas.NewCircle(color.Black)
	n := New("Root", view("root"))
	n.SetTrailing(light)
	detail := view("detail")
	n.Push("Detail", detail)

	inHeader := test.LaidOutObjects(n.Header())
	if !has(inHeader, n.bar) || !has(inHeader, light) {
		t.Fatal("the header must hold the bar and the trailing element")
	}
	if has(inHeader, detail) {
		t.Fatal("the header must not hold the view")
	}
	inBody := test.LaidOutObjects(n.Body())
	if !has(inBody, detail) || has(inBody, n.bar) {
		t.Fatal("the body must hold the view and not the bar")
	}

	n.SetTrailing(nil)
	if has(test.LaidOutObjects(n.Header()), light) {
		t.Fatal("SetTrailing(nil) must remove the element")
	}
}

// Moving the mouse inside a step and typing letters change nothing.
func TestStepIgnoresMovesAndLetters(t *testing.T) {
	test.NewTempApp(t)
	n := New("Root", view("root"))
	n.Push("Detail", view("detail"))
	s := n.bar.steps[0]

	s.MouseIn(&desktop.MouseEvent{})
	fill := drawn(n, 0).fill
	s.MouseMoved(&desktop.MouseEvent{})
	assertColor(t, "fill after a move", drawn(n, 0).fill, fill)

	s.TypedRune('x')
	assertTitles(t, n, "Root", "Detail")
}
