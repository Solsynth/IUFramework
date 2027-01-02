//go:build darwin && !ios

package biometrics

import (
	"context"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"src.solsynth.dev/islandui/iuf"
)

// LocalAuthentication policy and biometry constants.
const (
	laPolicyBiometrics                = 1 // LAPolicyDeviceOwnerAuthenticationWithBiometrics
	laPolicyDeviceOwnerAuthentication = 2 // LAPolicyDeviceOwnerAuthentication

	laBiometryNone    = 0
	laBiometryTouchID = 1
	laBiometryFaceID  = 2
	laBiometryOpticID = 4

	laErrorAuthenticationFailed = -1
	laErrorUserCancel           = -2
	laErrorUserFallback         = -3
	laErrorSystemCancel         = -4
	laErrorPasscodeNotSet       = -5
	laErrorBiometryNotAvailable = -6
	laErrorBiometryNotEnrolled  = -7
	laErrorBiometryLockout      = -8
	laErrorAppCancel            = -9
	laErrorNotInteractive       = -1004
)

var (
	openLocalAuth = sync.OnceValue(func() error {
		_, err := purego.Dlopen("/System/Library/Frameworks/LocalAuthentication.framework/LocalAuthentication", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		return err
	})

	selAlloc             = objc.RegisterName("alloc")
	selInit              = objc.RegisterName("init")
	selRelease           = objc.RegisterName("release")
	selCanEvaluate       = objc.RegisterName("canEvaluatePolicy:error:")
	selBiometryType      = objc.RegisterName("biometryType")
	selEvaluatePolicy    = objc.RegisterName("evaluatePolicy:localizedReason:reply:")
	selStringWithUTF8    = objc.RegisterName("stringWithUTF8String:")
	selErrorCode         = objc.RegisterName("code")
	selLocalizedDesc     = objc.RegisterName("localizedDescription")
	selUTF8String        = objc.RegisterName("UTF8String")
	darwinAuthenticateMu sync.Mutex
)

func goNSString(obj objc.ID) string {
	if obj == 0 {
		return ""
	}
	return objc.Send[string](obj, selUTF8String)
}

func makeNSString(s string) objc.ID {
	cls := objc.GetClass("NSString")
	return objc.Send[objc.ID](objc.ID(cls), selStringWithUTF8, s)
}

func newLAContext() objc.ID {
	cls := objc.GetClass("LAContext")
	if cls == 0 {
		return 0
	}
	return objc.Send[objc.ID](objc.Send[objc.ID](objc.ID(cls), selAlloc), selInit)
}

func available(_ context.Context) (Kind, error) {
	if err := openLocalAuth(); err != nil {
		return None, err
	}
	ctx := newLAContext()
	if ctx == 0 {
		return None, nil
	}
	defer objc.Send[uintptr](ctx, selRelease)

	var nsErr objc.ID
	if objc.Send[bool](ctx, selCanEvaluate, uintptr(laPolicyBiometrics), &nsErr) {
		switch objc.Send[int](ctx, selBiometryType) {
		case laBiometryTouchID:
			return TouchID, nil
		case laBiometryFaceID:
			return FaceID, nil
		case laBiometryOpticID:
			return Iris, nil
		default:
			return Biometric, nil
		}
	}
	nsErr = 0
	if objc.Send[bool](ctx, selCanEvaluate, uintptr(laPolicyDeviceOwnerAuthentication), &nsErr) {
		return DeviceCode, nil
	}
	return None, nil
}

type authResult struct {
	ok      bool
	code    int
	message string
}

func authenticate(_ context.Context, reason string) error {
	if err := openLocalAuth(); err != nil {
		return classify(&iuf.NativeError{Code: "Unavailable", Message: err.Error()})
	}
	if !darwinAuthenticateMu.TryLock() {
		return classify(&iuf.NativeError{Code: "Busy"})
	}
	defer darwinAuthenticateMu.Unlock()

	ctx := newLAContext()
	if ctx == 0 {
		return classify(&iuf.NativeError{Code: "Unavailable"})
	}
	defer objc.Send[uintptr](ctx, selRelease)

	if reason == "" {
		reason = "Authenticate"
	}
	done := make(chan authResult, 1)
	blk := objc.NewBlock(func(_ objc.Block, ok bool, nsErr objc.ID) {
		res := authResult{ok: ok}
		if !ok && nsErr != 0 {
			res.code = objc.Send[int](nsErr, selErrorCode)
			res.message = goNSString(objc.Send[objc.ID](nsErr, selLocalizedDesc))
		}
		done <- res
	})
	defer blk.Release()

	objc.Send[uintptr](ctx, selEvaluatePolicy, uintptr(laPolicyDeviceOwnerAuthentication), makeNSString(reason), blk)
	res := <-done
	if res.ok {
		return nil
	}
	switch res.code {
	case laErrorUserCancel, laErrorAppCancel, laErrorSystemCancel, laErrorUserFallback:
		return classify(&iuf.NativeError{Code: "Canceled", Message: res.message})
	case laErrorAuthenticationFailed:
		return classify(&iuf.NativeError{Code: "NotRecognized", Message: res.message})
	case laErrorBiometryNotAvailable:
		return classify(&iuf.NativeError{Code: "Unavailable", Message: res.message})
	case laErrorBiometryNotEnrolled:
		return classify(&iuf.NativeError{Code: "NotEnrolled", Message: res.message})
	case laErrorBiometryLockout:
		return classify(&iuf.NativeError{Code: "LockedOut", Message: res.message})
	case laErrorPasscodeNotSet:
		return classify(&iuf.NativeError{Code: "PasscodeNotSet", Message: res.message})
	case laErrorNotInteractive:
		return classify(&iuf.NativeError{Code: "Inactive", Message: res.message})
	default:
		return classify(&iuf.NativeError{Code: "Failed", Message: res.message})
	}
}
