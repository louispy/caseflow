package alerts

// All returns every active alert, in the order they run.
func All() []Alert {
	return []Alert{
		FailedDelivery{},
	}
}
