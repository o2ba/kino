package diff

import (
	"reflect"
	"testing"
)

func TestNewSideLines(t *testing.T) {
	patch := "@@ -1,3 +1,4 @@\n package a\n-var x = 1\n+var x = 2\n+var y = 3\n \n@@ -20,2 +21,2 @@ func f() {\n-\treturn 1\n+\treturn 2\n }\n\\ No newline at end of file"

	got := NewSideLines(patch)

	want := Lines{1: true, 2: true, 3: true, 4: true, 21: true, 22: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNewSideLinesEmpty(t *testing.T) {
	if got := NewSideLines(""); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}
