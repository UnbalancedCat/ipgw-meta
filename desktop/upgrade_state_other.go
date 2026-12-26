//go:build !linux && !darwin

package main

type upgradeHint struct{}

func newUpgradeHint() upgradeHint    { return upgradeHint{} }
func (upgradeHint) setTrayOnly(bool) {}
