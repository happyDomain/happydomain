// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2024 happyDomain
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

package happydns

import (
	"fmt"
	"slices"
	"time"
)

// ZoneMeta holds the metadata associated to a Zone.
type ZoneMeta struct {
	// Id is the Zone's identifier.
	Id Identifier `json:"id" swaggertype:"string" binding:"required"`

	// IdAuthor is the User's identifier for the current Zone.
	IdAuthor Identifier `json:"id_author" swaggertype:"string" binding:"required"`

	// ParentZone identifies the parental zone of this one.
	ParentZone *Identifier `json:"parent,omitempty" swaggertype:"string"`

	// DefaultTTL is the TTL to use when no TTL has been defined for a record in this Zone.
	DefaultTTL uint32 `json:"default_ttl" validate:"required"`

	// LastModified holds the time when the last modification has been made on this Zone.
	LastModified time.Time `json:"last_modified" format:"date-time" binding:"required"`

	// CommitMsg is a message defined by the User to give a label to this Zone revision.
	CommitMsg *string `json:"commit_message,omitempty"`

	// CommitDate is the time when the commit has been made.
	CommitDate *time.Time `json:"commit_date,omitempty" format:"date-time"`

	// Published indicates whether the Zone has already been published or not.
	Published *time.Time `json:"published,omitempty" format:"date-time"`

	// Partial indicates the Zone was discovered by a provider unable to
	// make sure it found every record, such as the names nothing points to.
	Partial bool `json:"partial,omitempty"`
}

// ZoneMessage is the intermediate struct for parsing zones.
type ZoneMessage struct {
	ZoneMeta
	Services map[Subdomain][]*ServiceMessage `json:"services"`
}

// Zone contains ZoneMeta + map of services by subdomains.
type Zone struct {
	ZoneMeta
	Services map[Subdomain][]*Service `json:"services" binding:"required"`
}

// IsDraft tells whether the zone is still being edited: neither committed
// nor published.
func (z *Zone) IsDraft() bool {
	return z.CommitDate == nil && z.Published == nil
}

// DerivateNew creates a new Zone from the current one, by copying all fields.
// The lists of services are copied too, so that changing those of the new
// zone leaves the current one as it is; the services are shared.
func (z *Zone) DerivateNew() *Zone {
	newZone := new(Zone)

	newZone.ZoneMeta.ParentZone = &z.ZoneMeta.Id
	newZone.ZoneMeta.IdAuthor = z.ZoneMeta.IdAuthor
	newZone.ZoneMeta.DefaultTTL = z.ZoneMeta.DefaultTTL
	newZone.ZoneMeta.Partial = z.ZoneMeta.Partial
	newZone.ZoneMeta.LastModified = time.Now()
	newZone.Services = make(map[Subdomain][]*Service, len(z.Services))
	for subdomain, svcs := range z.Services {
		newZone.Services[subdomain] = slices.Clone(svcs)
	}

	return newZone
}

func (zone *Zone) eraseService(subdomain Subdomain, old *Service, idx int, new *Service) error {
	if new == nil {
		if IsOrigin(subdomain, old) {
			return fmt.Errorf("You cannot delete this service. It is mandatory.")
		}

		zone.removeService(subdomain, idx)
	} else {
		zone.Services[subdomain][idx] = new
	}

	return nil
}

// removeService removes the service at idx under subdomain, and subdomain
// once it holds no service.
func (zone *Zone) removeService(subdomain Subdomain, idx int) {
	zone.Services[subdomain] = slices.Delete(zone.Services[subdomain], idx, idx+1)
	if len(zone.Services[subdomain]) == 0 {
		delete(zone.Services, subdomain)
	}
}

// RemoveService removes the Service identified by the given id, under the
// given subdomain, whatever it is. Unlike EraseService, it removes the origin
// too: mandatory in a zone, it is not in a zone template.
func (zone *Zone) RemoveService(subdomain Subdomain, id []byte) error {
	subdomain = subdomain.Normalize()
	idx, svc := zone.FindSubdomainService(subdomain, id)
	if svc == nil {
		return fmt.Errorf("service not found")
	}

	zone.removeService(subdomain, idx)
	return nil
}

// EraseService overwrites the Service identified by the given id, under the given subdomain.
// The the new service is nil, it removes the existing Service instead of overwrite it.
func (zone *Zone) EraseService(subdomain Subdomain, id []byte, s *Service) error {
	subdomain = subdomain.Normalize()
	idx, svc := zone.FindSubdomainService(subdomain, id)
	if svc == nil {
		return fmt.Errorf("service not found")
	}

	return zone.eraseService(subdomain, svc, idx, s)
}

