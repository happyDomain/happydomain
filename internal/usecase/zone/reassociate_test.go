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

package zone

import (
	"errors"
	"slices"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

// testEnricherService is a mock service body that implements MetadataEnricher.
type testEnricherService struct {
	ExtraField string
	Record     *dns.A
}

func (s *testEnricherService) GetNbResources() int { return 1 }
func (s *testEnricherService) GenComment() string  { return s.ExtraField }
func (s *testEnricherService) GetRecords(domain string, ttl uint32, origin string) ([]happydns.Record, error) {
	return []happydns.Record{s.Record}, nil
}
func (s *testEnricherService) EnrichFromPrevious(old happydns.ServiceBody) {
	if prev, ok := old.(*testEnricherService); ok {
		s.ExtraField = prev.ExtraField
	}
}

// testSimpleService is a mock service body without MetadataEnricher.
type testSimpleService struct {
	Record *dns.A
}

func (s *testSimpleService) GetNbResources() int { return 1 }
func (s *testSimpleService) GenComment() string  { return "" }
func (s *testSimpleService) GetRecords(domain string, ttl uint32, origin string) ([]happydns.Record, error) {
	if s.Record == nil {
		return nil, errors.New("no A record defined")
	}
	return []happydns.Record{s.Record}, nil
}

func makeIdentifier(b byte) happydns.Identifier {
	return happydns.Identifier{b}
}

func TestReassociateMetadata_UnambiguousMatch(t *testing.T) {
	oldId := makeIdentifier(1)
	oldSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:          oldId,
			Type:        "svcs.testSimpleService",
			Domain:      "www",
			UserComment: "my web server",
		},
		Service: &testSimpleService{Record: &dns.A{A: []byte{1, 2, 3, 4}}},
	}

	newSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:     makeIdentifier(99),
			Type:   "svcs.testSimpleService",
			Domain: "www",
		},
		Service: &testSimpleService{Record: &dns.A{A: []byte{1, 2, 3, 4}}},
	}

	dn := happydns.Subdomain("www")
	oldServices := map[happydns.Subdomain][]*happydns.Service{dn: {oldSvc}}
	newServices := map[happydns.Subdomain][]*happydns.Service{dn: {newSvc}}

	ReassociateMetadata(oldServices, newServices, "example.com.", 300)

	if !newSvc.Id.Equals(oldId) {
		t.Errorf("expected Id to be transferred, got %v", newSvc.Id)
	}
	if newSvc.UserComment != "my web server" {
		t.Errorf("expected UserComment to be transferred, got %q", newSvc.UserComment)
	}
}

func TestReassociateMetadata_EnrichFromPrevious(t *testing.T) {
	oldId := makeIdentifier(2)
	oldSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:   oldId,
			Type: "svcs.testEnricherService",
		},
		Service: &testEnricherService{
			ExtraField: "preserved-value",
			Record:     &dns.A{A: []byte{10, 0, 0, 1}},
		},
	}

	newSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:   makeIdentifier(88),
			Type: "svcs.testEnricherService",
		},
		Service: &testEnricherService{
			ExtraField: "",
			Record:     &dns.A{A: []byte{10, 0, 0, 1}},
		},
	}

	dn := happydns.Subdomain("")
	oldServices := map[happydns.Subdomain][]*happydns.Service{dn: {oldSvc}}
	newServices := map[happydns.Subdomain][]*happydns.Service{dn: {newSvc}}

	ReassociateMetadata(oldServices, newServices, "example.com.", 300)

	if !newSvc.Id.Equals(oldId) {
		t.Errorf("expected Id to be transferred, got %v", newSvc.Id)
	}

	enriched := newSvc.Service.(*testEnricherService)
	if enriched.ExtraField != "preserved-value" {
		t.Errorf("expected ExtraField to be enriched, got %q", enriched.ExtraField)
	}
}

