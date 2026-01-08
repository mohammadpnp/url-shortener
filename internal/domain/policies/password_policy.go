package policies

func IsPasswordStrong(password string) bool {
	return len(password) >= 8
}