func (zone *Zone) EraseServiceWithoutMeta(subdomain Subdomain, id []byte, s ServiceBody) error {
	subdomain = subdomain.Normalize()
	idx, svc := zone.FindSubdomainService(subdomain, id)
	if svc == nil {
		return fmt.Errorf("service not found")
	}

	return zone.eraseService(subdomain, svc, idx, &Service{Service: s, ServiceMeta: svc.ServiceMeta})
}

// FindService finds the Service identified by the given id.
func (z *Zone) FindService(id []byte) (Subdomain, *Service) {
	for subdomain := range z.Services {
		if _, svc := z.FindSubdomainService(subdomain, id); svc != nil {
			return subdomain, svc
		}
	}

	return "", nil
}

// FindSubdomainService finds the Service identified by the given id, only under the given subdomain.
func (z *Zone) FindSubdomainService(subdomain Subdomain, id []byte) (int, *Service) {
	if services, ok := z.Services[subdomain.Normalize()]; ok {
		for k, svc := range services {
			if svc.Id.Equals(id) {
				return k, svc
			}
		}
	}

	return -1, nil
}

type ZoneServices struct {
	Services []*Service `json:"services"`
}

// ZoneWithServicesCheckStatus wraps a Zone with the worst check status for each service.
type ZoneWithServicesCheckStatus struct {
	*Zone
	// ServicesCheckStatus holds the worst check status for each service,
	// keyed by service identifier string. Nil/absent if no results exist yet.
	ServicesCheckStatus map[string]*Status `json:"services_check_status,omitempty"`
}

// RecordEditor adds records to the services of a zone, removes some, and
// changes some.
type RecordEditor interface {
	AddRecords(zone *Zone, origin string, records ...Record) error
	DeleteRecords(zone *Zone, origin string, records ...Record) error
	UpdateRecord(zone *Zone, origin string, oldRecord, newRecord Record) error
}

// ZoneExportFormat names a text form of the records of a zone.
type ZoneExportFormat string

const (
	// ZoneExportAbsolute writes one record per line, with absolute names.
	ZoneExportAbsolute ZoneExportFormat = "absolute"
	// ZoneExportRelative writes one record per line, with names relative to
	// the domain: the text the records are added from.
	ZoneExportRelative ZoneExportFormat = "relative"
	// ZoneExportBind writes a BIND zone file, with $ORIGIN and $TTL.
	ZoneExportBind ZoneExportFormat = "bind"
)

// ParseZoneExportFormat reads the name of an export format, absolute when
// none is given.
func ParseZoneExportFormat(name string) (ZoneExportFormat, error) {
	switch format := ZoneExportFormat(name); format {
	case "":
		return ZoneExportAbsolute, nil
	case ZoneExportAbsolute, ZoneExportRelative, ZoneExportBind:
		return format, nil
	default:
		return "", ValidationError{Msg: fmt.Sprintf("unknown export format %q", name)}
	}
}

type ZoneUsecase interface {
	RecordEditor

	CreateZone(*Zone) error
	DeleteZone(Identifier) error
	DiffZones(*Domain, *Zone, Identifier) ([]*Correction, error)
	ExportZoneFile(*Domain, *Zone, ZoneExportFormat) (string, error)
	GenerateRecords(*Domain, *Zone) []Record
	GetZone(Identifier) (*Zone, error)
	GetZoneMeta(Identifier) (*ZoneMeta, error)
	LoadZoneFromId(domain *Domain, id Identifier) (*Zone, error)
	UpdateZone(Identifier, func(*Zone)) error
}

type ApplyZoneForm struct {
	WantedCorrections []Identifier `json:"wantedCorrections" swaggertype:"array,string"`
	CommitMsg         string       `json:"commitMessage"`
}

type PrepareZoneForm struct {
	WantedCorrections []Identifier `json:"wantedCorrections" swaggertype:"array,string"`
}

type PrepareZoneResponse struct {
	Corrections []*Correction `json:"corrections" binding:"required"`
	NbDiffs     int           `json:"nbDiffs" binding:"required"`
	// SettingsChanges lists the records whose provider settings the
	// corrections change, which the user did not ask for.
	SettingsChanges []*SettingsChange `json:"settingsChanges,omitempty"`
}
