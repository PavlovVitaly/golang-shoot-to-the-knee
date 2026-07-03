package main

import (
	"fmt"
	"unsafe"
)

func CastPtrTo[ToType any, FromType any](from *FromType) *ToType {
	return (*ToType)(unsafe.Pointer(from))
}

/*
+-----------------------------------+

|  baseName.Data (8 байт указатель) |  <-- Смещение 0
+-----------------------------------+

|  baseName.Len  (8 байт длина)     |  <-- Смещение 8
+-----------------------------------+
Размер структуры Base = 16 байт
*/
type Base struct {
	baseName string
}

func (b *Base) Print() {
	fmt.Printf("Base name is %q\n", b.baseName)
}

func PrintBase(b *Base) {
	b.Print()
}

// Correct C-style inheritance
/*
+-----------------------------------+

|  base.baseName.Data (8 байт ptr)  |  <-- Смещение 0  | (Это внутренняя
+-----------------------------------+                  |  структура Base)

|  base.baseName.Len  (8 байт len)  |  <-- Смещение 8  |
+-----------------------------------+

|       arg           (8 байт uint64|  <-- Смещение 16
+-----------------------------------+

|  derivedAgregateName.Data (8б ptr)|  <-- Смещение 24
+-----------------------------------+

|  derivedAgregateName.Len  (8б len)|  <-- Смещение 32
+-----------------------------------+
Размер структуры = 40 байт
*/
type DerivedAgregate struct {
	base                Base
	arg                 uint64
	derivedAgregateName string
}

// Wrong C-style inheritance, Base struct field must be first field. With SegFault
/*
+-----------------------------------+

|       arg           (8 байт uint64|  <-- Смещение 0  💥 Станет baseName.Data!
+-----------------------------------+

|  derivedAgregateName.Data (8б ptr)|  <-- Смещение 8  💥 Станет baseName.Len!
+-----------------------------------+

|  derivedAgregateName.Len  (8б len)|  <-- Смещение 16
+-----------------------------------+

|  base.baseName.Data (8 байт ptr)  |  <-- Смещение 24
+-----------------------------------+

|  base.baseName.Len  (8 байт len)  |  <-- Смещение 32
+-----------------------------------+
Размер структуры = 40 байт
*/
/*type DerivedAgregate struct {
	arg                 uint64
	derivedAgregateName string
	base                Base
}*/

// Wrong C-style inheritance, Base struct field must be first field. Without SegFault
/*
+-----------------------------------+

|  derivedAgregateName.Data (8б ptr)|  <-- Смещение 0  🔍 Станет baseName.Data
+-----------------------------------+

|  derivedAgregateName.Len  (8б len)|  <-- Смещение 8  🔍 Станет baseName.Len
+-----------------------------------+

|       arg           (8 байт uint64|  <-- Смещение 16
+-----------------------------------+

|  base.baseName.Data (8 байт ptr)  |  <-- Смещение 24
+-----------------------------------+

|  base.baseName.Len  (8 байт len)  |  <-- Смещение 32
+-----------------------------------+
Размер структуры = 40 байт
*/
/*type DerivedAgregate struct {
	derivedAgregateName string
	arg                 uint64
	base                Base
}*/

func (d *DerivedAgregate) Print() {
	fmt.Printf("DerivedAgregate base name is %q, arg = %d, derived name is %q\n", d.base.baseName, d.arg, d.derivedAgregateName)
}

func PrintDerivedAgregate(d *DerivedAgregate) {
	d.Print()
}

// Correct C-style inheritance
/*
+-----------------------------------+

|  Base.baseName.Data (8 байт ptr)  |  <-- Смещение 0  | (Встроенное
+-----------------------------------+                  |  поле Base)

|  Base.baseName.Len  (8 байт len)  |  <-- Смещение 8  |
+-----------------------------------+

|       arg           (8 байт uint64|  <-- Смещение 16
+-----------------------------------+

|  derivedEmbedName.Data (8 байт ptr|  <-- Смещение 24
+-----------------------------------+

|  derivedEmbedName.Len  (8 байт len|  <-- Смещение 32
+-----------------------------------+
Размер структуры = 40 байт
*/
type DerivedEmbed struct {
	Base
	arg              uint64
	derivedEmbedName string
}

// Wrong C-style inheritance, Base struct field must be first field. With SefFault
/*
+-----------------------------------+

|       arg           (8 байт uint64|  <-- Смещение 0  💥 Станет Base.baseName.Data!
+-----------------------------------+

|  derivedEmbedName.Data (8 байт ptr|  <-- Смещение 8  💥 Станет Base.baseName.Len!
+-----------------------------------+

|  derivedEmbedName.Len  (8 байт len|  <-- Смещение 16
+-----------------------------------+

|  Base.baseName.Data (8 байт ptr)  |  <-- Смещение 24
+-----------------------------------+

|  Base.baseName.Len  (8 байт len)  |  <-- Смещение 32
+-----------------------------------+
Размер структуры = 40 байт
*/
/*type DerivedEmbed struct {
	arg              uint64
	derivedEmbedName string
	Base
}*/

// Wrong C-style inheritance, Base struct field must be first field. Without SefFault
/*
+-----------------------------------+

|  derivedEmbedName.Data (8 байт ptr|  <-- Смещение 0  🔍 Станет Base.baseName.Data
+-----------------------------------+

|  derivedEmbedName.Len  (8 байт len|  <-- Смещение 8  🔍 Станет Base.baseName.Len
+-----------------------------------+

|       arg           (8 байт uint64|  <-- Смещение 16
+-----------------------------------+

|  Base.baseName.Data (8 байт ptr)  |  <-- Смещение 24
+-----------------------------------+

|  Base.baseName.Len  (8 байт len)  |  <-- Смещение 32
+-----------------------------------+
Размер структуры = 40 байт
*/
/*type DerivedEmbed struct {
	derivedEmbedName string
	arg              uint64
	Base
}*/

func (d *DerivedEmbed) Print() {
	fmt.Printf("DerivedEmbed base name is %q, arg = %d, derived name is %q\n", d.baseName, d.arg, d.derivedEmbedName)
}

func PrintDerivedEmbed(d *DerivedEmbed) {
	d.Print()
}

func main() {
	da := DerivedAgregate{base: Base{baseName: "Base Into Derived Agregate"}, arg: 1024, derivedAgregateName: "Derived Agregate Name"}
	de := DerivedEmbed{Base: Base{baseName: "Base Into Derived Embed"}, arg: 2048, derivedEmbedName: "Derived Embed Name"}

	fmt.Println("Call PrintDerivedAgregate(&da) :")
	PrintDerivedAgregate(&da)
	fmt.Println("Call PrintBase(CastPtrTo[Base](&da)) :")
	PrintBase(CastPtrTo[Base](&da))

	fmt.Println()

	fmt.Println("Call PrintDerivedEmbed(&de) :")
	PrintDerivedEmbed(&de)
	fmt.Println("Call PrintBase(CastPtrTo[Base](&de)) :")
	PrintBase(CastPtrTo[Base](&de))
}
