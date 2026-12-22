package fflag

type FFlagInterface interface {
	GetBoolOrFalse(key string) bool
}
