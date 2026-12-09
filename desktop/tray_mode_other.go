//go:build !linux

package main

import "context"

func watchTrayHost(_ context.Context, _ func(bool)) {}
