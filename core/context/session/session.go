package session

import (
	"errors"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/sse"
)

type SessionVars struct {
	ctx context.CustomContext
}

func FromCtx(ctx context.CustomContext) *SessionVars {
	return &SessionVars{
		ctx: ctx,
	}
}
func (a *SessionVars) User() (user.IUser, bool) {
	session, err := auth.Store.Get(a.ctx.GetRequest(), ctxkeys.AuthSessionID)
	if err != nil {
		return nil, false
	}
	var userId any
	if userId = session.Values["user_id"]; userId == nil {
		return nil, false
	}
	if user.UserFactory == nil {
		return nil, false
	}
	userType := user.UserFactory()
	if userType == nil {
		return nil, false
	}

	var uid uint
	var ok bool
	if uid, ok = userId.(uint); !ok {
		return nil, false
	}
	user, err := userType.GetByID(uid)
	if err != nil {
		return nil, false
	}
	return user, true
}

func (a *SessionVars) UserPtr() user.IUser {
	user, _ := a.User()
	return user
}

func (a *SessionVars) CurrentPanel() (*panel.Panel, error) {
	val := a.ctx.GetRequest().Context().Value(ctxkeys.Panel)
	if val == nil {
		return nil, errors.New("Could not find panel in context")
	}
	p, ok := val.(*panel.Panel)
	if !ok {
		return nil, errors.New("panel in context is not *panel.Panel! Check your middleware...")
	}
	return p, nil
}

func (a *SessionVars) SSEBroker() (*sse.Broker, error) {
	p, err := a.CurrentPanel()
	if err != nil {
		return nil, err
	}
	if p.SSEBroker == nil {
		return nil, errors.New("panel does not have an SSEBroker attached to it")
	}
	return p.SSEBroker, nil
}

func (a *SessionVars) CurrentPanelPtr() *panel.Panel {
	panel, _ := a.CurrentPanel()
	return panel
}