func TestReassociateMetadata_AmbiguousMatch(t *testing.T) {
	// Two services of the same type on the same subdomain
	oldSvc1 := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:          makeIdentifier(1),
			Type:        "svcs.testSimpleService",
			UserComment: "server-A",
		},
		Service: &testSimpleService{Record: &dns.A{A: []byte{1, 1, 1, 1}}},
	}
	oldSvc2 := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:          makeIdentifier(2),
			Type:        "svcs.testSimpleService",
			UserComment: "server-B",
		},
		Service: &testSimpleService{Record: &dns.A{A: []byte{2, 2, 2, 2}}},
	}

	newSvc1 := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:   makeIdentifier(77),
			Type: "svcs.testSimpleService",
		},
		Service: &testSimpleService{Record: &dns.A{A: []byte{2, 2, 2, 2}}},
	}
	newSvc2 := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:   makeIdentifier(78),
			Type: "svcs.testSimpleService",
		},
		Service: &testSimpleService{Record: &dns.A{A: []byte{1, 1, 1, 1}}},
	}

	dn := happydns.Subdomain("lb")
	oldServices := map[happydns.Subdomain][]*happydns.Service{dn: {oldSvc1, oldSvc2}}
	newServices := map[happydns.Subdomain][]*happydns.Service{dn: {newSvc1, newSvc2}}

	ReassociateMetadata(oldServices, newServices, "example.com.", 300)

	// newSvc1 has IP 2.2.2.2 -> should match oldSvc2
	if newSvc1.UserComment != "server-B" {
		t.Errorf("expected newSvc1 to get server-B comment, got %q", newSvc1.UserComment)
	}
	if !newSvc1.Id.Equals(makeIdentifier(2)) {
		t.Errorf("expected newSvc1 to get oldSvc2's Id")
	}

	// newSvc2 has IP 1.1.1.1 -> should match oldSvc1
	if newSvc2.UserComment != "server-A" {
		t.Errorf("expected newSvc2 to get server-A comment, got %q", newSvc2.UserComment)
	}
	if !newSvc2.Id.Equals(makeIdentifier(1)) {
		t.Errorf("expected newSvc2 to get oldSvc1's Id")
	}
}

func TestReassociateMetadata_NoMatch(t *testing.T) {
	oldSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:          makeIdentifier(1),
			Type:        "svcs.testSimpleService",
			UserComment: "should not transfer",
		},
		Service: &testSimpleService{Record: &dns.A{A: []byte{1, 2, 3, 4}}},
	}

	// New service has a different type
	newSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:   makeIdentifier(50),
			Type: "svcs.testEnricherService",
		},
		Service: &testEnricherService{Record: &dns.A{A: []byte{1, 2, 3, 4}}},
	}

	dn := happydns.Subdomain("www")
	oldServices := map[happydns.Subdomain][]*happydns.Service{dn: {oldSvc}}
	newServices := map[happydns.Subdomain][]*happydns.Service{dn: {newSvc}}

	ReassociateMetadata(oldServices, newServices, "example.com.", 300)

	// Should NOT have transferred
	if newSvc.Id.Equals(makeIdentifier(1)) {
		t.Errorf("Id should not have been transferred for mismatched types")
	}
	if newSvc.UserComment != "" {
		t.Errorf("UserComment should not have been transferred, got %q", newSvc.UserComment)
	}
}

func TestReassociateMetadata_TtlTransfer(t *testing.T) {
	defaultTTL := uint32(300)
	serviceTTL := uint32(600)

	record := &dns.A{
		Hdr: dns.RR_Header{Ttl: 0}, // means "use zone default"
		A:   []byte{10, 0, 0, 1},
	}

	oldSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:   makeIdentifier(1),
			Type: "svcs.testSimpleService",
			Ttl:  serviceTTL,
		},
		Service: &testSimpleService{Record: &dns.A{A: []byte{10, 0, 0, 1}}},
	}

	newSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:   makeIdentifier(50),
			Type: "svcs.testSimpleService",
		},
		Service: &testSimpleService{Record: record},
	}

	dn := happydns.Subdomain("www")
	oldServices := map[happydns.Subdomain][]*happydns.Service{dn: {oldSvc}}
	newServices := map[happydns.Subdomain][]*happydns.Service{dn: {newSvc}}

	ReassociateMetadata(oldServices, newServices, "example.com.", defaultTTL)

	if newSvc.Ttl != serviceTTL {
		t.Errorf("expected Ttl %d, got %d", serviceTTL, newSvc.Ttl)
	}

	// The record had TTL 0 (zone default), after transfer it should be set to defaultTTL
	if record.Hdr.Ttl != defaultTTL {
		t.Errorf("expected record TTL to be set to defaultTTL %d, got %d", defaultTTL, record.Hdr.Ttl)
	}
}

