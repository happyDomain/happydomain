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
	"net/http"

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/internal/api/middleware"
	checkerPkg "git.happydns.org/happyDomain/internal/dnschecker"
	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	"git.happydns.org/happyDomain/model"
)

// sharedTargetKey holds, in the gin context, the target of a shared
// execution. targetFromContext returns it in place of the session's.
const sharedTargetKey = "sharedCheckTarget"

// SetShareUsecase enables the share links to execution reports.
func (cc *CheckerController) SetShareUsecase(uc *checkerUC.CheckShareUsecase) {
	cc.shareUC = uc
}

// SharesEnabled tells whether the share routes can be declared.
func (cc *CheckerController) SharesEnabled() bool {
	return cc.shareUC != nil
}

// CreateExecutionShare returns a public, read-only link to an execution
// report, creating it when the execution has no valid one yet.
//
//	@Summary		Share an execution report
//	@Description	Returns an identifier giving anyone read-only access to the execution report, without authentication, until it expires. Sharing the same execution again returns the same identifier.
//	@Tags			checkers
//	@Produce		json
//	@Param			checkerId	path	string	true	"Checker ID"
//	@Param			executionId	path	string	true	"Execution ID"
//	@Param			domain		path	string	true	"Domain identifier"
//	@Param			zoneid		path	string	true	"Zone identifier"
//	@Param			subdomain	path	string	true	"Subdomain"
//	@Param			serviceid	path	string	true	"Service identifier"
//	@Success		200	{object}	happydns.CheckShareLink
//	@Failure		404	{object}	happydns.ErrorResponse
//	@Failure		409	{object}	happydns.ErrorResponse	"The execution is not finished"
//	@Router			/domains/{domain}/checkers/{checkerId}/executions/{executionId}/share [post]
//	@Router			/domains/{domain}/zone/{zoneid}/{subdomain}/services/{serviceid}/checkers/{checkerId}/executions/{executionId}/share [post]
func (cc *CheckerController) CreateExecutionShare(c *gin.Context) {
	exec := c.MustGet("execution").(*happydns.Execution)
	target := targetFromContext(c)

	var describe happydns.CheckShare
	if d, exists := c.Get("domain"); exists {
		describe.DomainName = d.(*happydns.Domain).DomainName
	}
	if s, exists := c.Get("subdomain"); exists {
		describe.Subdomain = string(s.(happydns.Subdomain))
	}
	describe.ServiceType = target.ServiceType

	share, err := cc.shareUC.ShareExecution(target, exec.Id, describe)
	if errors.Is(err, checkerUC.ErrExecutionNotShareable) {
		c.AbortWithStatusJSON(http.StatusConflict, happydns.ErrorResponse{Message: err.Error()})
		return
	} else if errors.Is(err, happydns.ErrExecutionNotFound) {
		c.AbortWithStatusJSON(http.StatusNotFound, happydns.ErrorResponse{Message: "Execution not found"})
		return
	} else if err != nil {
		middleware.ErrorResponse(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, happydns.CheckShareLink{
		Id:        share.Id.String(),
		ExpiresAt: share.ExpiresAt,
	})
}

// SharedCheckHandler is a middleware resolving the shareId path parameter. It
// sets "share" and "execution" in context, and makes the execution's target
// the scope of the handlers that follow, as no user is logged in.
func (cc *CheckerController) SharedCheckHandler(c *gin.Context) {
	notFound := func() {
		c.AbortWithStatusJSON(http.StatusNotFound, happydns.ErrorResponse{Message: "Shared report not found or expired"})
	}

	id, err := happydns.NewIdentifierFromString(c.Param("shareId"))
	if err != nil {
		notFound()
		return
	}

	share, exec, err := cc.shareUC.ResolveShare(id)
	if errors.Is(err, happydns.ErrCheckShareNotFound) {
		notFound()
		return
	} else if err != nil {
		middleware.ErrorResponse(c, http.StatusInternalServerError, err)
		return
	}

	// Shared reports are public: keep them out of shared caches anyway, so
	// that an expired link stops working everywhere.
	c.Header("Cache-Control", "private, no-store")
	c.Header("Referrer-Policy", "no-referrer")

	c.Set("share", share)
	c.Set("execution", exec)
	c.Set(sharedTargetKey, exec.Target)
	c.Next()
}

// GetSharedCheck returns a shared execution, with the definition of its
// checker, to an anonymous reader.
//
//	@Summary		Get a shared execution report
//	@Description	Returns the execution behind a share link, without the identifiers pointing into its owner's account. No authentication needed.
//	@Tags			checkers
//	@Produce		json
//	@Param			shareId	path	string	true	"Share identifier"
//	@Success		200	{object}	happydns.SharedCheck
//	@Failure		404	{object}	happydns.ErrorResponse
//	@Router			/shared/checks/{shareId} [get]
func (cc *CheckerController) GetSharedCheck(c *gin.Context) {
	share := c.MustGet("share").(*happydns.CheckShare)
	exec := c.MustGet("execution").(*happydns.Execution)

	def := checkerPkg.FindChecker(exec.CheckerID)
	if def == nil {
		c.AbortWithStatusJSON(http.StatusNotFound, happydns.ErrorResponse{Message: "Checker not found"})
		return
	}

	// The reader only gets what the report is about, not where it lives.
	public := *exec
	public.Target = happydns.CheckTarget{ServiceType: exec.Target.ServiceType}
	public.PlanID = nil
	public.EvaluationID = nil
	public.Trigger.PlanID = nil

	c.JSON(http.StatusOK, happydns.SharedCheck{
		Execution:   &public,
		Checker:     def,
		DomainName:  share.DomainName,
		Subdomain:   share.Subdomain,
		ServiceType: share.ServiceType,
		ExpiresAt:   share.ExpiresAt,
	})
}

// The shared routes below reuse the scoped execution handlers, which read the
// execution and its target from the context set by SharedCheckHandler. They
// exist only to document the public routes.

// GetSharedCheckObservations returns the observations of a shared execution.
//
//	@Summary	Get the observations of a shared execution
//	@Tags		checkers
//	@Produce	json
//	@Param		shareId	path	string	true	"Share identifier"
//	@Success	200	{object}	happydns.ObservationSnapshot
//	@Failure	404	{object}	happydns.ErrorResponse
//	@Router		/shared/checks/{shareId}/observations [get]
func (cc *CheckerController) GetSharedCheckObservations(c *gin.Context) {
	cc.GetExecutionObservations(c)
}

// GetSharedCheckHTMLReport returns the HTML report of an observation of a
// shared execution.
//
//	@Summary	Get the HTML report of a shared execution
//	@Tags		checkers
//	@Produce	html
//	@Param		shareId	path	string	true	"Share identifier"
//	@Param		obsKey	path	string	true	"Observation key"
//	@Success	200	{string}	string	"HTML document"
//	@Failure	404	{object}	happydns.ErrorResponse
//	@Router		/shared/checks/{shareId}/observations/{obsKey}/report [get]
func (cc *CheckerController) GetSharedCheckHTMLReport(c *gin.Context) {
	cc.GetExecutionHTMLReport(c)
}

// GetSharedCheckResults returns the per-rule results of a shared execution.
//
//	@Summary	Get the results of a shared execution
//	@Tags		checkers
//	@Produce	json
//	@Param		shareId	path	string	true	"Share identifier"
//	@Success	200	{object}	happydns.CheckEvaluation
//	@Failure	404	{object}	happydns.ErrorResponse
//	@Router		/shared/checks/{shareId}/results [get]
func (cc *CheckerController) GetSharedCheckResults(c *gin.Context) {
	cc.GetExecutionResults(c)
}

// GetSharedCheckMetrics returns the metrics of a shared execution.
//
//	@Summary		Get the metrics of a shared execution
//	@Description	Format depends on Accept header: application/json for JSON, otherwise Prometheus text.
//	@Tags			checkers
//	@Produce		json,plain
//	@Param			shareId	path	string	true	"Share identifier"
//	@Success		200	{array}	checker.CheckMetric
//	@Failure		404	{object}	happydns.ErrorResponse
//	@Router			/shared/checks/{shareId}/metrics [get]
func (cc *CheckerController) GetSharedCheckMetrics(c *gin.Context) {
	cc.GetExecutionMetrics(c)
}
