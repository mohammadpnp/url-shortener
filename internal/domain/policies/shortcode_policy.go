package policies

func IsShortCodeValid(code string) bool {
	return len(code) >= 4
}