// An old service gives its id to the new service giving its records,
// whatever their order, and to no other.
func TestReassociateMetadata_SameRecordsFirst(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		oldId := makeIdentifier(3)
		oldSvc := &happydns.Service{
			ServiceMeta: happydns.ServiceMeta{Id: oldId, Type: "svcs.testSimpleService", UserComment: "kept"},
			Service:     &testSimpleService{Record: &dns.A{A: []byte{1, 2, 3, 4}}},
		}
		other := &happydns.Service{
			ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(97), Type: "svcs.testSimpleService"},
			Service:     &testSimpleService{Record: &dns.A{A: []byte{5, 6, 7, 8}}},
		}
		same := &happydns.Service{
			ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(98), Type: "svcs.testSimpleService"},
			Service:     &testSimpleService{Record: &dns.A{A: []byte{1, 2, 3, 4}}},
		}
		newSvcs := []*happydns.Service{other, same}
		if reversed {
			newSvcs = []*happydns.Service{same, other}
		}

		dn := happydns.Subdomain("www")
		ReassociateMetadata(map[happydns.Subdomain][]*happydns.Service{dn: {oldSvc}}, map[happydns.Subdomain][]*happydns.Service{dn: newSvcs}, "example.com.", 300)

		if !same.Id.Equals(oldId) || same.UserComment != "kept" {
			t.Errorf("reversed=%v: the service giving the same records got id %v, comment %q; want %v, %q", reversed, same.Id, same.UserComment, oldId, "kept")
		}
		if other.Id.Equals(oldId) || other.UserComment != "" {
			t.Errorf("reversed=%v: the other service got id %v, comment %q", reversed, other.Id, other.UserComment)
		}
	}
}

// With no service giving its records, an old service among several new ones
// of its type gives its id to none: which one it was is unknown.
func TestReassociateMetadata_AmbiguousGivesNothing(t *testing.T) {
	oldId := makeIdentifier(3)
	oldSvc := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Id: oldId, Type: "svcs.testSimpleService"},
		Service:     &testSimpleService{Record: &dns.A{A: []byte{1, 2, 3, 4}}},
	}
	newSvcs := []*happydns.Service{
		{
			ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(97), Type: "svcs.testSimpleService"},
			Service:     &testSimpleService{Record: &dns.A{A: []byte{5, 6, 7, 8}}},
		},
		{
			ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(98), Type: "svcs.testSimpleService"},
			Service:     &testSimpleService{Record: &dns.A{A: []byte{9, 10, 11, 12}}},
		},
	}

	dn := happydns.Subdomain("www")
	ReassociateMetadata(map[happydns.Subdomain][]*happydns.Service{dn: {oldSvc}}, map[happydns.Subdomain][]*happydns.Service{dn: newSvcs}, "example.com.", 300)

	for _, svc := range newSvcs {
		if svc.Id.Equals(oldId) {
			t.Errorf("a new service got the old id %v", oldId)
		}
	}
}

// Re-analyzed, the keys of the addresses of a domain, all on that domain,
// each keep their username, which no record gives.
func TestReassociateMetadata_KeepsTheUsernameOfEachKey(t *testing.T) {
	key := func(username, publicKey string) *happydns.Service {
		return &happydns.Service{
			ServiceMeta: happydns.ServiceMeta{Type: "abstract.OpenPGP"},
			Service: &abstract.OpenPGP{
				Username: username,
				Record: &dns.OPENPGPKEY{
					Hdr:       dns.RR_Header{Name: helpers.EmailIdentifier(map[string]string{"AQID": "alice", "BAUG": "bob"}[publicKey]) + "._openpgpkey", Rrtype: dns.TypeOPENPGPKEY, Class: dns.ClassINET, Ttl: 300},
					PublicKey: publicKey,
				},
			},
		}
	}
	old := []*happydns.Service{key("alice", "AQID"), key("bob", "BAUG")}
	analyzed := []*happydns.Service{key("", "BAUG"), key("", "AQID")}

	ReassociateMetadata(map[happydns.Subdomain][]*happydns.Service{"": old}, map[happydns.Subdomain][]*happydns.Service{"": analyzed}, "example.com.", 300)

	for _, s := range analyzed {
		got := s.Service.(*abstract.OpenPGP)
		want := map[string]string{"AQID": "alice", "BAUG": "bob"}[got.Record.PublicKey]
		if got.Username != want {
			t.Errorf("key %s re-analyzed: username %q, want %q", got.Record.PublicKey, got.Username, want)
		}
	}
}

