package identity

import (
	"context"
	"testing"
)

func TestUserContext(t *testing.T) {
	c := context.Background()
	if _, ok := GetUser(c); ok {
		t.Fatal("unexpected user")
	}
	u := UserContext{Id: 42, Roles: []Role{RoleAdmin}, TokenHash: "hash"}
	v, ok := GetUser(WithUser(c, u))
	if !ok || v.Id != 42 || v.TokenHash != "hash" || !v.IsAdmin() || v.HasRole(RoleClient) {
		t.Fatalf("unexpected context: %+v", v)
	}
	if (UserContext{}).IsAdmin() {
		t.Fatal("empty user is admin")
	}
}
