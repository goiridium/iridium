package session

import (
	"errors"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/sse"
)

type SessionVars struct {
	ctx ctxbase.CustomContext
}

func FromCtx(ctx ctxbase.CustomContext) *SessionVars {
	return &SessionVars{
		ctx: ctx,
	}
}

// User returns the request's signed-in user, as ctx.User() does.
func (a *SessionVars) User() (user.IUser, bool) {
	return a.ctx.User()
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
