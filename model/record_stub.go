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
	"reflect"
	"slices"
	"strings"
)

// IsStubRecord tells whether rr was left unfilled: all its data, everything
// but its header, is empty. The owner name cannot tell, as a record on the
// subdomain of its service has an empty one.
func IsStubRecord(rr Record) bool {
	v := reflect.ValueOf(rr)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return false
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct || !isRecordStruct(v.Type()) {
		return false
	}
	for i := 0; i < v.NumField(); i++ {
		if v.Type().Field(i).Name != "Hdr" && !v.Field(i).IsZero() {
			return false
		}
	}
	return true
}

// DropStubRecords removes from body the optional records left unfilled (see
// IsStubRecord), the records an editor allocates and sends back unfilled. A
// record is optional when the field holding it is tagged omitempty:
// a pointer or an interface holding a stub becomes nil, a slice or a map
// loses it. A required record stays, as its body expects it set. It reaches
// the records as EachRecord does; a record stored by value stays.
func DropStubRecords(body any) {
	dropStubsValue(reflect.ValueOf(body), false)
}

// IsOmitEmpty tells whether the struct field is tagged omitempty.
func IsOmitEmpty(sf reflect.StructField) bool {
	_, opts, _ := strings.Cut(sf.Tag.Get("json"), ",")
	return slices.Contains(strings.Split(opts, ","), "omitempty")
}

// isStubValue tells whether v, a pointer or an interface, holds a stub record.
func isStubValue(v reflect.Value) bool {
	if (v.Kind() != reflect.Pointer && v.Kind() != reflect.Interface) || v.IsNil() || !v.CanInterface() {
		return false
	}
	rr, ok := v.Interface().(Record)
	return ok && IsStubRecord(rr)
}

// dropStubsValue drops the stubs reachable from v; optional tells whether v
// is held by a field tagged omitempty, so are the records of a slice or a map.
func dropStubsValue(v reflect.Value, optional bool) {
	switch v.Kind() {
	case reflect.Interface:
		if !v.IsNil() {
			dropStubsValue(v.Elem(), false)
		}
	case reflect.Pointer:
		if v.IsNil() || v.Type().Implements(recordType) {
			return
		}
		dropStubsValue(v.Elem(), false)
	case reflect.Struct:
		if isRecordStruct(v.Type()) {
			return
		}

		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			sf := t.Field(i)
			if sf.Tag.Get("json") == "-" || (!sf.IsExported() && !sf.Anonymous) {
				continue
			}
			f := v.Field(i)
			opt := IsOmitEmpty(sf)
			if opt && isStubValue(f) && f.CanSet() {
				f.SetZero()
				continue
			}
			dropStubsValue(f, opt)
		}
	case reflect.Slice:
		if !optional || !v.CanSet() {
			for i := 0; i < v.Len(); i++ {
				dropStubsValue(v.Index(i), false)
			}
			return
		}
		// kept is only built once a stub shows up: a slice without any
		// is left as is.
		var kept reflect.Value
		for i := 0; i < v.Len(); i++ {
			if isStubValue(v.Index(i)) {
				if !kept.IsValid() {
					kept = reflect.MakeSlice(v.Type(), i, v.Len()-1)
					reflect.Copy(kept, v.Slice(0, i))
				}
				continue
			}
			dropStubsValue(v.Index(i), false)
			if kept.IsValid() {
				kept = reflect.Append(kept, v.Index(i))
			}
		}
		if kept.IsValid() {
			v.Set(kept)
		}
	case reflect.Array:
		for i := 0; i < v.Len(); i++ {
			dropStubsValue(v.Index(i), false)
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			if optional && isStubValue(v.MapIndex(key)) {
				v.SetMapIndex(key, reflect.Value{})
				continue
			}
			dropStubsValue(v.MapIndex(key), false)
		}
	}
}
