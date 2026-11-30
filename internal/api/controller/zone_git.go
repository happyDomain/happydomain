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
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/internal/gitserve"
	"git.happydns.org/happyDomain/internal/usecase/zonegit"
	"git.happydns.org/happyDomain/model"
)

// ZoneGitController serves the history of a domain as a read-only git
// repository, over the smart HTTP protocol.
type ZoneGitController struct {
	repositories *zonegit.Usecase
}

func NewZoneGitController(repositories *zonegit.Usecase) *ZoneGitController {
	return &ZoneGitController{repositories: repositories}
}

func (zgc *ZoneGitController) repository(c *gin.Context) (*gitserve.Repository, bool) {
	domain := c.MustGet("domain").(*happydns.Domain)

	repo, err := zgc.repositories.Repository(domain)
	if err != nil {
		log.Printf("%s: unable to build the git repository: %s", domain.DomainName, err)
		c.String(http.StatusInternalServerError, "Unable to build the git repository of this domain.\n")
		return nil, false
	}

	return repo, true
}

// InfoRefs advertises the references of the repository, the first request
// of a clone or a fetch.
func (zgc *ZoneGitController) InfoRefs(c *gin.Context) {
	if repo, ok := zgc.repository(c); ok {
		gitserve.InfoRefs(c.Writer, c.Request, repo)
	}
}

// UploadPack negotiates with the client and sends the objects it lacks.
func (zgc *ZoneGitController) UploadPack(c *gin.Context) {
	if repo, ok := zgc.repository(c); ok {
		gitserve.UploadPack(c.Writer, c.Request, repo)
	}
}
