package main

import (
	"fmt"
	"reflect"
)

type MyType struct{}

func (m MyType) ValueMethod() {} // value receiver
func (m *MyType) PtrMethod()  {} // pointer receiver

func printReceiverInfo(x interface{}) {
	t := reflect.TypeOf(x)
	fmt.Printf("t = %v, NumMethod = %d\n", t, t.NumMethod())
	fmt.Printf("IsPtr = %v\n", t.Kind() == reflect.Ptr)

	for i := 0; i < t.NumMethod(); i++ {
		method := t.Method(i)
		receiverType := method.Func.Type().In(0)
		fmt.Printf("  %s: In(0) = %v, IsPtr = %v\n",
			method.Name, receiverType, receiverType.Kind() == reflect.Ptr)
	}
	fmt.Println()
}

// OMIT

func main() {
	printReceiverInfo(MyType{})
	printReceiverInfo(&MyType{})
}
