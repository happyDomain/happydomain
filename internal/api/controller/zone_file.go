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
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/model"
)

// maxZoneFileSize bounds the requests sending a zone file: tens of thousands
// of records.
const maxZoneFileSize = 2 << 20

// zoneFileFromForm opens the zone file sent in the field "zone" of the form,
// or else the zone text sent in its field "text", refusing requests over
// maxZoneFileSize. name is the one of the file, empty for text. On failure,
// it answers the request itself and returns false.
func zoneFileFromForm(c *gin.Context) (zone io.ReadCloser, name string, ok bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxZoneFileSize)

	fd, header, err := c.Request.FormFile("zone")
	if errors.Is(err, http.ErrMissingFile) && c.Request.MultipartForm != nil {
		if text, ok := c.Request.MultipartForm.Value["text"]; ok && len(text) > 0 {
			return io.NopCloser(strings.NewReader(text[0])), "", true
		}
	}
	if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
		c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, happydns.ErrorResponse{Message: fmt.Sprintf("Your zone file is too large: it cannot exceed %d MiB.", maxZoneFileSize>>20)})
		return nil, "", false
	} else if err != nil {
		log.Printf("Error when retrieving the zone file sent to %s from %s: %s", c.FullPath(), c.ClientIP(), err.Error())
		c.AbortWithStatusJSON(http.StatusBadRequest, happydns.ErrorResponse{Message: "Unable to read your zone file: something is wrong in your request"})
		return nil, "", false
	}
	return fd, header.Filename, true
}
