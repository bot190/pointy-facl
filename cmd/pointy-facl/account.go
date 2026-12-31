package main

import (
	"fmt"
	"os/user"
	"strconv"
)

type accountCredentials struct {
	uid    uint32
	groups map[uint32]struct{}
}

func resolveCredentials(name string, lookup func(string) (*user.User, error), groupIDs func(*user.User) ([]string, error)) (accountCredentials, error) {
	account, err := lookup(name)
	if err != nil {
		return accountCredentials{}, fmt.Errorf("look up user %q: %w", name, err)
	}
	uid, err := strconv.ParseUint(account.Uid, 10, 32)
	if err != nil {
		return accountCredentials{}, fmt.Errorf("resolve UID for user %q: %w", name, err)
	}
	gids, err := groupIDs(account)
	if err != nil {
		return accountCredentials{}, fmt.Errorf("look up groups for user %q: %w", name, err)
	}
	groups := make(map[uint32]struct{}, len(gids)+1)
	for _, gid := range append([]string{account.Gid}, gids...) {
		id, err := strconv.ParseUint(gid, 10, 32)
		if err != nil {
			return accountCredentials{}, fmt.Errorf("resolve GID for user %q: %w", name, err)
		}
		groups[uint32(id)] = struct{}{}
	}
	return accountCredentials{uid: uint32(uid), groups: groups}, nil
}

func lookupCredentials(name string) (accountCredentials, error) {
	return resolveCredentials(name, user.Lookup, (*user.User).GroupIds)
}
