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

package zoneimport_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/storage"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	zoneServiceUC "git.happydns.org/happyDomain/internal/usecase/zone_service"
	"git.happydns.org/happyDomain/internal/usecase/zoneimport"
	"git.happydns.org/happyDomain/internal/usecase/zonetemplate"
	"git.happydns.org/happyDomain/model"
	_ "git.happydns.org/happyDomain/services"
	"git.happydns.org/happyDomain/services/abstract"
)

// records edits the records of a zone, as the zone use cases do.
type records struct {
	add *zoneUC.AddRecordUsecase
	del *zoneUC.DeleteRecordUsecase
	upd *zoneUC.UpdateRecordUsecase
}

func (r records) AddRecord(zone *happydns.Zone, origin string, record happydns.Record) error {
	return r.add.Add(zone, origin, record)
}

func (r records) DeleteRecord(zone *happydns.Zone, origin string, record happydns.Record) error {
	return r.del.Delete(zone, origin, record)
}

func (r records) UpdateRecord(zone *happydns.Zone, origin string, oldRecord, newRecord happydns.Record) error {
	return r.upd.Update(zone, origin, oldRecord, newRecord)
}

// zones runs the actions on the zone given and saves it, telling how many
// ran.
type zones struct {
	store storage.Storage
	acts  int
}

func (z *zones) ActionOnEditableZone(user *happydns.User, domain *happydns.Domain, zone *happydns.Zone, act func(*happydns.Zone) error) (*happydns.Zone, error) {
	z.acts++
	if err := act(zone); err != nil {
		return nil, err
	}
	return zone, z.store.UpdateZone(zone)
}

type fixture struct {
	store     storage.Storage
	zones     *zones
	templates *zonetemplate.Service
	uc        *zoneimport.Service
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}

	search := serviceUC.NewSearchRecordUsecase()
	add := zoneUC.NewAddRecordUsecase()
	del := zoneUC.NewDeleteRecordUsecase(search)
	f := &fixture{store: store, zones: &zones{store: store}}
	f.templates = zonetemplate.NewService(
		store,
		serviceUC.NewValidateServiceUsecase(),
		records{add: add, del: del, upd: zoneUC.NewUpdateRecordUsecase(add, del, search)},
		0,
	)
	f.uc = f.service(f.zones)
	return f
}

// service builds a use case on the templates and the storage of the
// fixture, editing the zones through zones.
func (f *fixture) service(zones zoneimport.EditableZoneActor) *zoneimport.Service {
	return zoneimport.NewService(serviceUC.NewValidateServiceUsecase(), f.templates, zones, f.store)
}

var (
	alice = &happydns.User{Id: happydns.Identifier{0x01}, Email: "alice@example.org"}
	bob   = &happydns.User{Id: happydns.Identifier{0x02}, Email: "bob@example.org"}
)

const sourceZone = `$ORIGIN example.com.
$TTL 3600
@     IN SOA ns1.provider.net. hostmaster.example.com. 1 7200 3600 1209600 3600
@     IN NS  ns1.provider.net.
@     IN MX  10 mail.example.com.
@     IN TXT "v=spf1 include:_spf.example.com ~all"
www   IN CNAME example.com.
mail  IN A   192.0.2.1
`

// originRecords are the SOA and the NS of sourceZone, relative to it.
var originRecords = []string{
	"@ 3600 IN SOA ns1.provider.net. hostmaster.example.com. 1 7200 3600 1209600 3600",
	"@ 3600 IN NS ns1.provider.net.",
}

// templateZone is sourceZone without its origin, as most templates are.
var templateZone = strings.Join(slices.DeleteFunc(strings.SplitAfter(sourceZone, "\n"), func(line string) bool {
	return strings.Contains(line, " SOA ") || strings.Contains(line, " NS ")
}), "")

