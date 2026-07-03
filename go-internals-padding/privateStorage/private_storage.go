package privateStorage

import (
	"fmt"
	"io"
)

func CreatePrivateStorage(
	uint64Field uint64,
	float64Field float64,
	name string,
	arr [5]uint8,
	int16Field int16,
	uint8Field uint8) PrivateStorage {
	return PrivateStorage{
		uint64Field:  uint64Field,
		float64Field: float64Field,
		name:         name,
		arr:          arr,
		int16Field:   int16Field,
		uint8Field:   uint8Field,
	}
}

func (ps *PrivateStorage) PrintPrivateStorage(w io.Writer) {
	fmt.Fprintf(w, "%d\t%.3f\t%s\t%v\t%d\t%d\n",
		ps.uint64Field,
		ps.float64Field,
		ps.name,
		ps.arr,
		ps.int16Field,
		ps.uint8Field,
	)
}

/*
Смещение (Байты)

	         +---+---+---+---+---+---+---+---+
	0 - 7    |          uint64Field          |  <- 8 байт
	         +---+---+---+---+---+---+---+---+
	8 - 15   |         float64Field          |  <- 8 байт
	         +---+---+---+---+---+---+---+---+
	16 - 23  |     name (Pointer to data)    |  <- 8 байт (1-я часть строки)
			 +---+---+---+---+---+---+---+---+
	24 - 31  |         name (Length)         |  <- 8 байт (2-я часть строки)
			 +---+---+---+---+---+---+---+---+
	32 - 39  |arr|arr|arr|arr|arr| P | int64Field|  <- 5 б. массива + 1 б. паддинга + 2 б. uint16
			 +---+---+---+---+---+---+---+---+
	40 - 47  |u8F| P | P | P | P | P | P | P |  <- 1 б. поля + 7 байт хвостового паддинга
			 +---+---+---+---+---+---+---+---+
*/
type PrivateStorage struct {
	uint64Field  uint64
	float64Field float64
	name         string
	arr          [5]uint8
	int16Field   int16
	uint8Field   uint8
}
