package main

import (
	"sort"
	"sync"
)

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
	var value T
	return func() T {
		once.Do(func() {
			value = fn()
		})
		return value
	}
}
