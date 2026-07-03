package main

import (
	"fmt"
	"unsafe"
)

func CastPtrTo[ToType any, FromType any](from *FromType) *ToType {
	return (*ToType)(unsafe.Pointer(from))
}

type Family uint8

const (
	BaseF Family = iota
	NamedF
	IntF
	Float64ArrayF
)

/*
Память (Адрес растет сверху вниз)
+-----------------------------------+

| family (1б) | padding (7 байт)    |  <-- Смещение 0
+-----------------------------------+

| baseName / name .Data (8 байт ptr)|  <-- Смещение 8
+-----------------------------------+

| baseName / name .Len  (8 байт len)|  <-- Смещение 16
+-----------------------------------+
Размер = 24 байта
*/
type Base struct {
	family   Family
	baseName string
}

func (b *Base) Print() {
	fmt.Printf("Base name is %q\n", b.baseName)
}

/*
Память (Адрес растет сверху вниз)
+-----------------------------------+

| family (1б) | padding (7 байт)    |  <-- Смещение 0
+-----------------------------------+

|       someField float64 (8 байт)  |  <-- Смещение 8
+-----------------------------------+

|       name.Data (8 байт указатель)|  <-- Смещение 16
+-----------------------------------+

|       name.Len  (8 байт длина)    |  <-- Смещение 24
+-----------------------------------+
Размер = 32 байта
*/
type Derived_named struct {
	family    Family
	someField float64
	name      string
}

func (d *Derived_named) Print() {
	fmt.Printf("Derived_named name is %q and someField = %v\n", d.name, d.someField)
}

/*
+-----------------------------------+

| family (1б) | padding (7 байт)    |  <-- Смещение 0
+-----------------------------------+

|       arg1 int (8 байт)           |  <-- Смещение 8
+-----------------------------------+

|       arg2 int (8 байт)           |  <-- Смещение 16
+-----------------------------------+
Размер = 24 байта
*/
type Derived_withIntArgs struct {
	family Family
	arg1   int
	arg2   int
}

func (d *Derived_withIntArgs) Print() {
	fmt.Printf("Derived_withIntArgs arg1 = %d , arg2 = %d\n", d.arg1, d.arg2)
}

/*
+-----------------------------------+

| family (1б) | padding (7 байт)    |  <-- Смещение 0
+-----------------------------------+

|       arr[0] float64 (8 байт)     |  <-- Смещение 8
+-----------------------------------+

|       arr[1] float64 (8 байт)     |  <-- Смещение 16
+-----------------------------------+

|       arr[2] float64 (8 байт)     |  <-- Смещение 24
+-----------------------------------+

|       arr[3] float64 (8 байт)     |  <-- Смещение 32
+-----------------------------------+

|       arr[4] float64 (8 байт)     |  <-- Смещение 40
+-----------------------------------+
Размер = 48 байт
*/
type Derived_withFloat64Array struct {
	family Family
	arr    [5]float64
}

func (d *Derived_withFloat64Array) Print() {
	fmt.Printf("Derived_withFloat64Array array = {%v, %v, %v, %v, %v}\n", d.arr[0], d.arr[1], d.arr[2], d.arr[3], d.arr[4])
}

/*
+-----------------------------------+

| fam(1б)| f1(1б)| padding (6 байт) |  <-- Смещение 0
+-----------------------------------+

|       field2 uint64 (8 байт)      |  <-- Смещение 8
+-----------------------------------+

|       field3.Data   (8 байт ptr)  |  <-- Смещение 16
+-----------------------------------+

|       field3.Len    (8 байт len)  |  <-- Смещение 24
+-----------------------------------+
Размер = 32 байта
*/
type Derived_unknown struct {
	family Family
	field1 uint8
	field2 uint64
	field3 string
}

func (d *Derived_unknown) Print() {
	fmt.Printf("Derived_unknown field1 = %d, field2 = %d, field3 is %q\n", d.field1, d.field2, d.field3)
}

