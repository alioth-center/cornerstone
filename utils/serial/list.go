// Package serial implements a naming serial that converts a number into a
// name of the form ${name}.${number} and translates such names back into
// numbers, where ${number} is a lowercase roman numeral.
package serial

import (
	"errors"
	"strings"
	"sync"
)

var (
	// ErrNameListRegistered is returned when the name list is registered more than once.
	ErrNameListRegistered = errors.New("serial: name list already registered")
	// ErrEmptyNameList is returned when the registered name list contains no entries.
	ErrEmptyNameList = errors.New("serial: name list is empty")
	// ErrEmptyName is returned when a name in the list is empty.
	ErrEmptyName = errors.New("serial: empty name")
	// ErrNameContainsDot is returned when a name in the list contains '.'.
	ErrNameContainsDot = errors.New("serial: name contains '.'")
	// ErrDuplicatedName is returned when a name in the list appears more than once.
	ErrDuplicatedName = errors.New("serial: duplicated name")
)

var (
	mu         sync.RWMutex
	registered bool
	nameList   []string
	nameIndex  map[string]int
)

// RegisterNameList registers the name pool globally. It may be called
// successfully only once; any subsequent call returns ErrNameListRegistered
// and leaves the previously registered list untouched.
func RegisterNameList(list ...string) error {
	mu.Lock()
	defer mu.Unlock()

	if registered {
		return ErrNameListRegistered
	}

	if len(list) == 0 {
		return ErrEmptyNameList
	}

	idx := make(map[string]int, len(list))
	for i, name := range list {
		if name == "" {
			return ErrEmptyName
		}

		if strings.Contains(name, ".") {
			return ErrNameContainsDot
		}

		if _, exists := idx[name]; exists {
			return ErrDuplicatedName
		}

		idx[name] = i
	}

	// Copy the input so later mutation by the caller cannot alter the registered list.
	names := make([]string, len(list))
	copy(names, list)

	registered = true
	nameList = names
	nameIndex = idx

	return nil
}
