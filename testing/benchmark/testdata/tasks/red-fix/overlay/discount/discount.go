package discount

func Apply(cents int) int {
	if cents > 10000 {
		return cents - cents/100
	}

	return cents
}
