package main

import (
	"fmt"
	"strings"
)

// parseHexCodes validates and normalizes a space-separated list of hex color codes.
func parseHexCodes(input string) ([]string, error) {
	codes := strings.Fields(input)
	var result []string
	for _, code := range codes {
		if !strings.HasPrefix(code, "#") {
			code = "#" + code
		}
		if len(code) != 7 {
			return nil, fmt.Errorf("invalid hex code: %s", code)
		}
		result = append(result, strings.ToUpper(code))
	}
	return result, nil
}
