package main

import (
	"sort"
	"sync"
)

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func sortedModelNames(models map[string]Model) []string {
	names := make([]string, 0, len(models))
	for name := range models {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func onceValue[T any](fn func() T) func() T {
	var once sync.Once
	var valid bool
	var panicValue any
	var value T

	run := func() {
		defer func() {
			if !valid {
				panicValue = recover()
			}
		}()
		value = fn()
		valid = true
	}

	return func() T {
		once.Do(run)
		if !valid {
			panic(panicValue)
		}
		return value
	}
}
