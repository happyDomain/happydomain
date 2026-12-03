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

package controller

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// sendZoneFile runs zoneFileFromForm on a form holding content as its zone
// file, or no file at all when content is nil.
func sendZoneFile(t *testing.T, content []byte) (*httptest.ResponseRecorder, []byte, bool) {
	t.Helper()
	w, read, _, ok := sendForm(t, func(mw *multipart.Writer) {
		if content != nil {
			fw, err := mw.CreateFormFile("zone", "zone.txt")
			if err != nil {
				t.Fatal(err)
			}
			fw.Write(content)
		}
	})
	return w, read, ok
}

// sendForm runs zoneFileFromForm on the form fill writes.
func sendForm(t *testing.T, fill func(*multipart.Writer)) (*httptest.ResponseRecorder, []byte, string, bool) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fill(mw)
	mw.Close()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", &body)
	c.Request.Header.Set("Content-Type", mw.FormDataContentType())

	fd, name, ok := zoneFileFromForm(c)
	if !ok {
		return w, nil, "", false
	}
	defer fd.Close()
	read, err := io.ReadAll(fd)
	if err != nil {
		t.Fatal(err)
	}
	return w, read, name, true
}

// A zone file is told by its name; a zone text, sent in its own field, has
// none.
func TestZoneFileFromFormNames(t *testing.T) {
	content := "www 3600 IN A 192.0.2.1\n"
	for name, tc := range map[string]struct {
		fill func(*multipart.Writer)
		want string
	}{
		"file": {func(mw *multipart.Writer) {
			fw, _ := mw.CreateFormFile("zone", "target.zone")
			fw.Write([]byte(content))
		}, "target.zone"},
		"text": {func(mw *multipart.Writer) { mw.WriteField("text", content) }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, read, got, ok := sendForm(t, tc.fill)
			if !ok || string(read) != content || got != tc.want {
				t.Errorf("read %q, name %q, %v; want %q, name %q", read, got, ok, content, tc.want)
			}
		})
	}
}

func TestZoneFileFromForm(t *testing.T) {
	content := []byte("www 3600 IN A 192.0.2.1\n")
	if _, read, ok := sendZoneFile(t, content); !ok || !bytes.Equal(read, content) {
		t.Errorf("zone file read = %q, %v; want %q", read, ok, content)
	}

	if w, _, ok := sendZoneFile(t, nil); ok || w.Code != http.StatusBadRequest {
		t.Errorf("form without zone file: ok %v, status %d; want refused with %d", ok, w.Code, http.StatusBadRequest)
	}
}

// A zone file over maxZoneFileSize is refused before being read whole.
func TestZoneFileFromFormRefusesTooLargeFiles(t *testing.T) {
	content := []byte(strings.Repeat("; padding\n", maxZoneFileSize/10+1))
	w, _, ok := sendZoneFile(t, content)
	if ok || w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("zone file of %d bytes: ok %v, status %d; want refused with %d", len(content), ok, w.Code, http.StatusRequestEntityTooLarge)
	}
	if !strings.Contains(w.Body.String(), fmt.Sprintf("%d MiB", maxZoneFileSize>>20)) {
		t.Errorf("answer %s does not tell the limit", w.Body.String())
	}
}
