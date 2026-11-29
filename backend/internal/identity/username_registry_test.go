package identity

import (
	"sort"
	"sync"
	"testing"
)

func TestReserveConcurrent(t *testing.T) {
	u := NewUsernameRegistry()
	var usernames [2]string
	var errors [2]error
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		username, err := u.reserve("Марина", "Орлова")
		usernames[0] = username
		errors[0] = err
	}()

	go func() {
		defer wg.Done()
		username, err := u.reserve("Марина", "Орлова")
		usernames[1] = username
		errors[1] = err
	}()

	wg.Wait()
	sort.Strings(usernames[:])

	if usernames != [2]string{"m.orlova", "ma.orlova"} {
		t.Errorf("got %v, want %v", usernames, [2]string{"m.orlova", "ma.orlova"})
	}

	if errors != [2]error{nil, nil} {
		t.Errorf("got %v, want %v", errors, [2]error{nil, nil})
	}
}
