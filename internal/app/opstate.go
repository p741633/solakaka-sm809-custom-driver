package app

// Operation state names used by API results. Hardware operations are
// synchronous, so the intermediate states are seen in the structured log;
// results carry the terminal state. A successful USB transfer is never
// labelled success when the firmware has no documented read-back.
const (
	OpIdle            = "idle"
	OpPreparing       = "preparing"
	OpSending         = "sending"
	OpWaitingResponse = "waiting-for-response"
	OpVerifying       = "verifying"
	OpSuccess         = "success"
	OpFailed          = "failed"
	OpUnsupported     = "unsupported"
	OpUnverified      = "unverified"
	OpInvalidResponse = "invalid-response"
	OpMock            = "mock"
)