// newZone analyzes a zone file into a zone stored under origin.
func (f *fixture) newZone(t *testing.T, origin, text string) (*happydns.Domain, *happydns.Zone) {
	t.Helper()
	zp := dns.NewZoneParser(strings.NewReader(text), origin, "")
	var rrs []happydns.Record
	for rr, ok := zp.Next(); ok; rr, ok = zp.Next() {
		rrs = append(rrs, rr)
	}
	if err := zp.Err(); err != nil {
		t.Fatal(err)
	}

	services, ttl, err := serviceanalyzer.AnalyzeZone(origin, rrs)
	if err != nil {
		t.Fatal(err)
	}
	zone := &happydns.Zone{ZoneMeta: happydns.ZoneMeta{DefaultTTL: ttl}, Services: services}
	if err := f.store.CreateZone(zone); err != nil {
		t.Fatal(err)
	}
	return &happydns.Domain{Id: happydns.Identifier{0x10}, Owner: alice.Id, DomainName: origin, ZoneHistory: []happydns.Identifier{zone.Id}}, zone
}

// recordsOf lists the records of a zone, as text, sorted.
func recordsOf(t *testing.T, origin string, zone *happydns.Zone) []string {
	t.Helper()
	rrs := zoneUC.NewListRecordsUsecase().List(&happydns.Domain{DomainName: origin}, zone)
	var ret []string
	for _, rr := range rrs {
		hdr := rr.Header()
		ret = append(ret, strings.TrimPrefix(rr.String(), hdr.String()))
		ret[len(ret)-1] = hdr.Name + " " + dns.TypeToString[hdr.Rrtype] + " " + ret[len(ret)-1]
	}
	slices.Sort(ret)
	return ret
}

func (f *fixture) template(t *testing.T, user *happydns.User, name string) *happydns.ZoneTemplate {
	t.Helper()
	tpl, err := f.templates.ImportZoneTemplate(user, happydns.ZoneTemplateInput{Name: name}, "", strings.NewReader(templateZone))
	if err != nil {
		t.Fatal(err)
	}
	return tpl
}

const targetZone = `$ORIGIN target.org.
$TTL 3600
@     IN SOA ns1.host.net. hostmaster.target.org. 1 7200 3600 1209600 3600
@     IN NS  ns1.host.net.
@     IN MX  10 mx.old.net.
www   IN A   198.51.100.1
blog  IN A   198.51.100.2
`

func TestApplyMerge(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	domain, zone := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"blog.target.org. A 198.51.100.2",
		"mail.target.org. A 192.0.2.1",
		"target.org. MX 10 mail.target.org.",
		"target.org. NS ns1.host.net.",
		"target.org. SOA ns1.host.net. hostmaster.target.org. 1 7200 3600 1209600 3600",
		"target.org. TXT \"v=spf1 include:_spf.example.com ~all\"",
		"www.target.org. CNAME target.org.",
	}
	if got := recordsOf(t, "target.org.", zone); !slices.Equal(got, want) {
		t.Errorf("records after merge:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	stored, err := f.store.GetZone(zone.Id)
	if err != nil || len(stored.Services["www"]) != 1 {
		t.Errorf("stored zone = %v, %v; want the merged zone saved", stored, err)
	}

	// Applied again, it changes nothing.
	again, err := f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge})
	if err != nil {
		t.Fatal(err)
	}
	if got := recordsOf(t, "target.org.", again); !slices.Equal(got, want) {
		t.Errorf("records after a second merge:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A name publishes a single DMARC, MTA-STS or TLS-RPT policy: the one of the
// template replaces the one of the zone, as the SPF directives of both are
// merged.
func TestApplyMergeReplacesThePolicies(t *testing.T) {
	for _, tc := range []struct {
		name, zone, template, want string
	}{
		{"DMARC", `_dmarc IN TXT "v=DMARC1; p=none"`, `_dmarc 3600 IN TXT "v=DMARC1; p=reject"`, "p=reject"},
		{"MTA-STS", `_mta-sts IN TXT "v=STSv1; id=zone"`, `_mta-sts 3600 IN TXT "v=STSv1; id=template"`, "id=template"},
		{"TLS-RPT", `_smtp._tls IN TXT "v=TLSRPTv1; rua=mailto:tls@target.org"`, `_smtp._tls 3600 IN TXT "v=TLSRPTv1; rua=mailto:tls@example.com"`, "rua=mailto:tls@example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			tpl := f.template(t, alice, "mail")
			domain, zone := f.newZone(t, "target.org.", `$ORIGIN target.org.
$TTL 3600
@      IN SOA ns1.host.net. hostmaster.target.org. 1 7200 3600 1209600 3600
@      IN NS  ns1.host.net.
@      IN TXT "v=spf1 ip4:198.51.100.1 -all"
`+tc.zone+"\n")
			if _, err := f.templates.AddZoneTemplateRecords(alice, tpl.Id, []string{tc.template}); err != nil {
				t.Fatal(err)
			}

			zone, err := f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge})
			if err != nil {
				t.Fatal(err)
			}

			prefix := strings.Fields(tc.zone)[0] + ".target.org. TXT"
			var policies, spf []string
			for _, rr := range recordsOf(t, "target.org.", zone) {
				if strings.HasPrefix(rr, prefix) {
					policies = append(policies, rr)
				}
				if strings.Contains(rr, "v=spf1") {
					spf = append(spf, rr)
				}
			}
			if len(policies) != 1 || !strings.Contains(policies[0], tc.want) {
				t.Errorf("%s records after merge = %v, want only the policy of the template", tc.name, policies)
			}
			if len(spf) != 1 || !strings.Contains(spf[0], "ip4:198.51.100.1") || !strings.Contains(spf[0], "include:_spf.example.com") {
				t.Errorf("SPF records after merge = %v, want one record with the directives of both", spf)
			}
		})
	}
}

