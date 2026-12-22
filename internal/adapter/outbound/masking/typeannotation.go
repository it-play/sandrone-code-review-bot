package masking

import (
	"regexp"
	"strings"
)

var namedTypeKey = regexp.MustCompile(`^[a-zA-Z0-9]*(?i:` + credentialTerm + `s?)[A-Z][A-Za-z0-9]*$`)
var typeBlockHeader = regexp.MustCompile(`\b(?:class|trait|object|enum|extends|with)[\t ]+[A-Z][A-Za-z0-9_]*:$`)
var inlineTypeEnd = regexp.MustCompile(`^[\t ]*(?:$|[,)\r\n]|\\[rn]|"[,}\]])`)

func namedTypeRemainder(prefix, value string) (string, bool) {
	key, colon := strings.CutSuffix(strings.TrimSpace(prefix), ":")
	key = strings.TrimSpace(key)
	if !colon || len(key) < 2 || len(value) < len(key) || key[0] < 'a' || key[0] > 'z' {
		return "", false
	}
	if value[0] != key[0]-'a'+'A' || value[1:len(key)] != key[1:] || !namedTypeKey.MatchString(key) {
		return "", false
	}
	return value[len(key):], true
}
