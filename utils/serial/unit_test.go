package serial_test

import (
	"errors"
	"os"
	"testing"

	"github.com/alioth-center/cornerstone/utils/serial"
)

// TestMain performs the one-time global registration before any test runs.
// The empty-list error path is verified first, then the valid list is registered.
func TestMain(m *testing.M) {
	if err := serial.RegisterNameList(); !errors.Is(err, serial.ErrEmptyNameList) {
		_, _ = os.Stderr.WriteString("expected ErrEmptyNameList on empty registration\n")

		os.Exit(1)
	}

	if err := serial.RegisterNameList("a", "b", "c"); err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")

		os.Exit(1)
	}

	os.Exit(m.Run())
}

// TestRegisterNameList tests the error paths of RegisterNameList
func TestRegisterNameList(t *testing.T) {
	t.Run("duplicate registration returns ErrNameListRegistered", func(t *testing.T) {
		if err := serial.RegisterNameList("x", "y"); !errors.Is(err, serial.ErrNameListRegistered) {
			t.Errorf("expected ErrNameListRegistered, got: %v", err)
		}
	})
}

// TestGenerateName tests the GenerateName function
func TestGenerateName(t *testing.T) {
	t.Run("cycles names with roman numerals", func(t *testing.T) {
		cases := []struct {
			index int
			name  string
		}{
			{index: 0, name: "a.i"},
			{index: 1, name: "b.i"},
			{index: 2, name: "c.i"},
			{index: 3, name: "a.ii"},
			{index: 4, name: "b.ii"},
			{index: 5, name: "c.ii"},
			{index: 6, name: "a.iii"},
			{index: 10, name: "b.iv"},
			{index: 14, name: "c.v"},
			{index: 38, name: "c.xiii"},
			{index: 300, name: "a.ci"},
		}

		for _, c := range cases {
			if got := serial.GenerateName(c.index); got != c.name {
				t.Errorf("GenerateName(%d) = %s, want: %s", c.index, got, c.name)
			}
		}
	})

	t.Run("negative index returns empty name", func(t *testing.T) {
		if got := serial.GenerateName(-1); got != "" {
			t.Errorf("expected empty name for negative index, got: %s", got)
		}
	})
}

// TestParseName tests the ParseName function
func TestParseName(t *testing.T) {
	t.Run("round trips generated names", func(t *testing.T) {
		for index := 0; index < 100; index++ {
			name := serial.GenerateName(index)
			if got := serial.ParseName(name); got != index {
				t.Errorf("ParseName(%s) = %d, want: %d", name, got, index)
			}
		}
	})

	t.Run("unknown name returns -1", func(t *testing.T) {
		if got := serial.ParseName("unknown.i"); got != -1 {
			t.Errorf("expected -1 for unknown name, got: %d", got)
		}
	})

	t.Run("malformed names return -1", func(t *testing.T) {
		for _, bad := range []string{"a.ivv", "a", "a.i.i", ".i", "a.", "a.0"} {
			if got := serial.ParseName(bad); got != -1 {
				t.Errorf("ParseName(%s) = %d, want: -1", bad, got)
			}
		}
	})
}
