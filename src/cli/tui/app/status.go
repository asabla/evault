package app

import "strings"

func sanitizeStatus(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.TrimSpace(err.Error())
	msg = strings.TrimSuffix(msg, ".")
	return msg
}
