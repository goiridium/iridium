package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/test/e2e/server/resources"
)

// membersPath is the panel whose users sign in, for the specs about sessions.
// Requests to every other are signed in as user 1.
const membersPath = "/members"

// member is an account of the members panel.
type member struct{ id, hash string }

func (m member) GetID() string           { return m.id }
func (m member) GetPasswordHash() string { return m.hash }

// members are the accounts by email. Each one's password is memberPassword.
type members map[string]member

const memberPassword = "test-only-password"

func newMembers() members {
	hash, err := ctxbase.HashPassword(memberPassword)
	if err != nil {
		log.Fatal(err)
	}
	return members{
		"ada@example.com": {id: "ada", hash: hash},
		"bob@example.com": {id: "bob", hash: hash},
	}
}

func (m members) FindByIdentifier(_ context.Context, email string) (user.IUser, error) {
	if account, ok := m[strings.ToLower(email)]; ok {
		return account, nil
	}
	return nil, nil
}

func (m members) FindByID(ctx context.Context, id string) (user.IUser, error) {
	return m.FindByIdentifier(ctx, id+"@example.com")
}

// newMembersPanel serves the notes at /members to whoever has signed in.
func newMembersPanel(mux *http.ServeMux) *panel.Panel {
	return panel.New(mux).
		ID("members").
		Path(strings.TrimPrefix(membersPath, "/")).
		NavStyle(panel.NavLeft).
		SidebarStyle(panel.SidebarTraditional).
		PanelItems(resources.NewNoteResource()).
		StandalonePages(example.UserLoginPage()).
		UserMenu(panel.NewUserMenu().Actions(
			panel.NewMenuAction("logout").Label("Log out").
				Callback(func(ctx *ctxpanel.PanelMenu) error { return ctx.LogoutUser() }),
		)).
		Middleware(
			middleware.SecurityHeadersCSP,
			middleware.CSRF,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		).
		AuthMiddleware(middleware.RequireUserAccount)
}

// e2eGuard signs every request in as user 1, except the members panel's: those
// are whose session they carry.
type e2eGuard struct{ members *sessionguard.Guard }

func isMembers(panelPath string) bool { return panelPath == membersPath }

func (g e2eGuard) User(r *http.Request) (user.IUser, error) {
	if path, _ := r.Context().Value(ctxkeys.PanelPath).(string); isMembers(path) {
		return g.members.User(r)
	}
	return e2eUser{id: "1"}, nil
}

func (g e2eGuard) LoginURL(r *http.Request, panelPath, returnTo string) string {
	if isMembers(panelPath) {
		return g.members.LoginURL(r, panelPath, returnTo)
	}
	return panelPath
}

// Login signs the members in. Every other panel has no accounts, and refuses
// any password.
func (g e2eGuard) Login(w http.ResponseWriter, r *http.Request, identifier, password string) (user.IUser, error) {
	if path, _ := r.Context().Value(ctxkeys.PanelPath).(string); isMembers(path) {
		return g.members.Login(w, r, identifier, password)
	}
	return nil, guard.ErrInvalidCredentials
}

func (g e2eGuard) Logout(w http.ResponseWriter, r *http.Request, panelPath string) (string, error) {
	if isMembers(panelPath) {
		return g.members.Logout(w, r, panelPath)
	}
	return panelPath, nil
}

// Refresh extends a member's session as they work.
func (g e2eGuard) Refresh(w http.ResponseWriter, r *http.Request) {
	if path, _ := r.Context().Value(ctxkeys.PanelPath).(string); isMembers(path) {
		g.members.Refresh(w, r)
	}
}
