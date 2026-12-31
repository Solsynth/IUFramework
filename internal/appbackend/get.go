package appbackend

import "src.solsynth.dev/islandui/iuf/internal/platform"

// Get returns the backend the app runs on, making the platform's on first
// use unless package apptest made it the fake one before.
func Get() platform.Backend {
	Once.Do(func() {
		if Backend == nil {
			Backend = New()
		}
	})
	return Backend
}
