package util

// ToPtr returns a pointer to any value of type T
func ToPtr[T any](v T) *T {
	return &v
}