// C-style dynamic_cast into PrintContent function from Base struct to Derived structs
func PrintContent(b *Base) {
	switch b.family {
	case BaseF:
		b.Print()
	case NamedF:
		d := CastPtrTo[Derived_named](b)
		d.Print()
	case IntF:
		d := CastPtrTo[Derived_withIntArgs](b)
		d.Print()
	case Float64ArrayF:
		d := CastPtrTo[Derived_withFloat64Array](b)
		d.Print()
	default:
		fmt.Println("invalid struct")
	}
}

func main() {
	b := Base{family: BaseF, baseName: "true base struct"}
	d_named := Derived_named{family: NamedF, name: "derived named struct", someField: 3.141}
	d_intArgs := Derived_withIntArgs{family: IntF, arg1: 10, arg2: 20}
	d_float64Array := Derived_withFloat64Array{family: Float64ArrayF, arr: [5]float64{1.1, 2.2, 3.3, 4.4, 5.5}}
	d_unknown := Derived_unknown{family: 200, field1: 64, field2: 33, field3: "unknown struct"}

	// Invalid cases
	//stranger := 0xAA55AA55AA55AA // some random value
	//sigSegV_base := 0            	// pretends to be the Base struct
	//sigSegV_named := 1        	// pretends to be the Derived_named struct
	//invalid_intArgs := 2      // pretends to be the Derived_withIntArgs struct
	//invalid_float64Array := 3 // pretends to be the Derived_withFloat64Array struct

	base := &b
	base_named := CastPtrTo[Base](&d_named)
	base_intArgs := CastPtrTo[Base](&d_intArgs)
	base_float64Array := CastPtrTo[Base](&d_float64Array)
	base_unknown := CastPtrTo[Base](&d_unknown)

	// Invalid cases
	//base_stranger := CastPtrTo[Base](&stranger)
	//base_sigSegV_base := CastPtrTo[Base](&sigSegV_base)
	//base_sigSegV_named := CastPtrTo[Base](&sigSegV_named)
	//base_invalid_intArgs := CastPtrTo[Base](&invalid_intArgs)
	//base_invalid_float64Array := CastPtrTo[Base](&invalid_float64Array)

	fmt.Println("Call PrintContent(base) :")
	PrintContent(base)
	fmt.Println()

	fmt.Println("Call PrintContent(base_named) :")
	PrintContent(base_named)
	fmt.Println()

	fmt.Println("Call PrintContent(base_intArgs) :")
	PrintContent(base_intArgs)
	fmt.Println()

	fmt.Println("Call PrintContent(base_float64Array) :")
	PrintContent(base_float64Array)
	fmt.Println()

	fmt.Println("Call PrintContent(base_unknown) :")
	PrintContent(base_unknown)
	fmt.Println()

	fmt.Println("Call d_unknown.Print() :")
	d_unknown.Print()
	fmt.Println()

	// Invalid cases
	/*fmt.Println("Call PrintContent(base_stranger) :")
	PrintContent(base_stranger)
	fmt.Println()

	fmt.Println("stranger :", stranger)
	fmt.Println()*/

	// Can triggered sigSegV, but also can print trash into memory
	/*fmt.Println("Call PrintContent(base_sigSegV_base) :")
	PrintContent(base_sigSegV_base)
	fmt.Println()

	fmt.Println("sigSegV_base :", sigSegV_base)
	fmt.Println()*/

	// Can triggered sigSegV, but also can print trash into memory
	/*fmt.Println("Call PrintContent(base_sigSegV_named) :")
	PrintContent(base_sigSegV_named)
	fmt.Println()

	fmt.Println("sigSegV_named :", sigSegV_named)
	fmt.Println()*/

	/*fmt.Println("Call PrintContent(base_invalid_intArgs) :")
	PrintContent(base_invalid_intArgs)
	fmt.Println()

	fmt.Println("invalid_intArgs :", invalid_intArgs)
	fmt.Println()*/

	/*fmt.Println("Call PrintContent(base_invalid_float64Array) :")
	PrintContent(base_invalid_float64Array)
	fmt.Println()

	fmt.Println("invalid_float64Array :", invalid_float64Array)
	fmt.Println()*/
}
