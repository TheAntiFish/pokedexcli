package main

import "strings"

func cleanInput(text string) []string {
	textSlice := strings.Fields(strings.ToLower(text))
	println(textSlice)
	return textSlice
}