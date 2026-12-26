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
	"image/png"
)

const (
	// maxTrimSide is the widest icon we accept to decode. A PNG of a few
	// kilobytes can expand to gigabytes of pixels.
	maxTrimSide = 1024

	// trimmedLogoPercent is the share of the icon its logo spans once trimmed.
	trimmedLogoPercent = 88

	// trimTolerance is how far apart two 16-bit color channels may be and
	// still count as the same background.
	trimTolerance = 8 << 8
)

// trimIconMargins crops the empty space around the logo of a square PNG.
//
// An apple-touch-icon is meant for a phone home screen and usually has wide
// margins, which leave a tiny logo at the size we display. The icon is
// returned as is when it has no plain background or nothing to gain.
func trimIconMargins(body []byte) []byte {
	config, err := png.DecodeConfig(bytes.NewReader(body))
	if err != nil || config.Width != config.Height || config.Width > maxTrimSide {
		return body
	}

	img, err := png.Decode(bytes.NewReader(body))
	if err != nil {
		return body
	}

	logo, ok := logoBounds(img)
	if !ok {
		return body
	}

	bounds := img.Bounds()

	// Never below targetSize: the icon would come out blurry.
	side := max(max(logo.Dx(), logo.Dy())*100/trimmedLogoPercent+1, targetSize)
	if side >= bounds.Dx() {
		return body
	}

	// Center on the logo, without leaving the image.
	x := min(max((logo.Min.X+logo.Max.X-side)/2, bounds.Min.X), bounds.Max.X-side)
	y := min(max((logo.Min.Y+logo.Max.Y-side)/2, bounds.Min.Y), bounds.Max.Y-side)

	cropper, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return body
	}

	var trimmed bytes.Buffer
	if err := png.Encode(&trimmed, cropper.SubImage(image.Rect(x, y, x+side, y+side))); err != nil || trimmed.Len() > maxIconSize {
		return body
	}

	return trimmed.Bytes()
}

// logoBounds returns the area that differs from the background. It reports
// false when the edge of the image is not of a single color, since there is
// then no telling the background from the logo, or when the image is blank.
func logoBounds(img image.Image) (image.Rectangle, bool) {
	bounds := img.Bounds()
	background := img.At(bounds.Min.X, bounds.Min.Y)

	var logo image.Rectangle
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !similarColors(img.At(x, y), background) {
				logo = logo.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}

	// Strictly inside: a logo reaching an edge means that edge is not plain.
	return logo, !logo.Empty() && logo.In(bounds.Inset(1))
}

func similarColors(a, b color.Color) bool {
	r1, g1, b1, a1 := a.RGBA()
	r2, g2, b2, a2 := b.RGBA()

	return closeChannels(r1, r2) && closeChannels(g1, g2) && closeChannels(b1, b2) && closeChannels(a1, a2)
}

func closeChannels(a, b uint32) bool {
	return max(a, b)-min(a, b) <= trimTolerance
}
