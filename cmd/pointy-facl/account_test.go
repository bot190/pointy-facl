package main

import (
	"errors"
	"maps"
	"os/user"
	"strings"
	"testing"
)

func TestResolveCredentials(t *testing.T) {
	account := &user.User{Uid: "1000", Gid: "20", Username: "alice"}
	unavailable := errors.New("database unavailable")
	for _, tc := range []struct {
		name              string
		userErr, groupErr error
		wantErr           string
	}{
		{name: "primary and supplementary"},
		{name: "user lookup failure", userErr: unavailable, wantErr: "look up user"},
		{name: "group lookup failure", groupErr: unavailable, wantErr: "look up groups"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveCredentials("alice", func(name string) (*user.User, error) {
				if name != account.Username {
					t.Fatalf("lookup name = %q", name)
				}
				return account, tc.userErr
			}, func(u *user.User) ([]string, error) {
				if tc.userErr != nil || u != account {
					t.Fatal("unexpected group lookup")
				}
				return []string{"21", "21", "22"}, tc.groupErr
			})
			if tc.wantErr != "" {
				if !errors.Is(err, unavailable) || !strings.Contains(err.Error(), tc.wantErr) || !strings.Contains(err.Error(), "alice") {
					t.Fatalf("error = %v, want %q for alice", err, tc.wantErr)
				}
				return
			}
			if err != nil || got.uid != 1000 || !maps.Equal(got.groups, map[uint32]struct{}{20: {}, 21: {}, 22: {}}) {
				t.Fatalf("credentials = %+v, error = %v", got, err)
			}
		})
	}
}