// A legacy body whose record is nil gives no records,
// and its metadata still goes to the single service of its type.
func TestServiceRData_LegacyBodyGivesNoRecords(t *testing.T) {
	legacy := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(1), Type: "svcs.testSimpleService", UserComment: "legacy"},
		Service:     &testSimpleService{},
	}
	if parts, ok := serviceRData(legacy, "example.com."); ok {
		t.Errorf("records of a legacy body: %q, want none", parts)
	}

	analyzed := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(99), Type: "svcs.testSimpleService"},
		Service:     &testSimpleService{Record: &dns.A{A: []byte{1, 2, 3, 4}}},
	}
	ReassociateMetadata(map[happydns.Subdomain][]*happydns.Service{"": {legacy}}, map[happydns.Subdomain][]*happydns.Service{"": {analyzed}}, "example.com.", 300)
	if !analyzed.Id.Equals(legacy.Id) || analyzed.UserComment != "legacy" {
		t.Errorf("metadata of the legacy service not transferred: id %v, comment %q", analyzed.Id, analyzed.UserComment)
	}
}

// testMultiService is a mock service body holding several A records.
type testMultiService struct {
	Records []*dns.A
}

func (s *testMultiService) GetNbResources() int { return len(s.Records) }
func (s *testMultiService) GenComment() string  { return "" }
func (s *testMultiService) GetRecords(domain string, ttl uint32, origin string) (rrs []happydns.Record, err error) {
	for _, rr := range s.Records {
		rrs = append(rrs, rr)
	}
	return
}

func multiService(id byte, comment string, ips ...byte) *happydns.Service {
	body := &testMultiService{}
	for _, ip := range ips {
		body.Records = append(body.Records, &dns.A{Hdr: dns.RR_Header{Name: "", Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300}, A: []byte{192, 0, 2, ip}})
	}
	return &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(id), Type: "svcs.testMultiService", Domain: "www", UserComment: comment},
		Service:     body,
	}
}

// A service an edit splits in two keeps its metadata in the new service
// holding most of its records, the other one gets an id of its own.
func TestReplaceService_SplitKeepsMetadataInLargestPart(t *testing.T) {
	edited := multiService(1, "web", 1, 2, 3)
	zone := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{"www": {edited}}}

	// The edit changed 192.0.2.1 into 192.0.2.4, analyzed apart.
	small := multiService(10, "", 4)
	large := multiService(11, "", 2, 3)
	replaceService(zone, "www", edited, []*happydns.Service{small, large}, "example.com.")

	if !large.Id.Equals(makeIdentifier(1)) || large.UserComment != "web" {
		t.Errorf("largest part: id %v, comment %q, want the id and comment of the edited service", large.Id, large.UserComment)
	}
	if small.Id.Equals(makeIdentifier(1)) || small.UserComment != "" {
		t.Errorf("other part: id %v, comment %q, want its own id and no comment", small.Id, small.UserComment)
	}
	if len(zone.Services["www"]) != 2 {
		t.Errorf("zone services: %v, want both parts", zone.Services["www"])
	}
}

// Once a new service matches an old one by its records, the single old and
// the single new service left are paired: the changed service keeps its
// metadata.
func TestReassociateMetadata_PairsTheChangedServiceLeft(t *testing.T) {
	kept := multiService(1, "kept", 1)
	changed := multiService(2, "changed", 2)

	newKept := multiService(11, "", 1)
	newChanged := multiService(12, "", 3)

	ReassociateMetadata(
		map[happydns.Subdomain][]*happydns.Service{"www": {kept, changed}},
		map[happydns.Subdomain][]*happydns.Service{"www": {newChanged, newKept}},
		"example.com.", 300,
	)

	if !newKept.Id.Equals(kept.Id) || newKept.UserComment != "kept" {
		t.Errorf("unchanged service: id %v, comment %q, want %v %q", newKept.Id, newKept.UserComment, kept.Id, "kept")
	}
	if !newChanged.Id.Equals(changed.Id) || newChanged.UserComment != "changed" {
		t.Errorf("changed service: id %v, comment %q, want %v %q", newChanged.Id, newChanged.UserComment, changed.Id, "changed")
	}
}

