package identity

import "sync"

type usernameRegistry struct {
	usernames map[string]bool
	mu        sync.RWMutex
}

func NewUsernameRegistry() *usernameRegistry {
	return &usernameRegistry{
		usernames: make(map[string]bool),
	}
}

func (u *usernameRegistry) reserve(firstName string, lastName string) (string, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	username, err := chooseUsername(firstName, lastName, u.usernames)
	if err != nil {
		return username, err
	}
	u.usernames[username] = true
	return username, err
}
