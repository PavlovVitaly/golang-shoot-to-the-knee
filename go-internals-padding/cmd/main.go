package main

import (
	"fmt"
	ps "go-internals-padding/privateStorage"
	"os"
	"runtime"
	"text/tabwriter"
	"unsafe"
)

func CastPtrTo[ToType any](from unsafe.Pointer) *ToType {
	return (*ToType)(from)
}

func main() {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0) // Writer with set format
	defer w.Flush()

	storage := ps.CreatePrivateStorage(1024, 3.14, "original private storage name", [5]uint8{1, 2, 3, 4, 5}, 128, 16)

	fields_size := make([]uintptr, 0, 6)
	fields_size = append(fields_size, unsafe.Sizeof(uint64(0)))
	fields_size = append(fields_size, unsafe.Sizeof(float64(0)))
	fields_size = append(fields_size, unsafe.Sizeof(string("")))
	fields_size = append(fields_size, unsafe.Sizeof([5]uint8{}))
	fields_size = append(fields_size, unsafe.Sizeof(int16(0)))
	fields_size = append(fields_size, unsafe.Sizeof(uint8(0)))

	fields_offset := make([]uintptr, 0, 7)
	fields_offset = append(fields_offset, 0)                                                    // Offset for pointing to uint64Field (1st field of PrivateStructure)
	fields_offset = append(fields_offset, fields_offset[len(fields_offset)-1]+fields_size[0])   // Offset for pointing to float64Field (2nd field of PrivateStructure)
	fields_offset = append(fields_offset, fields_offset[len(fields_offset)-1]+fields_size[1])   // Offset for pointing to name (3rd field of PrivateStructure)
	fields_offset = append(fields_offset, fields_offset[len(fields_offset)-1]+fields_size[2])   // Offset for pointing to arr (4th field of PrivateStructure)
	fields_offset = append(fields_offset, fields_offset[len(fields_offset)-1]+fields_size[3]+1) // Offset for pointing to int16Field (5th field of PrivateStructure)
	fields_offset = append(fields_offset, fields_offset[len(fields_offset)-1]+fields_size[4])   // Offset for pointing to uint8Field (6th field of PrivateStructure)
	fields_offset = append(fields_offset, fields_offset[len(fields_offset)-1]+fields_size[5]+7) // This offset is located immediately behind the storage struct

	fmt.Fprintln(w, "Fields sizes (in bytes): ", fields_size)
	fmt.Fprintln(w, "Fields offsets (in bytes): ", fields_offset)
	fmt.Fprintln(w, "Sizeof private storage struct (in bytes): ", unsafe.Sizeof(storage))

	fmt.Fprintln(w, "UINT64\tFLOAT64\tNAME\tARR\tINT16\tUINT8")
	fmt.Fprintln(w, "------\t-------\t----\t---\t-----\t-----")
	storage.PrintPrivateStorage(w)

	ptr := uintptr(unsafe.Pointer(&storage))

	// Changing private field of storage uint64Field
	uint64Field := CastPtrTo[uint64](unsafe.Pointer(ptr + fields_offset[0]))
	*uint64Field = 2048
	storage.PrintPrivateStorage(w)

	// Changing private field of storage float64Field
	f := CastPtrTo[float64](unsafe.Pointer(ptr + fields_offset[1]))
	*f = 22.22
	storage.PrintPrivateStorage(w)

	// Changing private field of storage name
	name := CastPtrTo[string](unsafe.Pointer(ptr + fields_offset[2]))
	*name = "rewrited private storage name XD XD XD XD XD XD"
	storage.PrintPrivateStorage(w)

	// Changing private field of storage arr
	arr := CastPtrTo[[5]uint8](unsafe.Pointer(ptr + fields_offset[3]))
	arr[0] = 22
	arr[1] = 33
	arr[2] = 44
	arr[3] = 55
	arr[4] = 66
	storage.PrintPrivateStorage(w)

	// Changing private field of storage int16Field
	int16Field := CastPtrTo[int16](unsafe.Pointer(ptr + fields_offset[4]))
	*int16Field = -128
	storage.PrintPrivateStorage(w)

	// Changing private field of storage uint8Field
	uint8Field := CastPtrTo[uint8](unsafe.Pointer(ptr + fields_offset[5]))
	*uint8Field = 64
	storage.PrintPrivateStorage(w)

	// Bonus: hide some data into padding space of PrivateStorage struct (storage)
	uint32HideField := CastPtrTo[uint32](unsafe.Pointer(ptr + fields_offset[5] + 4))
	*uint32HideField = 65111

	fmt.Fprintln(w)
	fmt.Fprintln(w, "After writing hidden data to private storage")
	fmt.Fprintln(w, "------\t-------\t----\t---\t-----\t-----")
	storage.PrintPrivateStorage(w)

	uint32HideField2 := CastPtrTo[uint32](unsafe.Pointer(ptr + fields_offset[5] + 4))
	fmt.Fprintln(w, "Read stored hidden field: ", *uint32HideField2)

	copyStorage := storage
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Copy of private storage")
	fmt.Fprintln(w, "------\t-------\t----\t---\t-----\t-----")
	copyStorage.PrintPrivateStorage(w)

	copyPtr := uintptr(unsafe.Pointer(&copyStorage))
	copyUint32HideField := CastPtrTo[uint32](unsafe.Pointer(copyPtr + fields_offset[5] + 4))
	fmt.Fprintln(w, "Read copied hidden field: ", *copyUint32HideField)

	// Protecting storage and copyStorage from GC
	runtime.KeepAlive(&storage)
	runtime.KeepAlive(&copyStorage)
}
