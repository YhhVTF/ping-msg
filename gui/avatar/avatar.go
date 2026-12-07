package avatar

import (
	"hash/fnv"
	"image"
	"image/color"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Backgrounds for users without a picture
var palette = []color.NRGBA{
	{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff},
	{R: 0x8b, G: 0x5c, B: 0xf6, A: 0xff},
	{R: 0xec, G: 0x48, B: 0x99, A: 0xff},
	{R: 0xef, G: 0x44, B: 0x44, A: 0xff},
	{R: 0xf9, G: 0x73, B: 0x16, A: 0xff},
	{R: 0x10, G: 0xb9, B: 0x81, A: 0xff},
	{R: 0x14, G: 0xb8, B: 0xa6, A: 0xff},
	{R: 0x64, G: 0x74, B: 0x8b, A: 0xff},
}

type Avatar struct {
	widget.BaseWidget

	size    float32
	circle  *canvas.Circle
	initial *canvas.Text
	picture *canvas.Image
}

func New(size float32) *Avatar {
	a := &Avatar{size: size}

	a.circle = canvas.NewCircle(palette[0])

	a.initial = canvas.NewText("", color.White)
	a.initial.TextStyle.Bold = true
	a.initial.Alignment = fyne.TextAlignCenter
	a.initial.TextSize = size * 0.5

	a.picture = &canvas.Image{FillMode: canvas.ImageFillContain}
	a.picture.Hide()

	a.ExtendBaseWidget(a)
	return a
}

func (a *Avatar) SetUser(username string, picture image.Image) {
	if picture != nil {
		a.picture.Image = picture
		a.picture.Show()
		a.picture.Refresh()

		a.circle.Hide()
		a.initial.Hide()
		return
	}

	a.picture.Image = nil
	a.picture.Hide()

	a.circle.FillColor = colourFor(username)
	a.circle.Show()
	a.circle.Refresh()

	a.initial.Text = initialOf(username)
	a.initial.Show()
	a.initial.Refresh()
}

func (a *Avatar) CreateRenderer() fyne.WidgetRenderer {
	// Transparent square that gives the widget its size
	spacer := canvas.NewRectangle(color.Transparent)
	spacer.SetMinSize(fyne.NewSquareSize(a.size))

	return widget.NewSimpleRenderer(container.NewStack(
		spacer, a.circle, container.NewCenter(a.initial), a.picture,
	))
}

func colourFor(username string) color.Color {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(username)))
	return palette[h.Sum32()%uint32(len(palette))]
}

func initialOf(username string) string {
	r, _ := utf8.DecodeRuneInString(strings.TrimSpace(username))
	if r == utf8.RuneError {
		return "?"
	}
	return strings.ToUpper(string(r))
}
