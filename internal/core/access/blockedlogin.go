package access

import "strings"

const BlockedLogin = "chirag127"

func IsBlockedLogin(login string) bool {
	return strings.EqualFold(login, BlockedLogin)
}
