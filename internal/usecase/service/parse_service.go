// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2025 happyDomain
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

package service

import (
	"encoding/json"

	"git.happydns.org/happyDomain/internal/forms"
	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/model"
)

// ParseService deserialises a ServiceMessage into a typed Service value.
// It looks up the concrete ServiceBody type by msg.Type, then JSON-decodes
// msg.Service into it, and validates the field values.
func ParseService(msg *happydns.ServiceMessage) (*happydns.Service, error) {
	return parseService(msg, false)
}

// ParseSubmittedService is ParseService for a service a client sends: the
// optional records its editor allocated and left unfilled are dropped before
// the field values are validated, so that the body stores only the records it
// publishes.
func ParseSubmittedService(msg *happydns.ServiceMessage) (*happydns.Service, error) {
	return parseService(msg, true)
}

func parseService(msg *happydns.ServiceMessage, dropStubs bool) (svc *happydns.Service, err error) {
	svc, err = DecodeService(msg)
	if err != nil {
		return
	}

	if dropStubs {
		happydns.DropStubRecords(svc.Service)
	}

	err = forms.ValidateStructValues(svc.Service)
	return
}

// DecodeService is ParseService without the validation of the field values,
// for readers that must accept a service the user has not completed yet.
func DecodeService(msg *happydns.ServiceMessage) (svc *happydns.Service, err error) {
	svc = &happydns.Service{}

	svc.ServiceMeta = msg.ServiceMeta
	svc.Service, err = intsvc.FindService(msg.Type)
	if err != nil {
		return
	}

	// Services stored under the former name of a renamed service come back
	// under the name it goes by now, so that whatever keys on the type (the
	// frontend picks the editor by it) finds what it expects.
	svc.Type = intsvc.CanonicalServiceType(msg.Type)

	err = json.Unmarshal(msg.Service, &svc.Service)
	return
}
