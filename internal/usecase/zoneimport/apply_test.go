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
	"git.happydns.org/happyDomain/internal/usecase/zoneimport"
	"git.happydns.org/happyDomain/internal/usecase/zonetemplate"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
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

// domains keeps the zone history stored for each domain.
type domains map[string][]happydns.Identifier

func (d domains) Update(id happydns.Identifier, _ *happydns.User, update func(*happydns.Domain)) error {
	domain := happydns.Domain{ZoneHistory: d[id.String()]}
	update(&domain)
	d[id.String()] = domain.ZoneHistory
	return nil
}

// noLogs drops the entries logged.
type noLogs struct{}

func (noLogs) AppendDomainLog(*happydns.Domain, *happydns.DomainLog) error { return nil }

type fixture struct {
	store     storage.Storage
	domains   domains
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
	f := &fixture{store: store, domains: domains{}}
	f.templates = zonetemplate.NewService(
		store,
		serviceUC.NewValidateServiceUsecase(),
		records{add: add, del: del, upd: zoneUC.NewUpdateRecordUsecase(add, del, search)},
		0,
	)
	f.uc = zoneimport.NewService(serviceUC.NewValidateServiceUsecase(), f.domains, store, zoneUC.NewGetZoneUsecase(store), noLogs{})
	return f
}

// save stores a change made to zone.
func (f *fixture) save(t *testing.T, zone *happydns.Zone) {
	t.Helper()
	if err := f.store.UpdateZone(zone); err != nil {
		t.Fatal(err)
	}
}

// revisions counts the revisions imported into domain.
func (f *fixture) revisions(domain *happydns.Domain) int {
	return len(f.domains[domain.Id.String()]) - 1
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
	domain := &happydns.Domain{Id: happydns.Identifier(origin), Owner: alice.Id, DomainName: origin, ZoneHistory: []happydns.Identifier{zone.Id}}
	f.domains[domain.Id.String()] = domain.ZoneHistory
	return domain, zone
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

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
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
	again, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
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
			tpl, err := f.templates.AddZoneTemplateRecords(alice, tpl.Id, []string{tc.template})
			if err != nil {
				t.Fatal(err)
			}

			zone, err = f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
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

	zone, err := f.uc.ApplyZoneTemplate(bob, domain, tpl, happydns.ImportOverwrite)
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
	if n := f.revisions(domain); n != 1 {
		t.Errorf("the template was applied as %d revisions, want 1", n)
	}
}

func TestApplyRefusals(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mine")
	domain, _ := f.newZone(t, "target.org.", targetZone)

	if _, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, "replace"); err == nil {
		t.Error("ApplyZoneTemplate with an unknown mode succeeded")
	}
	if n := f.revisions(domain); n != 0 {
		t.Errorf("a refused template changed the zone %d times", n)
	}
}

// Services following the default TTL of the template keep it in a zone of
// another default TTL.
func TestApplyKeepsTheTTL(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	domain, zone := f.newZone(t, "target.org.", strings.Replace(targetZone, "$TTL 3600", "$TTL 300", 1))

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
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

// Overwritten, a partial zone holds only what was applied: it is no longer
// partial. Merged, it keeps what its provider gave, partial as it was.
func TestApplyPartialZone(t *testing.T) {
	for mode, want := range map[happydns.ImportMode]bool{
		happydns.ImportMerge:     true,
		happydns.ImportOverwrite: false,
	} {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			tpl := f.template(t, alice, "mail")
			domain, zone := f.newZone(t, "target.org.", targetZone)
			zone.Partial = true
			f.save(t, zone)

			zone, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, mode)
			if err != nil {
				t.Fatal(err)
			}
			if zone.Partial != want {
				t.Errorf("Partial = %v, want %v", zone.Partial, want)
			}
		})
	}
}

