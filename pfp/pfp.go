package pfp

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	Size = 128

	MaxFileBytes = 8 << 20

	// Largest width or height of an uploaded image
	// Checked from image header
	MaxDimension = 8192

	// Largest width or height accepted from server
	maxProcessedDimention = 512

	//Cache
	Dir = ".ping/avatars"
)

var (
	ErrTooLarge    = errors.New("file is too large")
	ErrDimensions  = errors.New("image dimentions are too large")
	ErrUnsupported = errors.New("unsupported or corrupt image")
)

// Takes picked image and resizes
func Process(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxFileBytes {
		return nil, ErrTooLarge
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > MaxDimension || cfg.Height > MaxDimension {
		return nil, ErrDimensions
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}

	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	x0 := b.Min.X + (b.Dx()-side)/2
	y0 := b.Min.Y + (b.Dy()-side)/2
	region := image.Rect(x0, y0, x0+side, y0+side)

	dst := image.NewNRGBA(image.Rect(0, 0, Size, Size))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, region, xdraw.Over, nil)

	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func Decode(data []byte) (image.Image, error) {
	if len(data) > MaxFileBytes {
		return nil, ErrTooLarge
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxProcessedDimention || cfg.Height > maxProcessedDimention {
		return nil, ErrDimensions
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}
	return Round(img), nil
}

func Round(src image.Image) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()

	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)

	cx, cy := float64(w)/2, float64(h)/2
	radius := min(cx, cy)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			coverage := max(0.0, min(1.0, radius-math.Sqrt(dx*dx+dy*dy)+0.5))
			if coverage < 1 {
				i := dst.PixOffset(x, y)
				dst.Pix[i+3] = uint8(float64(dst.Pix[i+3])*coverage + 0.5)
			}
		}
	}
	return dst
}

// Filename used for a users picture
func filename(dir, username string) string {
	sum := sha256.Sum256([]byte(username))
	return filepath.Join(dir, hex.EncodeToString(sum[:])+".png")
}

func Save(dir, username string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filename(dir, username), data, 0o644)
}

func Load(dir, username string) ([]byte, error) {
	return os.ReadFile(filename(dir, username))
}

func Remove(dir, username string) error {
	err := os.Remove(filename(dir, username))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
