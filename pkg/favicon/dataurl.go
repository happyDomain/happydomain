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
	"errors"
	"fmt"
	"mime"
	"strings"

	"github.com/tdewolff/parse/v2"
)

const dataScheme = "data:"

// decodeDataIcon extracts an icon embedded in a page, under the same size and
// content type restrictions as a downloaded one.
//
// Errors never quote the URL: it holds the whole icon, and failures are cached.
func decodeDataIcon(href string) ([]byte, string, error) {
	// Checked before decoding, whose cost is quadratic in the escapes.
	if len(href) > maxIconSize {
		return nil, "", fmt.Errorf("data: URL larger than %d bytes", maxIconSize)
	}

	// As in any URL, what follows a # is not part of the resource.
	href, _, _ = strings.Cut(href, "#")

	mediaType, body, err := parse.DataURI([]byte(href))
	if err != nil {
		return nil, "", fmt.Errorf("data: URL: %w", err)
	}

	if len(body) == 0 {
		return nil, "", errors.New("data: URL: empty icon")
	}

	// The error is ignored: ";utf8" is malformed, yet widespread, and the type
	// is returned regardless.
	essence, _, _ := mime.ParseMediaType(string(mediaType))

	contentType, ok := allowedContentTypes[essence]
	if !ok {
		return nil, "", fmt.Errorf("data: URL: refusing to serve favicon of type %.64q", mediaType)
	}

	return body, contentType, nil
}
