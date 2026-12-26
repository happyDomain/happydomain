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
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestDecodeDataIcon(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="100%"/>`

	for name, tt := range map[string]struct {
		href, body, contentType string
	}{
		"percent-encoded":   {"data:image/svg+xml," + url.PathEscape(svg), svg, "image/svg+xml"},
		"unescaped":         {"data:image/svg+xml;utf8," + svg, svg, "image/svg+xml"},
		"charset parameter": {"data:image/svg+xml;charset=utf-8," + svg, svg, "image/svg+xml"},
		"base64":            {"data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBody), string(pngBody), "image/png"},
		"fragment dropped":  {"data:image/svg+xml,%3Csvg/%3E#dark", "<svg/>", "image/svg+xml"},
	} {
		body, contentType, err := decodeDataIcon(tt.href)
		if err != nil {
			t.Errorf("%s: unexpected error: %s", name, err)
			continue
		}
		if string(body) != tt.body || contentType != tt.contentType {
			t.Errorf("%s: got %q (%s), want %q (%s)", name, body, contentType, tt.body, tt.contentType)
		}
	}
}

func TestDecodeDataIconRejections(t *testing.T) {
	for name, href := range map[string]string{
		"not a data URL": "https://example.com/icon.svg",
		"no comma":       "data:image/png;base64",
		"empty":          "data:image/png,",
		"html":           "data:text/html,<script>alert(1)</script>",
		// Without a media type, a data: URL is text/plain, whatever it holds.
		"no media type": "data:;base64," + base64.StdEncoding.EncodeToString(pngBody),
		"bad base64":    "data:image/png;base64,!!!!",
		"too large":     "data:image/svg+xml," + strings.Repeat("a", maxIconSize+1),
	} {
		_, _, err := decodeDataIcon(href)
		if err == nil {
			t.Errorf("%s: got no error", name)
		} else if len(err.Error()) > 200 {
			// Failures are cached, so they must not carry the payload along.
			t.Errorf("%s: error message is %d bytes long", name, len(err.Error()))
		}
	}
}

func TestDirectSourcePrefersInlineSVG(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			t.Errorf("unexpected request for %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`<head><link rel="apple-touch-icon" href="/touch.png">
<link rel="icon" href="data:image/svg+xml,%3csvg%20fill='%23a454ff'/%3e"></head>`))
	}))
	defer srv.Close()

	site, err := url.Parse(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}

	body, contentType, err := newDirectSource(srv.Client()).FetchIcon(site)
	if err != nil {
		t.Fatalf("FetchIcon: %s", err)
	}
	if string(body) != "<svg fill='#a454ff'/>" || contentType != "image/svg+xml" {
		t.Errorf("FetchIcon = %q (%s), want the inline SVG", body, contentType)
	}
}

func TestDirectSourceFallsBackFromBrokenDataIcon(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Write([]byte(`<head><link rel="icon" href="data:image/svg+xml;base64,!!!">
<link rel="icon" href="/icon.png"></head>`))
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(pngBody)
	}))
	defer srv.Close()

	site, err := url.Parse(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}

	if _, contentType, err := newDirectSource(srv.Client()).FetchIcon(site); err != nil || contentType != "image/png" {
		t.Errorf("FetchIcon = %q, %v, want the PNG", contentType, err)
	}
}
