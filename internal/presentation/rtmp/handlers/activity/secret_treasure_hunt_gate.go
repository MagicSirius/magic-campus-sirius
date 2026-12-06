package activity

// secretTreasureHuntEntryGatePayload keeps the event closed until its original
// schedule and group eligibility rules have been recovered. The Flash client
// requires an object containing both fields, not a bare boolean.
func secretTreasureHuntEntryGatePayload() map[string]interface{} {
	return map[string]interface{}{
		"openflag": false,
		"group":    false,
	}
}