// The first zone of a domain takes the default TTL of the template.
func TestApplyFirstZoneTakesTheTTL(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	domain := &happydns.Domain{Id: happydns.Identifier("target.org."), Owner: alice.Id, DomainName: "target.org."}

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
	if err != nil {
		t.Fatal(err)
	}
	if zone.DefaultTTL != 3600 {
		t.Errorf("default TTL of the first zone = %d, want 3600, the one of the template", zone.DefaultTTL)
	}
	if got := zone.Services["mail"][0].Ttl; got != 0 {
		t.Errorf("TTL of the service of the template = %d, want 0, the default of the zone", got)
	}
}

// A zone with no default TTL, as one retrieved empty from its provider,
// keeps it: its services without TTL of their own stay as they were.
func TestApplyKeepsADefaultTTLOfZero(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	domain, zone := f.newZone(t, "target.org.", targetZone)
	zone.DefaultTTL = 0
	f.save(t, zone)

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
	if err != nil {
		t.Fatal(err)
	}
	if zone.DefaultTTL != 0 {
		t.Errorf("default TTL of the zone = %d, want 0", zone.DefaultTTL)
	}
	if got := zone.Services["blog"][0].Ttl; got != 0 {
		t.Errorf("TTL of the service of the zone = %d, want 0", got)
	}
	if got := zone.Services["mail"][0].Ttl; got != 3600 {
		t.Errorf("TTL of the service of the template = %d, want 3600", got)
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

	if _, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(apex, want) {
		t.Error("merging changed the services of the zone it started from")
	}
}

// A template is applied as a new revision of the zone: the draft being
// edited is committed first and stays as it was.
func TestApplyKeepsTheDraftInTheHistory(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	domain, draft := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportOverwrite)
	if err != nil {
		t.Fatal(err)
	}
	if zone.Id.Equals(draft.Id) || zone.ParentZone == nil || !zone.ParentZone.Equals(draft.Id) {
		t.Errorf("zone changed = %s, parent %v; want a revision branched from %s", zone.Id, zone.ParentZone, draft.Id)
	}
	if zone.CommitMsg == nil || *zone.CommitMsg != `Imported template "mail"` {
		t.Errorf("commit message of the revision = %v, want the template told", zone.CommitMsg)
	}
	if history := f.domains[domain.Id.String()]; len(history) != 2 || !history[0].Equals(zone.Id) {
		t.Errorf("history of the domain = %v, want the revision first", history)
	}

	stored, err := f.store.GetZone(zone.Id)
	if err != nil || len(stored.Services["mail"]) != 1 {
		t.Errorf("revision = %v, %v; want the template applied", stored, err)
	}
	kept, err := f.store.GetZone(draft.Id)
	if err != nil || len(kept.Services["blog"]) != 1 || len(kept.Services["mail"]) != 0 {
		t.Errorf("draft = %v, %v; want it unchanged", kept, err)
	}
	if kept.CommitDate == nil {
		t.Error("the draft was not committed before the import")
	}
}

// The commit message of an import tells what it brought, and how.
func TestApplyCommitMessages(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	sourceDomain, source := f.newZone(t, "example.com.", sourceZone)
	domain, _ := f.newZone(t, "target.org.", targetZone)

	var msgs []string
	for _, apply := range []func() (*happydns.Zone, error){
		func() (*happydns.Zone, error) {
			return f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
		},
		func() (*happydns.Zone, error) {
			return f.uc.ApplyZone(alice, domain, sourceDomain, source, happydns.ImportOverwrite)
		},
		func() (*happydns.Zone, error) {
			return f.uc.ApplyZoneFile(alice, domain, strings.NewReader("shop 3600 IN A 203.0.113.5\n"), "shop.zone", happydns.ImportMerge)
		},
		func() (*happydns.Zone, error) {
			return f.uc.ApplyZoneFile(alice, domain, strings.NewReader("shop 3600 IN A 203.0.113.6\n"), "", happydns.ImportOverwrite)
		},
	} {
		zone, err := apply()
		if err != nil {
			t.Fatal(err)
		}
		msgs = append(msgs, *zone.CommitMsg)
	}

	want := []string{
		`Merged template "mail"`,
		"Imported the zone of example.com",
		`Merged the file "shop.zone"`,
		"Imported a zone file",
	}
	if !slices.Equal(msgs, want) {
		t.Errorf("commit messages = %q, want %q", msgs, want)
	}
}

