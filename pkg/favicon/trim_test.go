// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2026 happyDomain
// Authors: Pierre-Olivier Mercier, et al.
//
// This program is offered under a commercial and under the AGPL license.
// For commercial licensing, contact us at <contact@happydomain.org>.
//
// For AGPL licensing:
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package favicon

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

var (
	white  = color.NRGBA{255, 255, 255, 255}
	purple = color.NRGBA{164, 84, 255, 255}
)

// drawIcon encodes a w x h PNG of the given background, with a purple logo.
func drawIcon(t *testing.T, w, h int, background color.Color, logo image.Rectangle) []byte {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	draw.Draw(img, logo, image.NewUniform(purple), image.Point{}, draw.Src)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestTrimIconMargins(t *testing.T) {
	for name, tt := range map[string]struct {
		background color.Color
		logo       image.Rectangle
		side       int
	}{
		// The proportions of happydeliver.org's icon.
		"white background":       {white, image.Rect(37, 55, 143, 125), 121},
		"transparent background": {color.Transparent, image.Rect(37, 55, 143, 125), 121},
		"tall logo":              {white, image.Rect(55, 37, 125, 143), 121},
		"off-center logo":        {white, image.Rect(2, 2, 108, 72), 121},
		"tiny logo":              {white, image.Rect(85, 85, 95, 95), targetSize},
	} {
		body := trimIconMargins(drawIcon(t, 180, 180, tt.background, tt.logo))

		img, err := png.Decode(bytes.NewReader(body))
		if err != nil {
			t.Errorf("%s: %s", name, err)
			continue
		}

		if b := img.Bounds(); b.Dx() != tt.side || b.Dy() != tt.side {
			t.Errorf("%s: got %dx%d, want a %d px square", name, b.Dx(), b.Dy(), tt.side)
		}

		logoPixels := 0
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				if color.NRGBAModel.Convert(img.At(x, y)) == purple {
					logoPixels++
				}
			}
		}
		if want := tt.logo.Dx() * tt.logo.Dy(); logoPixels != want {
			t.Errorf("%s: %d logo pixels left, want %d", name, logoPixels, want)
		}
	}
}

func TestTrimIconMarginsLeavesUntouched(t *testing.T) {
	for name, body := range map[string][]byte{
		"not a PNG":         []byte("GIF89a"),
		"corrupted PNG":     pngBody,
		"truncated PNG":     drawIcon(t, 180, 180, white, image.Rect(37, 55, 143, 125))[:60],
		"blank":             drawIcon(t, 180, 180, white, image.Rectangle{}),
		"logo fills icon":   drawIcon(t, 180, 180, white, image.Rect(5, 5, 175, 175)),
		"logo touches edge": drawIcon(t, 180, 180, white, image.Rect(0, 55, 100, 125)),
		"not square":        drawIcon(t, 180, 120, white, image.Rect(60, 40, 100, 80)),
		"already small":     drawIcon(t, 60, 60, white, image.Rect(25, 25, 35, 35)),
		"too many pixels":   drawIcon(t, maxTrimSide+1, maxTrimSide+1, white, image.Rect(500, 500, 600, 600)),
	} {
		if got := trimIconMargins(body); !bytes.Equal(got, body) {
			t.Errorf("%s: the icon was modified", name)
		}
	}
}

func TestDirectSourceTrimsOnlyAppleTouchIcon(t *testing.T) {
	icon := drawIcon(t, 180, 180, white, image.Rect(37, 55, 143, 125))

	for rel, trimmed := range map[string]bool{
		"apple-touch-icon":             true,
		"apple-touch-icon-precomposed": true,
		"icon":                         false,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				w.Write([]byte(`<head><link rel="` + rel + `" href="/icon.png"></head>`))
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Write(icon)
		}))

		site, err := url.Parse(srv.URL + "/")
		if err != nil {
			t.Fatal(err)
		}

		body, _, err := newDirectSource(srv.Client()).FetchIcon(site)
		srv.Close()
		if err != nil {
			t.Errorf("%s: %s", rel, err)
			continue
		}
		if got := !bytes.Equal(body, icon); got != trimmed {
			t.Errorf("%s: trimmed = %t, want %t", rel, got, trimmed)
		}
	}
}