func TestApplyOverwrite(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, nil, "global")
	domain, zone := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZoneTemplate(bob, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportOverwrite})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"mail.target.org. A 192.0.2.1",
		"target.org. MX 10 mail.target.org.",
		"target.org. NS ns1.host.net.",
		"target.org. SOA ns1.host.net. hostmaster.target.org. 1 7200 3600 1209600 3600",
		"target.org. TXT \"v=spf1 include:_spf.example.com ~all\"",
		"www.target.org. CNAME target.org.",
	}
	if got := recordsOf(t, "target.org.", zone); !slices.Equal(got, want) {
		t.Errorf("records after overwrite:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if f.zones.acts != 1 {
		t.Errorf("the template was applied through %d actions on an editable zone, want 1", f.zones.acts)
	}
}

func TestApplyRefusals(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mine")
	domain, zone := f.newZone(t, "target.org.", targetZone)

	if _, err := f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: "replace"}); err == nil {
		t.Error("ApplyZoneTemplate with an unknown mode succeeded")
	}
	if _, err := f.uc.ApplyZoneTemplate(bob, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge}); !errors.Is(err, happydns.ErrZoneTemplateNotFound) {
		t.Errorf("ApplyZoneTemplate of the template of another = %v, want not found", err)
	}
	if f.zones.acts != 0 {
		t.Errorf("a refused template changed the zone %d times", f.zones.acts)
	}
}

// Services following the default TTL of the template keep it in a zone of
// another default TTL.
func TestApplyKeepsTheTTL(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	domain, zone := f.newZone(t, "target.org.", strings.Replace(targetZone, "$TTL 3600", "$TTL 300", 1))

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge})
	if err != nil {
		t.Fatal(err)
	}
	if got := zone.Services["mail"][0].Ttl; got != 3600 {
		t.Errorf("TTL of the service of the template = %d, want 3600", got)
	}
	if got := zone.Services["blog"][0].Ttl; got != 0 {
		t.Errorf("TTL of the service of the zone = %d, want 0, the default of the zone", got)
	}
}

// A derived zone shares its slices with the published one: merging leaves
// them as they were.
func TestApplyMergeKeepsTheSlicesOfTheZone(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	domain, zone := f.newZone(t, "target.org.", targetZone)
	apex := zone.Services[""]
	want := slices.Clone(apex)

	if _, err := f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(apex, want) {
		t.Error("merging changed the services of the zone it started from")
	}
}

// domains keeps the zone history stored for a domain, which a use case
// updates.
type domains struct {
	history []happydns.Identifier
}

func (d *domains) Update(_ happydns.Identifier, _ *happydns.User, update func(*happydns.Domain)) error {
	domain := happydns.Domain{ZoneHistory: d.history}
	update(&domain)
	d.history = domain.ZoneHistory
	return nil
}

