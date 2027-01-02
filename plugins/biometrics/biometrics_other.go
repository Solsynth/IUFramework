//go:build !darwin || ios

package biometrics

import (
	"context"

	"src.solsynth.dev/islandui/iuf"
)

func available(ctx context.Context) (Kind, error) {
	var r struct {
		Kind string `json:"kind"`
	}
	err := iuf.Native(pluginID).Call(ctx, "available", nil, &r)
	return Kind(r.Kind), err
}

func authenticate(ctx context.Context, reason string) error {
	return classify(iuf.Native(pluginID).Call(ctx, "authenticate", map[string]string{"reason": reason}, nil))
}
