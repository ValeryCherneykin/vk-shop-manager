package domain

// State represents the user's conversation state in the bot
type State string

// User states
const (
	StateWaitingForGreet               State = "waiting_for_greet"
	StateGreeted                       State = "greeted"
	StateWaitingForItemSelection       State = "waiting_for_item_selection"
	StateWaitingForAgreement           State = "waiting_for_agreement"
	StateWaitingForPrepayment          State = "waiting_for_prepayment"
	StateWaitingForPaymentConfirmation State = "waiting_for_payment_confirmation"
)

// IsValid checks if the state is valid
func (s State) IsValid() bool {
	switch s {
	case StateWaitingForGreet,
		StateGreeted,
		StateWaitingForItemSelection,
		StateWaitingForAgreement,
		StateWaitingForPrepayment,
		StateWaitingForPaymentConfirmation:
		return true
	default:
		return false
	}
}

// String returns the string representation of the state
func (s State) String() string {
	return string(s)
}