// Applied to a published zone, a template changes a zone derived from it,
// leaving the published one as it was.
func TestApplyToAPublishedZone(t *testing.T) {
	f := newFixture(t)
	history := &domains{}
	f.uc = f.service(zoneServiceUC.NewActionOnDomainUsecase(history, zoneUC.NewCreateZoneUsecase(f.store), f.store))
	tpl := f.template(t, alice, "mail")
	domain, published := f.newZone(t, "target.org.", targetZone)
	now := time.Now()
	published.Published = &now
	if err := f.store.UpdateZone(published); err != nil {
		t.Fatal(err)
	}
	history.history = domain.ZoneHistory

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, published, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportOverwrite})
	if err != nil {
		t.Fatal(err)
	}
	if zone.Id.Equals(published.Id) || zone.ParentZone == nil || !zone.ParentZone.Equals(published.Id) {
		t.Errorf("zone changed = %s, parent %v; want a zone derived from %s", zone.Id, zone.ParentZone, published.Id)
	}
	if len(history.history) != 2 || !history.history[0].Equals(zone.Id) {
		t.Errorf("history of the domain = %v, want the derived zone first", history.history)
	}

	stored, err := f.store.GetZone(zone.Id)
	if err != nil || len(stored.Services["mail"]) != 1 {
		t.Errorf("derived zone = %v, %v; want the template applied", stored, err)
	}
	kept, err := f.store.GetZone(published.Id)
	if err != nil || len(kept.Services["blog"]) != 1 || len(kept.Services["mail"]) != 0 {
		t.Errorf("published zone = %v, %v; want it unchanged", kept, err)
	}
}

// The restrictions of the types of service tell which services of the zone
// one of the template replaces on its name.
func TestApplyMergeRestrictions(t *testing.T) {
	const (
		alias  = "svcs.Alias"
		server = "abstract.Server"
		txt    = "svcs.TXT"
	)
	for _, tc := range []struct {
		name         string
		zone, add    string
		restrictions map[string]happydns.ServiceRestrictions
		want         []string
	}{
		{"kept next to another type", "blog IN A 198.51.100.2", `blog 3600 IN TXT "added"`, nil, []string{server, txt}},
		{"CNAME replaced", "blog IN CNAME elsewhere.net.", "blog 3600 IN A 192.0.2.7", nil, []string{server}},
		{"replaced by a CNAME", "blog IN A 198.51.100.2", "blog 3600 IN CNAME elsewhere.net.", nil, []string{alias}},
		{"CNAME kept next to a NearAlone", "blog IN CNAME elsewhere.net.", `blog 3600 IN TXT "added"`, map[string]happydns.ServiceRestrictions{txt: {NearAlone: true}}, []string{alias, txt}},
		{"NearAlone kept next to a CNAME", `blog IN TXT "kept"`, "blog 3600 IN CNAME elsewhere.net.", map[string]happydns.ServiceRestrictions{txt: {NearAlone: true}}, []string{alias, txt}},
		{"Alone replaced", `blog IN TXT "alone"`, "blog 3600 IN A 192.0.2.7", map[string]happydns.ServiceRestrictions{txt: {Alone: true}}, []string{server}},
		{"replaced by an Alone", "blog IN A 198.51.100.2", `blog 3600 IN TXT "alone"`, map[string]happydns.ServiceRestrictions{txt: {Alone: true}}, []string{txt}},
		{"exclusive replaced", `blog IN TXT "kept"`, "blog 3600 IN A 192.0.2.7", map[string]happydns.ServiceRestrictions{server: {ExclusiveRR: []string{txt}}}, []string{server}},
		{"replaced by an exclusive", `blog IN TXT "kept"`, "blog 3600 IN A 192.0.2.7", map[string]happydns.ServiceRestrictions{txt: {ExclusiveRR: []string{server}}}, []string{server}},
		{"kept next to its type", `blog IN TXT "kept"`, `blog 3600 IN TXT "added"`, nil, []string{txt, txt}},
		{"Single replaced", `blog IN TXT "replaced"`, `blog 3600 IN TXT "added"`, map[string]happydns.ServiceRestrictions{txt: {Single: true}}, []string{txt}},
		{"Single kept next to another type", "blog IN A 198.51.100.2", `blog 3600 IN TXT "added"`, map[string]happydns.ServiceRestrictions{txt: {Single: true}}, []string{server, txt}},
		{"Alone kept next to a NearAlone", `blog IN TXT "alone"`, "blog 3600 IN A 192.0.2.7", map[string]happydns.ServiceRestrictions{txt: {Alone: true}, server: {NearAlone: true}}, []string{server, txt}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.uc.SetRestrictions(func(svctype string) happydns.ServiceRestrictions { return tc.restrictions[svctype] })
			tpl, err := f.templates.CreateZoneTemplate(alice, happydns.ZoneTemplateInput{Name: tc.name})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.templates.AddZoneTemplateRecords(alice, tpl.Id, []string{tc.add}); err != nil {
				t.Fatal(err)
			}
			domain, zone := f.newZone(t, "target.org.", `$ORIGIN target.org.
$TTL 3600
@ IN SOA ns1.host.net. hostmaster.target.org. 1 7200 3600 1209600 3600
@ IN NS  ns1.host.net.
`+tc.zone+"\n")

			zone, err = f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, svc := range zone.Services["blog"] {
				got = append(got, svc.Type)
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Errorf("services of blog after merge = %v, want %v", got, tc.want)
			}
		})
	}
}

