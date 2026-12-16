package tables

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestDecodeCharacterItemServices(t *testing.T) {
	t.Parallel()

	var record bytes.Buffer
	_ = binary.Write(&record, binary.LittleEndian, uint16(0x010c))
	_ = binary.Write(&record, binary.LittleEndian, uint16(0x0600))
	writeTestUTF16(&record, "Secret Shop")
	writeTestUTF16(&record, "!checktime(2,22);")
	_ = binary.Write(&record, binary.LittleEndian, uint16(51101))

	rows, err := DecodeCharacterItemServices(testCharacterOffsetIndex(40068, uint32(record.Len())), record.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	got, ok := rows[40068]
	if !ok {
		t.Fatal("shop row missing")
	}
	if got.SourceName != "Secret Shop" || got.ConditionDSL != "!checktime(2,22);" || got.Unknown0 != 0x010c || got.UnknownKey != 51101 {
		t.Fatalf("unexpected shop: %+v", got)
	}
}

func TestDecodeCharacterItemServicesRejectsUnexpectedTag(t *testing.T) {
	t.Parallel()

	record := make([]byte, 4)
	binary.LittleEndian.PutUint16(record[2:], 0x0601)
	_, err := DecodeCharacterItemServices(testCharacterOffsetIndex(123, uint32(len(record))), record)
	if err == nil {
		t.Fatal("expected layout error")
	}
}

func TestDecodeCharacterItemServicesOmitsEmptyModule(t *testing.T) {
	t.Parallel()

	var record bytes.Buffer
	_ = binary.Write(&record, binary.LittleEndian, uint16(0x0100))
	_ = binary.Write(&record, binary.LittleEndian, uint16(0x0600))
	writeTestUTF16(&record, "")
	writeTestUTF16(&record, "")
	_ = binary.Write(&record, binary.LittleEndian, uint16(0))

	rows, err := DecodeCharacterItemServices(testCharacterOffsetIndex(123, uint32(record.Len())), record.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("got %d rows, want none", len(rows))
	}
}

// testCharacterOffsetIndex is a one-row characterfunction index of client 5312:
// [u32 character key, u32 offset, u32 size] and the 12-byte PABR footer.
func testCharacterOffsetIndex(key uint32, size uint32) []byte {
	index := append([]byte("PABR"), make([]byte, 4+12+12)...)
	binary.LittleEndian.PutUint32(index[4:], 1)
	binary.LittleEndian.PutUint32(index[8:], key)
	binary.LittleEndian.PutUint32(index[12:], 0)
	binary.LittleEndian.PutUint32(index[16:], size)

	return index
}
