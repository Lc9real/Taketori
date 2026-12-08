package user

import (
	"errors"
	"github.com/Lc9real/Taketori/internal/identity"
	"github.com/Lc9real/Taketori/internal/testutil"
	"testing"
)

func TestUserManagement(t *testing.T) {
	d := testutil.DB(t)
	d.SetMaxOpenConns(1)
	ctx := testutil.Context(t)
	r := NewRepository(d.DB)
	s := NewService(r)
	a, e := r.GetByUsername(ctx, "Admin")
	testutil.OK(t, e)
	admin := identity.UserContext{Id: a.Id, Roles: a.Roles}
	req := UserCreationRequest{Username: "alice", Password: "hash"}
	if _, e = s.CreateUser(ctx, req, identity.UserContext{}); !errors.Is(e, ErrNoAccess) {
		t.Fatal(e)
	}
	if _, e = s.CreateUser(ctx, UserCreationRequest{}, admin); !errors.Is(e, ErrEmptyValues) {
		t.Fatal(e)
	}
	v, e := s.CreateUser(ctx, req, admin)
	testutil.OK(t, e)
	u, e := s.GetUser(ctx, v.Id)
	testutil.OK(t, e)
	client := identity.UserContext{Id: u.Id, Roles: u.Roles}
	if !client.HasRole(identity.RoleClient) {
		t.Fatal("missing default role")
	}
	if _, e = s.CreateUser(ctx, req, admin); e == nil {
		t.Fatal("duplicate username")
	}
	if _, e = s.GetUsers(ctx, client); !errors.Is(e, ErrNoAccess) {
		t.Fatal(e)
	}
	list, e := s.GetUsers(ctx, admin)
	testutil.OK(t, e)
	if len(list.Users) != 2 {
		t.Fatal(list)
	}
	current, e := s.GetCurrentUser(ctx, client)
	testutil.OK(t, e)
	if current.Id != u.Id || current.Username != "alice" {
		t.Fatal(current)
	}
	assign := RoleAssignRequest{Id: u.Id, Role: identity.RoleAdmin}
	if e = s.AssignRoleToUser(ctx, assign, client); !errors.Is(e, ErrNoAccess) {
		t.Fatal(e)
	}
	if e = s.RemoveRoleFromUser(ctx, RoleRemovalRequest{Id: a.Id, Role: identity.RoleAdmin}, admin); e == nil {
		t.Fatal("last admin removed")
	}
	testutil.OK(t, s.AssignRoleToUser(ctx, assign, admin))
	testutil.OK(t, s.RemoveRoleFromUser(ctx, RoleRemovalRequest{Id: u.Id, Role: identity.RoleAdmin}, admin))
	if e = s.ChangePassword(ctx, PasswordCangeRequest{Password: "new", OldPassword: "wrong"}, client); !errors.Is(e, ErrNoAccess) {
		t.Fatal(e)
	}
	if e = s.ChangePassword(ctx, PasswordCangeRequest{UserId: a.Id, Password: "new", OldPassword: "hash"}, client); !errors.Is(e, ErrNoAccess) {
		t.Fatal(e)
	}
	if e = s.ChangePassword(ctx, PasswordCangeRequest{}, client); !errors.Is(e, ErrEmptyValues) {
		t.Fatal(e)
	}
	testutil.OK(t, s.ChangePassword(ctx, PasswordCangeRequest{Password: "new", OldPassword: "hash"}, client))
	testutil.OK(t, s.ChangePassword(ctx, PasswordCangeRequest{Password: "admin-new"}, admin))
	u, e = r.GetById(ctx, u.Id)
	testutil.OK(t, e)
	if u.Password != "new" {
		t.Fatal("password unchanged")
	}
	a, e = r.GetById(ctx, a.Id)
	testutil.OK(t, e)
	if a.Password != "admin-new" {
		t.Fatal("admin password unchanged")
	}
}
