package models

import (
	"reflect"
	"testing"
)

func TestOwnModels_ExcludesSharedTables(t *testing.T) {
	own := OwnModels()
	if len(own) != 2 {
		t.Fatalf("expected 2 own models, got %d", len(own))
	}
	forbidden := map[reflect.Type]string{
		reflect.TypeOf(&User{}):        "User",
		reflect.TypeOf(&SysAuditLog{}): "SysAuditLog",
	}
	for _, m := range own {
		if name, bad := forbidden[reflect.TypeOf(m)]; bad {
			t.Fatalf("OwnModels must not include shared model %s", name)
		}
	}
}
