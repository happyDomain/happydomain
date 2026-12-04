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

package database

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
)

// migrateFrom15 drops from the stored services the optional records their
// editor was given as stubs and left unfilled.
//
// The records of a service used to be filtered when they were listed; they
// now come from its body as it is stored, which keeps only the records it
// publishes. Zones and zone templates both store services.
func migrateFrom15(s *KVStorage) error {
	zones, err := dropStoredStubs[happydns.ZoneMessage](s, zonePrimaryPrefix, func(z *happydns.ZoneMessage) map[happydns.Subdomain][]*happydns.ServiceMessage {
		return z.Services
	})
	if err != nil {
		return err
	}
	templates, err := dropStoredStubs[happydns.ZoneTemplateMessage](s, zonetplPrimaryPrefix, func(t *happydns.ZoneTemplateMessage) map[happydns.Subdomain][]*happydns.ServiceMessage {
		return t.Services
	})
	if err != nil {
		return err
	}

	log.Printf("migrateFrom15: dropped the unfilled records of %d zones and %d zone templates", zones, templates)
	return nil
}

// dropStoredStubs rewrites each item stored under prefix whose services held
// a stub, and gives how many it rewrote.
func dropStoredStubs[T any](s *KVStorage, prefix string, servicesOf func(*T) map[happydns.Subdomain][]*happydns.ServiceMessage) (int, error) {
	iter := NewKVIterator[T](s.db, s.db.Search(prefix))
	defer iter.Close()

	toUpdate := map[string]*T{}
	for iter.Next() {
		item := iter.Item()
		if item == nil {
			continue
		}

		changed := false
		for _, svcs := range servicesOf(item) {
			for _, msg := range svcs {
				if msg != nil && dropServiceStubs(iter.Key(), msg) {
					changed = true
				}
			}
		}
		if changed {
			toUpdate[iter.Key()] = item
		}
	}
	if err := iter.Err(); err != nil {
		return 0, err
	}

	for key, item := range toUpdate {
		if err := s.db.Put(key, item); err != nil {
			return 0, fmt.Errorf("migrateFrom15: write %q: %w", key, err)
		}
	}
	return len(toUpdate), nil
}

// dropServiceStubs drops the stubs of the service in msg, and tells whether
// it did. A service that cannot be decoded is left as it is.
func dropServiceStubs(key string, msg *happydns.ServiceMessage) bool {
	svc, err := serviceUC.DecodeService(msg)
	if err != nil {
		log.Printf("migrateFrom15: %q: service %s kept as it is: %v", key, msg.Type, err)
		return false
	}

	before, err := json.Marshal(svc.Service)
	if err != nil {
		return false
	}
	happydns.DropStubRecords(svc.Service)
	after, err := json.Marshal(svc.Service)
	if err != nil || bytes.Equal(before, after) {
		return false
	}

	msg.Service = after
	return true
}
