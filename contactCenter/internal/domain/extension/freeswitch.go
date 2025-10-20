package extension

import (
	"github.com/percipia/eslgo"
)

func HandleFS(e *eslgo.Event) {
	switch e.GetName() {
	case "CUSTOM":
		switch e.GetHeader("Event-Subclass") {
		case "sofia::register", "sofia::unregister":
			go handleStaffState(e)
		}
	case "CHANNEL_HANGUP":
		sourceNumber := e.GetHeader("Caller-Caller-ID-Number")
		destination := e.GetHeader("Caller-Callee-ID-Number")
		go updateAgentBusyOrLeaveState(sourceNumber)
		go updateAgentBusyOrLeaveState(destination)
	}
}