// A service of the zone giving the same records as one of the file stays,
// with its id and metadata.
func TestApplyRecordsKeepsTheSameServices(t *testing.T) {
	for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone)
			www := zone.Services["www"][0]
			www.UserComment = "the site"

			zone, err := f.applyRecords(t, domain, zone, "www IN A 198.51.100.1\n", mode)
			if err != nil {
				t.Fatal(err)
			}
			if got := zone.Services["www"]; len(got) != 1 || got[0] != www {
				t.Errorf("services at www after the file: %v, want the one of the zone", got)
			}
		})
	}
}

// A service of the file in place of a single one of its type on its name
// succeeds it: it takes its id, comment and aliases, not its propagation,
// its records were never published.
func TestApplyRecordsSucceedsTheServiceItChanges(t *testing.T) {
	for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone)
			published := time.Now()
			mx := mxOf(t, zone)
			mx.UserComment = "the mail"
			mx.Aliases = []string{"post"}
			mx.PropagatedAt = &published
			oldId := mx.Id

			zone, err := f.applyRecords(t, domain, zone, "@ 3600 IN MX 20 mx.new.net.\n", mode)
			if err != nil {
				t.Fatal(err)
			}

			got := mxOf(t, zone)
			if got == mx {
				t.Fatal("the MX of the zone is kept, want the one of the file")
			}
			if !got.Id.Equals(oldId) || got.UserComment != "the mail" || !slices.Equal(got.Aliases, []string{"post"}) {
				t.Errorf("MX after the file: id %s, comment %q, aliases %v; want those of the zone", got.Id, got.UserComment, got.Aliases)
			}
			if got.PropagatedAt != nil {
				t.Errorf("MX after the file propagated at %v, want never published", got.PropagatedAt)
			}
		})
	}
}

// A key of the file in place of one of the zone keeps the username of the
// zone, which no record gives. Merged, it would stand next to it.
func TestApplyRecordsKeepsTheUsernameOfAKey(t *testing.T) {
	f := newFixture(t)
	name := helpers.EmailIdentifier("hugh") + "._openpgpkey"
	domain, zone := f.newZone(t, "target.org.", targetZone+name+" IN OPENPGPKEY AQID\n")
	keyOf(t, zone).Username = "hugh"

	zone, err := f.applyRecords(t, domain, zone, name+" 3600 IN OPENPGPKEY BAUG\n", happydns.ImportOverwrite)
	if err != nil {
		t.Fatal(err)
	}
	key := keyOf(t, zone)
	if key.Record.PublicKey != "BAUG" || key.Username != "hugh" {
		t.Errorf("key after the file: %s, username %q; want BAUG of hugh", key.Record.PublicKey, key.Username)
	}
}

