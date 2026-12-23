// go-libdeluge v0.6.1 - a native deluge RPC client library
// Copyright (C) 2015~2023 gdm85 - https://github.com/gdm85/go-libdeluge/
// This program is free software; you can redistribute it and/or
// modify it under the terms of the GNU General Public License
// as published by the Free Software Foundation; either version 2
// of the License, or (at your option) any later version.
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
// You should have received a copy of the GNU General Public License
// along with this program; if not, write to the Free Software
// Foundation, Inc., 51 Franklin Street, Fifth Floor, Boston, MA  02110-1301, USA.

package delugeclient

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/gdm85/go-rencode"
)

var testOpts Options

func init() {
	maxConns := 100
	tVal := true
	path := "some/path"
	testOpts.MaxConnections = &maxConns
	testOpts.AutoManaged = &tVal
	testOpts.PreAllocateStorage = &tVal
	testOpts.V2.Shared = &tVal
	testOpts.DownloadLocation = &path
}

func TestNilOptionsEncode(t *testing.T) {
	t.Parallel()
	var o *Options
	d := o.toDictionary(false)
	if d.Length() != 0 {
		t.Error("expected an empty dictionary")
	}
}

func TestDefaultEncode(t *testing.T) {
	testOptsWithDefaults := testOpts
	fVal := false
	testOptsWithDefaults.StopAtRatio = &fVal

	d := testOptsWithDefaults.toDictionary(false)

	m, err := d.Zip()
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := m["stop_at_ratio"]; !ok {
		t.Errorf("expected key %q not found", "stop_at_ratio")
	}
}

func TestOptionsEncodeV1(t *testing.T) {
	t.Parallel()

	d := testOpts.toDictionary(false)

	m, err := d.Zip()
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := m["compact_allocation"]; !ok {
		t.Errorf("expected key %q not found", "compact_allocation")
	}

	if _, ok := m["download_location"]; !ok {
		t.Errorf("expected key %q not found", "download_location")
	}

	if _, ok := m["save_path"]; ok {
		t.Errorf("unexpected key %q found", "save_path")
	}

	if _, ok := m["shared"]; ok {
		t.Errorf("unexpected key %q found", "shared")
	}

	// a field never specified should not be encoded
	if _, ok := m["max_upload_slots"]; ok {
		t.Errorf("unexpected key %q found", "max_upload_slots")

	}
}

func TestOptionsEncodeV2(t *testing.T) {
	t.Parallel()

	d := testOpts.toDictionary(true)

	m, err := d.Zip()
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := m["compact_allocation"]; ok {
		t.Errorf("unexpected key %q found", "compact_allocation")
	}

	if _, ok := m["pre_allocate_storage"]; !ok {
		t.Errorf("expected key %q not found", "pre_allocate_storage")

	}

	if _, ok := m["download_location"]; !ok {
		t.Errorf("expected key %q not found", "download_location")
	}

	if _, ok := m["save_path"]; ok {
		t.Errorf("unexpected key %q found", "save_path")
	}

	if _, ok := m["shared"]; !ok {
		t.Errorf("expected key %q not found", "shared")
	}

	// a field never specified should not be encoded
	if _, ok := m["max_upload_slots"]; ok {
		t.Errorf("unexpected key %q found", "max_upload_slots")

	}
}

func TestOptionsEncodeFilePriorities(t *testing.T) {
	t.Parallel()

	expected := []int64{7, 4, 0}
	opts := Options{FilePriorities: expected}

	for _, v2daemon := range []bool{false, true} {
		// use the encoder as well, to verify that the type is supported
		var buf bytes.Buffer
		e := rencode.NewEncoder(&buf)
		err := e.Encode(opts.toDictionary(v2daemon))
		if err != nil {
			t.Fatal(err)
		}

		var d rencode.Dictionary
		err = rencode.NewDecoder(&buf).Scan(&d)
		if err != nil {
			t.Fatal(err)
		}
		m, err := d.Zip()
		if err != nil {
			t.Fatal(err)
		}

		list, ok := m["file_priorities"].(rencode.List)
		if !ok {
			t.Fatalf("expected a list for key %q but got %T", "file_priorities", m["file_priorities"])
		}
		priorities := make([]int64, list.Length())
		for i := range priorities {
			err = list.Scan(&priorities[i])
			if err != nil {
				t.Fatal(err)
			}
			list.Shift(1)
		}
		if !reflect.DeepEqual(priorities, expected) {
			t.Errorf("expected priorities %v but got %v", expected, priorities)
		}
	}
}