// Records differing only by their owner name, as the keys of two addresses
// sharing one key, match the old service of their own name.
func TestReassociateMetadata_SameRDataOnAnotherName(t *testing.T) {
	named := func(id byte, name, comment string) *happydns.Service {
		return &happydns.Service{
			ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(id), Type: "svcs.testSimpleService", UserComment: comment},
			Service:     &testSimpleService{Record: &dns.A{Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300}, A: []byte{192, 0, 2, 1}}},
		}
	}
	bob, alice := named(1, "bob", "bob"), named(2, "alice", "alice")
	newAlice, newBob := named(11, "alice", ""), named(12, "bob", "")

	ReassociateMetadata(
		map[happydns.Subdomain][]*happydns.Service{"": {bob, alice}},
		map[happydns.Subdomain][]*happydns.Service{"": {newAlice, newBob}},
		"example.com.", 300,
	)

	if !newAlice.Id.Equals(alice.Id) || newAlice.UserComment != "alice" {
		t.Errorf("alice: id %v, comment %q, want %v %q", newAlice.Id, newAlice.UserComment, alice.Id, "alice")
	}
	if !newBob.Id.Equals(bob.Id) || newBob.UserComment != "bob" {
		t.Errorf("bob: id %v, comment %q, want %v %q", newBob.Id, newBob.UserComment, bob.Id, "bob")
	}
}

// A key rotated beside a key added on the same domain: the rotated key keeps
// the metadata of the old one, which its owner name ties it to; the added
// key gets none.
func TestReassociateMetadata_PairsByOwnerName(t *testing.T) {
	key := func(id byte, username, publicKey, comment string) *happydns.Service {
		return &happydns.Service{
			ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(id), Type: "abstract.OpenPGP", UserComment: comment},
			Service: &abstract.OpenPGP{Record: &dns.OPENPGPKEY{
				Hdr:       dns.RR_Header{Name: helpers.EmailIdentifier(username) + "._openpgpkey", Rrtype: dns.TypeOPENPGPKEY, Class: dns.ClassINET, Ttl: 300},
				PublicKey: publicKey,
			}},
		}
	}

	for _, reversed := range []bool{false, true} {
		alice := key(1, "alice", "AQID", "Alice")
		rotated := key(11, "alice", "CQoL", "")
		bob := key(12, "bob", "BAUG", "")
		analyzed := []*happydns.Service{bob, rotated}
		if reversed {
			analyzed = []*happydns.Service{rotated, bob}
		}

		ReassociateMetadata(
			map[happydns.Subdomain][]*happydns.Service{"": {alice}},
			map[happydns.Subdomain][]*happydns.Service{"": analyzed},
			"example.com.", 300,
		)

		if !rotated.Id.Equals(alice.Id) || rotated.UserComment != "Alice" {
			t.Errorf("reversed=%v: rotated key: id %v, comment %q, want %v %q", reversed, rotated.Id, rotated.UserComment, alice.Id, "Alice")
		}
		if bob.Id.Equals(alice.Id) || bob.UserComment != "" {
			t.Errorf("reversed=%v: added key: id %v, comment %q, want its own and none", reversed, bob.Id, bob.UserComment)
		}
	}
}

// Split in a part of its type holding one record and a part of another type
// holding most of them, a service keeps its metadata in the largest part.
func TestReplaceService_SplitPrefersLargestPartOverItsType(t *testing.T) {
	edited := multiService(1, "web", 1, 2, 3, 4, 5)
	zone := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{"www": {edited}}}

	small := multiService(10, "", 6)
	large := multiService(11, "", 2, 3, 4, 5)
	large.Type = "svcs.testOtherService"
	replaceService(zone, "www", edited, []*happydns.Service{small, large}, "example.com.")

	if !large.Id.Equals(makeIdentifier(1)) || large.UserComment != "web" {
		t.Errorf("largest part: id %v, comment %q, want the id and comment of the edited service", large.Id, large.UserComment)
	}
	if small.Id.Equals(makeIdentifier(1)) {
		t.Errorf("part of the same type: id %v, want its own", small.Id)
	}
}

