// Package mapper holds the base entity-to-DTO mapping helpers shared by the
// Identity application mappers. Feature-specific mappers live in adjacent files.
package mapper

// MapSlice maps every item and always returns a non-nil slice so HTTP responses
// serialize an empty list instead of null. A nil input yields an empty slice.
func MapSlice[In, Out any](items []In, mapFn func(In) Out) []Out {
	mapped := make([]Out, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, mapFn(item))
	}
	return mapped
}

// MapPtr maps a non-nil pointer and preserves nil, which keeps optional DTO
// fields optional.
func MapPtr[In, Out any](item *In, mapFn func(In) Out) *Out {
	if item == nil {
		return nil
	}
	mapped := mapFn(*item)
	return &mapped
}
