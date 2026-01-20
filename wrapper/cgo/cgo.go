package cgo

/*
#cgo CFLAGS: -I../../c
#cgo LDFLAGS: -L../../c -lmylib
#include <stdlib.h>
#include "mylib.h"
*/
import "C"
import "unsafe"

func AddNumbers(a, b int) int {
	return int(C.add_numbers(C.int(a), C.int(b)))
}

func ProcessString(a string) string {
	str := C.CString(a)

	// defer C.free(unsafe.Pointer(str))
	result := C.process_string(str)
	// defer C.free_string(result)
	return C.GoString(result)
}

func ComputeIntensive(iterations int) int64 {
	return int64(C.compute_intensive(C.int(iterations)))
}

func ProcessArray(arr []int) {
	if len(arr) == 0 {
		return
	}
	C.process_array((*C.int)(unsafe.Pointer(&arr[0])), C.int(len(arr)))
}
