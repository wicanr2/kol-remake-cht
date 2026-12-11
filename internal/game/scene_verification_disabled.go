//go:build !sceneverify

package game

func validateSceneVerification() error       { return nil }
func sceneVerificationSnapshot() any         { return nil }
func prepareSceneVerification(g *game) error { return nil }
