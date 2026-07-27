package syschecks

import (
	"reflect"
	"testing"
)

// TestAllNamespacesWired guards against a resource namespace being declared but
// never initialised in newResourceSet — every field must be a non-nil pointer.
func TestAllNamespacesWired(t *testing.T) {
	sc, err := New("https://api.syschecks.com", "tok")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	rs := reflect.ValueOf(sc.resourceSet)
	if rs.NumField() == 0 {
		t.Fatal("resourceSet has no namespaces")
	}
	for i := 0; i < rs.NumField(); i++ {
		f := rs.Type().Field(i)
		if rs.Field(i).IsNil() {
			t.Errorf("namespace %s is nil", f.Name)
		}
	}
}
