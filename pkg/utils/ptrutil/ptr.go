package ptrutil

// To 将值转换为指针。如果值为零值，则返回 nil。
//
// 参数:
//   - value: 任意类型的值
//
// 返回:
//   - *T: 指向值的指针，如果 value 为零值则返回 nil
//
// 示例:
//
//	// string 类型
//	s := ptrutil.To("hello")  // *string -> "hello"
//	s := ptrutil.To("")       // *string -> nil
//
//	// int 类型
//	i := ptrutil.To(42)       // *int -> 42
//	i := ptrutil.To(0)        // *int -> nil
//
//	// bool 类型
//	b := ptrutil.To(true)     // *bool -> true
//	b := ptrutil.To(false)    // *bool -> nil
func To[T comparable](value T) *T {
	var zero T
	if value == zero {
		return nil
	}
	return &value
}

// From 从指针获取值。如果指针为 nil，则返回零值。
//
// 参数:
//   - ptr: 任意类型的指针
//
// 返回:
//   - T: 指针指向的值，如果 ptr 为 nil 则返回零值
//
// 示例:
//
//	// string 类型
//	s := ptrutil.From[stringPtr("hello"))  // "hello"
//	s := ptrutil.From(nil)                 // ""
//
//	// int 类型
//	i := ptrutil.From(ptrutil.To(42))      // 42
//	i := ptrutil.From[int](nil)            // 0
func From[T any](ptr *T) T {
	if ptr == nil {
		var zero T
		return zero
	}
	return *ptr
}

// Clone 复制指针指向的一层值；与 To 不同，零值仍保留为非 nil 指针。
func Clone[T any](ptr *T) *T {
	if ptr == nil {
		return nil
	}
	return new(*ptr)
}
