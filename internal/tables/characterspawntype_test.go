package tables

import (
	"encoding/binary"
	"reflect"
	"testing"

	"github.com/idevelopthings/bdo-data-extractor/src/model"
)

func TestDecodeCharacterSpawnTypes(t *testing.T) {
	index, data := characterSpawnTypeFixture([]spawnTypeTestRow{
		{key: 40029, types: []int{4, 10, 12}},
		{key: 50010, types: []int{2, 4}},
	})

	got, err := DecodeCharacterSpawnTypes(index, data)
	if err != nil {
		t.Fatalf("DecodeCharacterSpawnTypes: %v", err)
	}
	want := model.NPCSpawnTypes{
		model.NPCSpawnTypeImportantNPC,
		model.NPCSpawnTypeIntimacy,
		model.NPCSpawnTypeExplorer,
	}
	if !reflect.DeepEqual(got[40029], want) {
		t.Fatalf("spawn types = %v, want %v", got[40029], want)
	}
}

func TestDecodeCharacterSpawnTypesPreservesUnknownType(t *testing.T) {
	index, data := characterSpawnTypeFixture([]spawnTypeTestRow{{key: 1, types: []int{41}}})
	got, err := DecodeCharacterSpawnTypes(index, data)
	if err != nil {
		t.Fatalf("DecodeCharacterSpawnTypes: %v", err)
	}
	want := model.NPCSpawnTypes{model.NPCSpawnTypeUnknown41}
	if !reflect.DeepEqual(got[1], want) {
		t.Fatalf("spawn types = %v, want %v", got[1], want)
	}
}

func TestDecodeCharacterSpawnTypesBeforeClient5312(t *testing.T) {
	index, data := characterSpawnTypeFixtureKeyed([]spawnTypeTestRow{{key: 40029, types: []int{4}}}, 2)
	got, err := DecodeCharacterSpawnTypes(index, data)
	if err != nil {
		t.Fatalf("DecodeCharacterSpawnTypes: %v", err)
	}
	if want := (model.NPCSpawnTypes{model.NPCSpawnTypeImportantNPC}); !reflect.DeepEqual(got[40029], want) {
		t.Fatalf("spawn types = %v, want %v", got[40029], want)
	}
}

type spawnTypeTestRow struct {
	key   uint32
	types []int
}

// characterSpawnTypeFixture builds the client 5312 layout: u32 character keys.
func characterSpawnTypeFixture(rows []spawnTypeTestRow) ([]byte, []byte) {
	return characterSpawnTypeFixtureKeyed(rows, 4)
}

// characterSpawnTypeFixtureKeyed builds a PABR index (rows and the 12-byte
// footer) and the records with keyWidth-byte character keys.
func characterSpawnTypeFixtureKeyed(rows []spawnTypeTestRow, keyWidth int) ([]byte, []byte) {
	appendKey := func(dst []byte, key uint32) []byte {
		if keyWidth == 2 {
			return binary.LittleEndian.AppendUint16(dst, uint16(key))
		}
		return binary.LittleEndian.AppendUint32(dst, key)
	}
	index := append([]byte("PABR"), make([]byte, 4)...)
	binary.LittleEndian.PutUint32(index[4:], uint32(len(rows)))
	data := binary.LittleEndian.AppendUint32(nil, uint32(len(rows)))
	for _, row := range rows {
		offset := len(data)
		record := appendKey(nil, row.key)
		flags := make([]byte, 46)
		for _, spawnType := range row.types {
			flags[spawnType] = 1
		}
		record = append(record, flags...)
		data = append(data, record...)

		index = appendKey(index, row.key)
		index = binary.LittleEndian.AppendUint32(index, uint32(offset))
		index = binary.LittleEndian.AppendUint32(index, uint32(len(record)))
	}
	return append(index, make([]byte, 12)...), data
}
