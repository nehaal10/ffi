package main

import (
	"ffi/wrapper/cgo"
)

func main() {
	_ = cgo.AddNumbers(10, 20)
	_ = cgo.ProcessString("Hello There")
	_ = cgo.ComputeIntensive(10)
	var arr []int
	cgo.ProcessArray(arr)
}