// The first zone of a domain is neither merged nor imported over another:
// its commit message tells it was created, whatever the mode.
func TestApplyFirstZoneCommitMessage(t *testing.T) {
	f := newFixture(t)
	for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
		domain := &happydns.Domain{Id: happydns.Identifier("target-" + string(mode)), Owner: alice.Id, DomainName: "target.org."}
		zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader("shop 3600 IN A 203.0.113.5\n"), "shop.zone", mode)
		if err != nil {
			t.Fatal(err)
		}
		if want := `Created the zone from the file "shop.zone"`; zone.CommitMsg == nil || *zone.CommitMsg != want {
			t.Errorf("%s: commit message of the first zone = %v, want %q", mode, zone.CommitMsg, want)
		}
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
			if tpl, err = f.templates.AddZoneTemplateRecords(alice, tpl.Id, []string{tc.add}); err != nil {
				t.Fatal(err)
			}
			domain, zone := f.newZone(t, "target.org.", `$ORIGIN target.org.
$TTL 3600
@ IN SOA ns1.host.net. hostmaster.target.org. 1 7200 3600 1209600 3600
@ IN NS  ns1.host.net.
`+tc.zone+"\n")

			zone, err = f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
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

// The zone of another domain is applied as a template made from it: its
// services, but for its origin, under the names of the domain.
func TestApplyZone(t *testing.T) {
	f := newFixture(t)
	sourceDomain, source := f.newZone(t, "example.com.", sourceZone)
	domain, zone := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZone(alice, domain, sourceDomain, source, happydns.ImportOverwrite)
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
	if source.Services["mail"][0] == zone.Services["mail"][0] {
		t.Error("the services of the source zone are shared with the zone changed")
	}

	if _, err := f.uc.ApplyZone(alice, domain, sourceDomain, source, "replace"); err == nil {
		t.Error("ApplyZone with an unknown mode succeeded")
	}
}

// A domain applied to itself would only mark all its services as changed.
func TestApplyZoneOfTheSameDomain(t *testing.T) {
	f := newFixture(t)
	domain, zone := f.newZone(t, "target.org.", targetZone)

	for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
		if _, err := f.uc.ApplyZone(alice, domain, domain, zone, mode); err == nil {
			t.Errorf("ApplyZone of the domain to itself in %s mode succeeded", mode)
		}
	}
	if n := f.revisions(domain); n != 0 {
		t.Errorf("the zone was changed %d times, want never", n)
	}
}

func TestApplyZoneFile(t *testing.T) {
	f := newFixture(t)
	domain, zone := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader(`$TTL 600
@     IN SOA ns9.other.net. hostmaster.target.org. 9 7200 3600 1209600 3600
@     IN NS  ns9.other.net.
shop  IN A   203.0.113.5
`), "", happydns.ImportMerge)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"blog.target.org. A 198.51.100.2",
		"shop.target.org. A 203.0.113.5",
		"target.org. MX 10 mx.old.net.",
		"target.org. NS ns9.other.net.",
		"target.org. SOA ns9.other.net. hostmaster.target.org. 1 7200 3600 1209600 3600",
		"www.target.org. A 198.51.100.1",
	}
	if got := recordsOf(t, "target.org.", zone); !slices.Equal(got, want) {
		t.Errorf("records after merge:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := zone.Services["shop"][0].Ttl; got != 600 {
		t.Errorf("TTL of the service of the file = %d, want 600, the default of the file", got)
	}

	for name, file := range map[string]string{
		"empty":         "",
		"out of origin": "shop.example.com. 3600 IN A 203.0.113.5\n",
		"broken":        "shop 3600 IN A not-an-ip\n",
	} {
		if _, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader(file), "", happydns.ImportMerge); err == nil {
			t.Errorf("ApplyZoneFile of a %s file succeeded", name)
		}
	}
	if n := f.revisions(domain); n != 1 {
		t.Errorf("the zone was changed %d times, want once, refused files changing nothing", n)
	}
}

