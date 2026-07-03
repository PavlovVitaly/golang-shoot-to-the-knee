package main

import (
	"fmt"
	"unsafe"
)

func CastPtrTo[ToType any, FromType any](from *FromType) *ToType {
	return (*ToType)(unsafe.Pointer(from))
}

/* Base struct (parent) */
/*
Память (Адрес растет сверху вниз)
+-----------------------------------+

|       arg1 int (8 байт)           |  <-- Смещение 0
+-----------------------------------+

|       arg2 int (8 байт)           |  <-- Смещение 8
+-----------------------------------+
Размер структуры Base = 16 байт
*/
type Base struct {
	arg1 int
	arg2 int
}

func (b *Base) Print() {
	fmt.Printf("Base arg1=%d and arg2=%d\n", b.arg1, b.arg2)
}

func PrintBase(b *Base) {
	b.Print()
}

/* Child struct with agregation of Base struct */

// Correct C-style inheritance
/*
+-----------------------------------+

|  base.arg1 int (8 байт)           |  <-- Смещение 0  | (Это часть
+-----------------------------------+                  |  внутренней

|  base.arg2 int (8 байт)           |  <-- Смещение 8  |  структуры Base)
+-----------------------------------+

|       arg3 int (8 байт)           |  <-- Смещение 16
+-----------------------------------+

|       arg4 int (8 байт)           |  <-- Смещение 24
+-----------------------------------+
Размер структуры = 32 байта
*/
type DerivedAgregate struct {
	base Base
	arg3 int
	arg4 int
}

// Wrong C-style inheritance, Base struct field must be first field
/*
+-----------------------------------+

|       arg3 int (8 байт)           |  <-- Смещение 0
+-----------------------------------+

|       arg4 int (8 байт)           |  <-- Смещение 8
+-----------------------------------+

|  base.arg1 int (8 байт)           |  <-- Смещение 16 | (Внутренняя
+-----------------------------------+                  |  структура Base)

|  base.arg2 int (8 байт)           |  <-- Смещение 24 |
+-----------------------------------+
Размер структуры = 32 байта
*/
/*type DerivedAgregate struct {
	arg3 int
	arg4 int
	base Base
}*/

// Wrong C-style inheritance, Base struct field must be first field
/*
+-----------------------------------+

|       arg3 int (8 байт)           |  <-- Смещение 0
+-----------------------------------+

|  base.arg1 int (8 байт)           |  <-- Смещение 8  | (Внутренняя
+-----------------------------------+                  |  структура Base)

|  base.arg2 int (8 байт)           |  <-- Смещение 16 |
+-----------------------------------+

|       arg4 int (8 байт)           |  <-- Смещение 24
+-----------------------------------+
Размер структуры = 32 байта
*/
/*type DerivedAgregate struct {
	arg3 int
	base Base
	arg4 int
}*/

func (d *DerivedAgregate) Print() {
	fmt.Printf("DerivedAgregate arg1=%d, arg2=%d, arg3=%d, arg4=%d\n", d.base.arg1, d.base.arg2, d.arg3, d.arg4)
}

func PrintDerivedAgregate(d *DerivedAgregate) {
	d.Print()
}

/* Child struct with embedding of Base struct */

// Correct C-style inheritance
/*
+-----------------------------------+

|  Base.arg1 int (8 байт)           |  <-- Смещение 0  | (Встроенное
+-----------------------------------+                  |  поле Base)

|  Base.arg2 int (8 байт)           |  <-- Смещение 8  |
+-----------------------------------+

|       arg5 int (8 байт)           |  <-- Смещение 16
+-----------------------------------+

|       arg6 int (8 байт)           |  <-- Смещение 24
+-----------------------------------+
Размер структуры = 32 байта
*/
type DerivedEmbed struct {
	Base
	arg5 int
	arg6 int
}

// Wrong C-style inheritance, Base struct field must be first field
/*
+-----------------------------------+

|       arg5 int (8 байт)           |  <-- Смещение 0
+-----------------------------------+

|       arg6 int (8 байт)           |  <-- Смещение 8
+-----------------------------------+

|  Base.arg1 int (8 байт)           |  <-- Смещение 16 | (Встроенное
+-----------------------------------+                  |  поле Base)

|  Base.arg2 int (8 байт)           |  <-- Смещение 24 |
+-----------------------------------+
Размер структуры = 32 байта
*/
/*type DerivedEmbed struct {
	arg5 int
	arg6 int
	Base
}*/

// Wrong C-style inheritance, Base struct field must be first field
/*
+-----------------------------------+

|       arg5 int (8 байт)           |  <-- Смещение 0
+-----------------------------------+

|  Base.arg1 int (8 байт)           |  <-- Смещение 8  | (Встроенное
+-----------------------------------+                  |  поле Base)

|  Base.arg2 int (8 байт)           |  <-- Смещение 16 |
+-----------------------------------+

|       arg6 int (8 байт)           |  <-- Смещение 24
+-----------------------------------+
Размер структуры = 32 байта
*/
/*type DerivedEmbed struct {
	arg5 int
	Base
	arg6 int
}*/

func (d *DerivedEmbed) Print() {
	fmt.Printf("DerivedEmbed arg1=%d, arg2=%d, arg5=%d, arg6=%d\n", d.arg1, d.arg2, d.arg5, d.arg6)
}

func PrintDerivedEmbed(d *DerivedEmbed) {
	d.Print()
}

func main() {
	da := DerivedAgregate{base: Base{arg1: 10, arg2: 11}, arg3: 20, arg4: 21}
	de := DerivedEmbed{Base: Base{arg1: 30, arg2: 31}, arg5: 40, arg6: 41}

	fmt.Println("Call PrintDerivedAgregate(&da) :")
	PrintDerivedAgregate(&da)
	//PrintBase((*Base)(unsafe.Pointer(&da)))	// Cast example
	fmt.Println("Call PrintBase(CastPtrTo[Base](&da)) :")
	PrintBase(CastPtrTo[Base](&da))

	fmt.Println()

	fmt.Println("Call PrintDerivedEmbed(&de) :")
	PrintDerivedEmbed(&de)
	//PrintBase((*Base)(unsafe.Pointer(&de)))	// Cast example
	fmt.Println("Call PrintBase(CastPtrTo[Base](&de)) :")
	PrintBase(CastPtrTo[Base](&de))
}
