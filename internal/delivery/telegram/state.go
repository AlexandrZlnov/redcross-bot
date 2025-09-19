package telegram

import (
	"time"
)

type UserState struct {
	Command   string
	Timestamp time.Time
}

func (t *TGHandler) getState(ID int64) UserState {
	t.mu.Lock()
	defer t.mu.Unlock()

	state, ok := t.userState[ID]
	if !ok {
		newState := UserState{
			Command:   start,
			Timestamp: time.Now(),
		}

		t.userState[ID] = newState

		return newState
	}

	return state
}

func (t *TGHandler) setState(ID int64, state UserState) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.userState[ID] = state
}

func (t *TGHandler) cleanState(ID int64) {
	t.mu.Lock()
	defer t.mu.Unlock()

	delete(t.userState, ID)
}
