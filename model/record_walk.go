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

package happydns

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"

	"github.com/miekg/dns"
)

var (
	recordType   = reflect.TypeFor[Record]()
	rrHeaderType = reflect.TypeFor[dns.RR_Header]()
)

// isRecordStruct tells whether t is a record type: its pointer is a Record
// and it carries its own header, not one of a record it embeds.
func isRecordStruct(t reflect.Type) bool {
	if !reflect.PointerTo(t).Implements(recordType) {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		if f := t.Field(i); f.Name == "Hdr" && !f.Anonymous && f.Type == rrHeaderType {
			return true
		}
	}
	return false
}

// EachRecord calls f on every record a service body stores, reached through
// pointers, interfaces, the struct fields encoding/json serializes, slices,
// arrays and maps, in an order their keys fix. It gives the stored records
// themselves, by value as well: changing them changes the body. Only a record
// stored by value in a map, a copy, is not given.
func EachRecord(body any, f func(Record)) {
	eachRecordValue(reflect.ValueOf(body), f)
}

// ServiceRecords gives the records body stores, which are the records it
// publishes: their owners relative to the subdomain of the service, their TTL
// 0 when they follow it. They are the stored records themselves: use
// ListRecords of the service usecase for the records as published.
func ServiceRecords(body ServiceBody) (rrs []Record) {
	EachRecord(body, func(rr Record) { rrs = append(rrs, rr) })
	return
}

// eachRecordValue calls f on every record reachable from v, through pointers,
// interfaces, the struct fields encoding/json serializes, slices, arrays and
// maps.
func eachRecordValue(v reflect.Value, f func(Record)) {
	switch v.Kind() {
	case reflect.Interface:
		if !v.IsNil() {
			eachRecordValue(v.Elem(), f)
		}
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		if v.Type().Implements(recordType) {
			// An embedded unexported record is read-only to reflect.
			if v.CanInterface() {
				f(v.Interface().(Record))
			}
			return
		}
		eachRecordValue(v.Elem(), f)
	case reflect.Struct:
		if v.CanAddr() && isRecordStruct(v.Type()) {
			if v.Addr().CanInterface() {
				f(v.Addr().Interface().(Record))
			}
			return
		}

		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			sf := t.Field(i)
			if sf.Tag.Get("json") == "-" {
				continue
			}
			if !sf.IsExported() {
				if !sf.Anonymous {
					continue
				}
				// Same rule as encoding/json: exported fields of an
				// embedded unexported struct are promoted and serialized.
				ft := sf.Type
				if ft.Kind() == reflect.Pointer {
					ft = ft.Elem()
				}
				if ft.Kind() != reflect.Struct {
					continue
				}
			}
			eachRecordValue(v.Field(i), f)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			eachRecordValue(v.Index(i), f)
		}
	case reflect.Map:
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int {
			return cmp.Compare(fmt.Sprint(a), fmt.Sprint(b))
		})
		for _, key := range keys {
			eachRecordValue(v.MapIndex(key), f)
		}
	}
}
