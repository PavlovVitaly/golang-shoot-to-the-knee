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

func (d *DerivedAgregate) Print() {
	fmt.Printf("DerivedAgregate base name is %q, arg = %d, derived name is %q\n", d.base.baseName, d.arg, d.derivedAgregateName)
}

func PrintDerivedAgregate(d *DerivedAgregate) {
	d.Print()
}

// Correct C-style inheritance
/*
Память (Адрес растет сверху вниз)
+-----------------------------------+

|  base.baseName.Data (8 байт ptr)  |  <-- См. 0   | (Часть Base
+-----------------------------------+              |  внутри

|  base.baseName.Len  (8 байт len)  |  <-- См. 8   |  DerivedAgregate)
+-----------------------------------+

|  arg                 (8б uint64)  |  <-- См. 16  | (Остальные
+-----------------------------------+              |  поля встроенной

|  derivedAgregateName.Data (8б ptr)|  <-- См. 24  |  структуры
+-----------------------------------+              |  DerivedAgregate)

|  derivedAgregateName.Len  (8б len)|  <-- См. 32  |
+-----------------------------------+

|  arg                 (8б uint64)  |  <-- См. 40
+-----------------------------------+

|  derivedEmbedName.Data (8 байт ptr|  <-- См. 48
+-----------------------------------+

|  derivedEmbedName.Len  (8 байт len|  <-- См. 56
+-----------------------------------+
Размер структуры DerivedEmbed = 64 байта
*/
type DerivedEmbed struct {
	DerivedAgregate
	arg              uint64
	derivedEmbedName string
}

func (d *DerivedEmbed) Print() {
	fmt.Printf(
		"DerivedEmbed:\n Base name is %q;\n DerivedAgregate arg = %d;\n DerivedAgregate name is %q;\n DerivedEmbed arg = %d;\n DerivedEmbed name is %q\n",
		d.base.baseName,
		d.DerivedAgregate.arg,
		d.derivedAgregateName,
		d.arg,
		d.derivedEmbedName)
}

func PrintDerivedEmbed(d *DerivedEmbed) {
	d.Print()
}

func main() {
	de := DerivedEmbed{
		DerivedAgregate: DerivedAgregate{base: Base{baseName: "Base Into Derived Agregate"},
			arg:                 1024,
			derivedAgregateName: "Derived Agregate Name"},
		arg:              2048,
		derivedEmbedName: "Derived Embed Name"}

	fmt.Println("Call PrintDerivedEmbed(&de) :")
	PrintDerivedEmbed(&de)
	fmt.Println()
	fmt.Println("Call PrintBase(CastPtrTo[DerivedAgregate](&de)) :")
	PrintDerivedAgregate(CastPtrTo[DerivedAgregate](&de))
	fmt.Println()
	fmt.Println("Call PrintBase(CastPtrTo[Base](&de)) :")
	PrintBase(CastPtrTo[Base](&de))
}
