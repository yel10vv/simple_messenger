package utility

import (
	"log"
	"unicode"
	"unicode/utf8"
)

func ValidatePassword(password string) bool {
	number := false
	upper := false
	lower := false
	special := false
	for _, c := range password {
		switch {
		case unicode.IsNumber(c):
			number = true
		case unicode.IsUpper(c):
			upper = true
		case unicode.IsLower(c):
			lower = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			special = true
		default:
			log.Println(c)
			return false
		}
	}
	sevenOrMore := utf8.RuneCountInString(password) >= 8
	return number && upper && lower && special && sevenOrMore
}