// keyOf finds the only OpenPGP key of zone, which the analyzer puts at the
// apex.
func keyOf(t *testing.T, zone *happydns.Zone) *abstract.OpenPGP {
	t.Helper()
	var keys []*abstract.OpenPGP
	for _, s := range zone.Services[""] {
		if key, ok := s.Service.(*abstract.OpenPGP); ok {
			keys = append(keys, key)
		}
	}
	if len(keys) != 1 {
		t.Fatalf("%d OpenPGP keys at the apex, want 1", len(keys))
	}
	return keys[0]
}

// Merged next to the services of the zone, or among several of its type
// replaced, a service of the file has no predecessor: it gets an id of its
// own.
func TestApplyRecordsNewServicesGetTheirOwnId(t *testing.T) {
	for name, tc := range map[string]struct {
		file string
		mode happydns.ImportMode
	}{
		"merged next to":       {"svc 3600 IN HTTPS 3 . alpn=h3\n", happydns.ImportMerge},
		"replacing among many": {"svc 3600 IN HTTPS 3 . alpn=h3\nsvc 3600 IN HTTPS 4 . alpn=h3\n", happydns.ImportOverwrite},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone+"svc IN HTTPS 1 . alpn=h2\nsvc IN HTTPS 2 . alpn=h2\n")
			var oldIds []string
			for _, s := range zone.Services["svc"] {
				oldIds = append(oldIds, s.Id.String())
			}
			if len(oldIds) != 2 {
				t.Fatalf("%d services at svc in the zone, want 2", len(oldIds))
			}

			zone, err := f.applyRecords(t, domain, zone, tc.file, tc.mode)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			for _, s := range zone.Services["svc"] {
				if !slices.Contains(oldIds, s.Id.String()) {
					n++
				}
			}
			if want := strings.Count(tc.file, "\n"); n != want {
				t.Errorf("%d services at svc with an id of their own, want %d", n, want)
			}
		})
	}
}

// Merging the same file twice changes nothing the second time.
func TestApplyRecordsTwice(t *testing.T) {
	for name, file := range map[string]string{
		"a service":  "@ 3600 IN MX 20 mx.new.net.\n",
		"a lone NS":  "@ 3600 IN NS ns9.other.net.\n",
		"a lone SOA": "@ 3600 IN SOA ns9.other.net. hostmaster 9 7200 3600 1209600 3600\n",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone)

			zone, err := f.applyRecords(t, domain, zone, file, happydns.ImportMerge)
			if err != nil {
				t.Fatal(err)
			}
			before := map[*happydns.Service]bool{}
			for _, svcs := range zone.Services {
				for _, svc := range svcs {
					before[svc] = true
				}
			}

			zone, err = f.applyRecords(t, domain, zone, file, happydns.ImportMerge)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			for subdomain, svcs := range zone.Services {
				for _, svc := range svcs {
					n++
					if !before[svc] {
						t.Errorf("the second merge changed the service %s at %q", svc.Type, subdomain)
					}
				}
			}
			if n != len(before) {
				t.Errorf("%d services after the second merge, want %d", n, len(before))
			}
		})
	}
}

// mxOf finds the only service of zone giving MX records at its apex.
func mxOf(t *testing.T, zone *happydns.Zone) *happydns.Service {
	t.Helper()
	var found *happydns.Service
	for _, s := range zone.Services[""] {
		for _, rr := range happydns.ServiceRecords(s.Service) {
			if rr.Header().Rrtype == dns.TypeMX {
				if found != nil && found != s {
					t.Fatal("several services give MX records")
				}
				found = s
			}
		}
	}
	if found == nil {
		t.Fatal("no service gives MX records")
	}
	return found
}

// An origin among the applied services replaces the one of the zone.
func TestApplyTheOriginOfTheTemplate(t *testing.T) {
	for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			tpl, err := f.templates.AddZoneTemplateRecords(alice, f.template(t, alice, "full").Id, originRecords)
			if err != nil {
				t.Fatal(err)
			}
			domain, zone := f.newZone(t, "target.org.", targetZone)

			zone, err = f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: mode})
			if err != nil {
				t.Fatal(err)
			}

			got := recordsOf(t, "target.org.", zone)
			for _, rr := range []string{
				"target.org. NS ns1.provider.net.",
				"target.org. SOA ns1.provider.net. hostmaster.target.org. 1 7200 3600 1209600 3600",
			} {
				if !slices.Contains(got, rr) {
					t.Errorf("records lack %q:\n%s", rr, strings.Join(got, "\n"))
				}
			}
			for _, rr := range got {
				if strings.Contains(rr, "host.net.") {
					t.Errorf("the origin of the zone is kept: %q", rr)
				}
			}
		})
	}
}

