package repl

import "strings"

func CleanInput(text string) []string {
	tokens := strings.Split(strings.TrimSpace(text), " ")
	returnVal := []string{}
	for _, token := range tokens {
		returnVal = append(returnVal, strings.ToLower(token))
	}
	return returnVal
}