// A service of the zone giving the same records as one of the file stays,
// with its id and metadata.
func TestApplyZoneFileKeepsTheSameServices(t *testing.T) {
	for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone)
			www := zone.Services["www"][0]
			www.UserComment = "the site"
			f.save(t, zone)

			zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader("www 3600 IN A 198.51.100.1\n"), "", mode)
			if err != nil {
				t.Fatal(err)
			}
			if got := zone.Services["www"]; len(got) != 1 || !got[0].Id.Equals(www.Id) || got[0].UserComment != "the site" {
				t.Errorf("services at www after the file: %v, want the one of the zone", got)
			}
		})
	}
}

// A service of the file in place of a single one of its type on its name
// succeeds it: it takes its id, comment and aliases, not its propagation,
// its records were never published.
func TestApplyZoneFileSucceedsTheServiceItChanges(t *testing.T) {
	for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone)
			published := time.Now()
			mx := mxOf(t, zone)
			mx.UserComment = "the mail"
			mx.Aliases = []string{"post"}
			mx.PropagatedAt = &published
			f.save(t, zone)
			oldId := mx.Id

			zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader("@ 3600 IN MX 20 mx.new.net.\n"), "", mode)
			if err != nil {
				t.Fatal(err)
			}

			got := mxOf(t, zone)
			if got.Service.(*svcs.MXs).MXs[0].Mx == mx.Service.(*svcs.MXs).MXs[0].Mx {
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
func TestApplyZoneFileKeepsTheUsernameOfAKey(t *testing.T) {
	f := newFixture(t)
	name := helpers.EmailIdentifier("hugh") + "._openpgpkey"
	domain, zone := f.newZone(t, "target.org.", targetZone+name+" IN OPENPGPKEY AQID\n")
	keyOf(t, zone).Username = "hugh"
	f.save(t, zone)

	zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader(name+" 3600 IN OPENPGPKEY BAUG\n"), "", happydns.ImportOverwrite)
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
func TestApplyZoneFileNewServicesGetTheirOwnId(t *testing.T) {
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

			zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader(tc.file), "", tc.mode)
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
func TestApplyZoneFileTwice(t *testing.T) {
	for name, file := range map[string]string{
		"a service":  "@ 3600 IN MX 20 mx.new.net.\n",
		"a lone NS":  "@ 3600 IN NS ns9.other.net.\n",
		"a lone SOA": "@ 3600 IN SOA ns9.other.net. hostmaster 9 7200 3600 1209600 3600\n",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone)

			zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader(file), "", happydns.ImportMerge)
			if err != nil {
				t.Fatal(err)
			}
			before := map[string]bool{}
			for _, svcs := range zone.Services {
				for _, svc := range svcs {
					before[svc.Id.String()] = true
				}
			}

			zone, err = f.uc.ApplyZoneFile(alice, domain, strings.NewReader(file), "", happydns.ImportMerge)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			for subdomain, svcs := range zone.Services {
				for _, svc := range svcs {
					n++
					if !before[svc.Id.String()] {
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

// originOf lists the SOA and NS records of the apex of zone.
func originOf(t *testing.T, zone *happydns.Zone) []string {
	t.Helper()
	var got []string
	for _, rr := range recordsOf(t, "target.org.", zone) {
		if strings.HasPrefix(rr, "target.org. NS ") || strings.HasPrefix(rr, "target.org. SOA ") {
			got = append(got, rr)
		}
	}
	return got
}

// An origin among the applied services replaces the one of the zone, the
// same way merged or overwriting: a SOA or NS not to apply has no place in
// the template. A lone SOA or lone NS replaces only what it brings, the zone
// keeping the rest of its own. The serial of the SOA applied tells nothing
// about the zone: it keeps its own.
func TestApplyTheOriginOfTheTemplate(t *testing.T) {
	for name, tc := range map[string]struct {
		records []string
		want    []string
	}{
		"SOA and NS": {
			records: []string{
				"@ 3600 IN SOA ns1.provider.net. hostmaster 9 7200 3600 1209600 3600",
				"@ 3600 IN NS ns1.provider.net.",
			},
			want: []string{
				"target.org. NS ns1.provider.net.",
				"target.org. SOA ns1.provider.net. hostmaster.target.org. 1 7200 3600 1209600 3600",
			},
		},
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
				"target.org. SOA ns9.other.net. hostmaster.target.org. 1 7200 3600 1209600 3600",
			},
		},
	} {
		for _, mode := range []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite} {
			t.Run(name+"/"+string(mode), func(t *testing.T) {
				f := newFixture(t)
				tpl, err := f.templates.AddZoneTemplateRecords(alice, f.template(t, alice, "origin").Id, tc.records)
				if err != nil {
					t.Fatal(err)
				}
				domain, zone := f.newZone(t, "target.org.", targetZone)

				zone, err = f.uc.ApplyZoneTemplate(alice, domain, tpl, mode)
				if err != nil {
					t.Fatal(err)
				}

				if got := originOf(t, zone); !slices.Equal(got, tc.want) {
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

// The NS of a zone file replace those of the zone, merged too, and its SOA
// stays.
func TestApplyZoneFileOfALoneNS(t *testing.T) {
	f := newFixture(t)
	domain, zone := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader("@ 3600 IN NS ns9.other.net.\n"), "", happydns.ImportMerge)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"target.org. NS ns9.other.net.",
		"target.org. SOA ns1.host.net. hostmaster.target.org. 1 7200 3600 1209600 3600",
	}
	if got := originOf(t, zone); !slices.Equal(got, want) {
		t.Errorf("origin of the zone:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// No service applied takes the id of another: an id of the fingerprint of
// its records would be the one of a service of the zone kept after its
// records changed.
func TestApplyZoneFileNeverSharesAnId(t *testing.T) {
	f := newFixture(t)
	domain, zone := f.newZone(t, "target.org.", targetZone)

	for _, step := range []struct {
		file string
		mode happydns.ImportMode
	}{
		{"svc 3600 IN HTTPS 1 . alpn=h2\n", happydns.ImportMerge},
		{"svc 3600 IN HTTPS 1 . alpn=h3\n", happydns.ImportOverwrite},
		{"svc 3600 IN HTTPS 1 . alpn=h2\n", happydns.ImportMerge},
	} {
		var err error
		zone, err = f.uc.ApplyZoneFile(alice, domain, strings.NewReader(step.file), "", step.mode)
		if err != nil {
			t.Fatal(err)
		}

		var ids []string
		for subdomain, svcs := range zone.Services {
			for _, svc := range svcs {
				if slices.Contains(ids, svc.Id.String()) {
					t.Errorf("after %s of %q: the service %s at %q shares the id %s", step.mode, step.file, svc.Type, subdomain, svc.Id)
				}
				ids = append(ids, svc.Id.String())
			}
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

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
	if err != nil {
		t.Fatal(err)
	}
	_, edited := f.newZone(t, "target.org.", "mail 3600 IN A 192.0.2.9\n")
	zone.Services["mail"][0].Service = edited.Services["mail"][0].Service
	if err := f.store.UpdateZone(zone); err != nil {
		t.Fatal(err)
	}

	zone, err = f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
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