// A record of the edited service counts once, however many times a part
// repeats it.
func TestLargestPart_CountsEachRecordOnce(t *testing.T) {
	edited := multiService(1, "web", 1, 2, 3)
	repeating := multiService(10, "", 1, 1, 1)
	holding := multiService(11, "", 2, 3)

	if heir := largestPart(edited, []*happydns.Service{repeating, holding}, "example.com."); heir != holding {
		t.Errorf("largest part: %v, want the one holding two records of the edited service", heir)
	}
}

// Split in parts none of which keeps one of its records whole (written
// otherwise, e.g. absolute instead of relative), a service keeps its metadata
// in the part sharing most of its owner names.
func TestLargestPart_FallsBackToOwnerNames(t *testing.T) {
	edited := multiService(1, "web", 1, 2, 3)
	small := multiService(10, "", 4)
	large := multiService(11, "", 5, 6)

	if heir := largestPart(edited, []*happydns.Service{small, large}, "example.com."); heir != large {
		t.Errorf("largest part: %v, want the one sharing the most owner names", heir)
	}
}

// Deleting the last record of a service removes it from the zone.
func TestReplaceService_NoPartLeft(t *testing.T) {
	edited := multiService(1, "web", 1)
	zone := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{"www": {edited}}}

	replaceService(zone, "www", edited, nil, "example.com.")

	if len(zone.Services["www"]) != 0 {
		t.Errorf("zone services: %v, want none", zone.Services["www"])
	}
}

// Pairing the closest services first unties the others: the changed services
// left each keep the metadata of their own.
func TestReassociateMetadata_PairsRoundAfterRound(t *testing.T) {
	z, x, w := multiService(1, "z", 1, 2), multiService(2, "x", 3), multiService(3, "w", 9)
	y1, y2, y3 := multiService(11, "", 1, 2, 3), multiService(12, "", 3, 4), multiService(13, "", 8)

	ReassociateMetadata(
		map[happydns.Subdomain][]*happydns.Service{"www": {z, x, w}},
		map[happydns.Subdomain][]*happydns.Service{"www": {y3, y2, y1}},
		"example.com.", 300,
	)

	for _, tc := range []struct{ got, want *happydns.Service }{{y1, z}, {y2, x}, {y3, w}} {
		if !tc.got.Id.Equals(tc.want.Id) || tc.got.UserComment != tc.want.UserComment {
			t.Errorf("id %v, comment %q, want %v %q", tc.got.Id, tc.got.UserComment, tc.want.Id, tc.want.UserComment)
		}
	}
}

// testCNAMEService is a service body holding a single CNAME record.
type testCNAMEService struct {
	Record *dns.CNAME
}

func (s *testCNAMEService) GetNbResources() int { return 1 }
func (s *testCNAMEService) GenComment() string  { return "" }
func (s *testCNAMEService) GetRecords(domain string, ttl uint32, origin string) ([]happydns.Record, error) {
	return []happydns.Record{s.Record}, nil
}

// Services publishing the same records are the same, whether their bodies
// store names relative to their subdomain or absolute, in the RDATA as well.
func TestServiceRData_ComparesRecordsAsPublished(t *testing.T) {
	cname := func(name, target string) *happydns.Service {
		return &happydns.Service{
			ServiceMeta: happydns.ServiceMeta{Type: "svcs.testCNAMEService", Domain: "www"},
			Service: &testCNAMEService{Record: &dns.CNAME{
				Hdr:    dns.RR_Header{Name: name, Rrtype: dns.TypeCNAME, Class: dns.ClassINET, Ttl: 300},
				Target: target,
			}},
		}
	}

	relative, ok := serviceRData(cname("", "web"), "example.com.")
	if !ok {
		t.Fatal("serviceRData of a relative CNAME: no records")
	}
	absolute, ok := serviceRData(cname("WWW.Example.COM.", "web.example.com."), "example.com.")
	if !ok {
		t.Fatal("serviceRData of an absolute CNAME: no records")
	}
	if !slices.Equal(relative, absolute) {
		t.Errorf("serviceRData: %q relative, %q absolute, want the same", relative, absolute)
	}
}
