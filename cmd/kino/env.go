package main

import (
	"fmt"
	"os"
)

type requiredEnv struct {
	missing []string
}

func (e *requiredEnv) get(name string) string {
	v := os.Getenv(name)
	if v == "" {
		e.missing = append(e.missing, name)
	}
	return v
}

func (e *requiredEnv) err() error {
	if len(e.missing) == 0 {
		return nil
	}
	return fmt.Errorf("not set: %v", e.missing)
}
