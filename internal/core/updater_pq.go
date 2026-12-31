//go:build iuf_updates_pq && !js

package core

import (
	"src.solsynth.dev/islandui/iuf/internal/update"
	"src.solsynth.dev/islandui/iuf/internal/update/pq"
)

func init() { verifyPostQuantum = verifyFilePostQuantum }

// verifyFilePostQuantum is verifyPostQuantum in builds with updates.
func verifyFilePostQuantum(keys string, f update.File, digest []byte, sigs []update.Signature) error {
	k, err := pq.ParseKeys(keys)
	if err != nil {
		return err
	}
	return pq.VerifyFile(k, f, digest, sigs)
}
