// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package utils

func PtrTo[T any](v T) *T {
	return &v
}

func DerefOrDefault[T any](v *T) T {
	if v == nil {
		var def T
		return def
	}
	return *v
}
