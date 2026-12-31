//go:build js

package main

import "errors"

func runTSX(args []string) error {
	return errors.New("iuf tsx is not available on the web")
}
