package igconnector

import (
	"maunium.net/go/mautrix/bridgev2/status"
)

func (ic *IGClient) firstSyncPending() bool {
	return ic.Main.Config.ThreadBackfill.Enabled() && !ic.LoginMeta.BackfillCompleted
}

func (ic *IGClient) sendReadyState() {
	state := status.BridgeState{StateEvent: status.StateConnected}
	if ic.firstSyncPending() {
		state.StateEvent = status.StateBackfilling
	}
	ic.UserLogin.BridgeState.Send(state)
}