// A partial origin, a lone SOA or lone NS, replaces only what it brings:
// the zone keeps the rest of its own.
func TestApplyAPartialOrigin(t *testing.T) {
	for name, tc := range map[string]struct {
		records []string
		want    []string
	}{
		"NS only": {
			records: []string{"@ 3600 IN NS ns9.other.net."},
			want: []string{
				"target.org. NS ns9.other.net.",
				"target.org. SOA ns1.host.net. hostmaster.target.org. 1 7200 3600 1209600 3600",
			},
		},
		"SOA only": {
			records: []string{"@ 3600 IN SOA ns9.other.net. hostmaster 9 7200 3600 1209600 3600"},
			want: []string{
				"target.org. NS ns1.host.net.",
				"target.org. SOA ns9.other.net. hostmaster.target.org. 9 7200 3600 1209600 3600",
			},
		},
	} {
		for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
			t.Run(name+"/"+string(mode), func(t *testing.T) {
				f := newFixture(t)
				tpl, err := f.templates.AddZoneTemplateRecords(alice, f.template(t, alice, "partial").Id, tc.records)
				if err != nil {
					t.Fatal(err)
				}
				domain, zone := f.newZone(t, "target.org.", targetZone)

				zone, err = f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: mode})
				if err != nil {
					t.Fatal(err)
				}

				var got []string
				for _, rr := range recordsOf(t, "target.org.", zone) {
					if strings.HasPrefix(rr, "target.org. NS ") || strings.HasPrefix(rr, "target.org. SOA ") {
						got = append(got, rr)
					}
				}
				if !slices.Equal(got, tc.want) {
					t.Errorf("origin of the zone:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
				}
				if n := len(slices.DeleteFunc(slices.Clone(zone.Services[""]), func(s *happydns.Service) bool {
					return s.Type != "abstract.Origin" && s.Type != "abstract.NSOnlyOrigin"
				})); n != 1 {
					t.Errorf("%d origins in the zone, want 1", n)
				}
			})
		}
	}
}

// A service of the zone keeps its id when its records change: a service
// applied again from the template, giving its former records, must not take
// that id.
func TestApplyNeverSharesAnId(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	domain, zone := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge})
	if err != nil {
		t.Fatal(err)
	}
	_, edited := f.newZone(t, "target.org.", "mail 3600 IN A 192.0.2.9\n")
	zone.Services["mail"][0].Service = edited.Services["mail"][0].Service
	if err := f.store.UpdateZone(zone); err != nil {
		t.Fatal(err)
	}

	zone, err = f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: happydns.ImportMerge})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for subdomain, svcs := range zone.Services {
		for _, svc := range svcs {
			if slices.Contains(ids, svc.Id.String()) {
				t.Errorf("the service %s at %q shares the id %s", svc.Type, subdomain, svc.Id)
			}
			ids = append(ids, svc.Id.String())
		}
	}
}

// applyRecords applies the records of file, as a template holding them.
func (f *fixture) applyRecords(t *testing.T, domain *happydns.Domain, zone *happydns.Zone, file string, mode happydns.ImportMode) (*happydns.Zone, error) {
	t.Helper()
	tpl, err := f.templates.CreateZoneTemplate(alice, happydns.ZoneTemplateInput{Name: "records"})
	if err != nil {
		t.Fatal(err)
	}
	tpl, err = f.templates.AddZoneTemplateRecords(alice, tpl.Id, strings.Split(strings.TrimSuffix(file, "\n"), "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return f.uc.ApplyZoneTemplate(alice, domain, zone, happydns.ApplyZoneTemplateForm{TemplateId: tpl.Id, Mode: mode})
}
