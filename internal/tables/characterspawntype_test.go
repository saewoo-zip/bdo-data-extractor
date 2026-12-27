package tables

import (
	"encoding/binary"
	"reflect"
	"strings"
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
	index, data := characterSpawnTypeFixture([]spawnTypeTestRow{{key: 1, types: []int{41, 46}}})
	got, err := DecodeCharacterSpawnTypes(index, data)
	if err != nil {
		t.Fatalf("DecodeCharacterSpawnTypes: %v", err)
	}
	want := model.NPCSpawnTypes{model.NPCSpawnTypeUnknown41, model.NPCSpawnTypeUnknown46}
	if !reflect.DeepEqual(got[1], want) {
		t.Fatalf("spawn types = %v, want %v", got[1], want)
	}
}

func TestDecodeCharacterSpawnTypesOlderLayouts(t *testing.T) {
	for _, layout := range []struct {
		name            string
		keyWidth, flags int
	}{
		{"client 5312 (u32 id, 46 flags)", 4, 46},
		{"before client 5312 (u16 id, 46 flags)", 2, 46},
	} {
		t.Run(layout.name, func(t *testing.T) {
			index, data := characterSpawnTypeFixtureLayout([]spawnTypeTestRow{{key: 40029, types: []int{4, 45}}}, layout.keyWidth, layout.flags)
			got, err := DecodeCharacterSpawnTypes(index, data)
			if err != nil {
				t.Fatalf("DecodeCharacterSpawnTypes: %v", err)
			}
			want := model.NPCSpawnTypes{model.NPCSpawnTypeImportantNPC, model.NPCSpawnTypeChurchBuff}
			if !reflect.DeepEqual(got[40029], want) {
				t.Fatalf("spawn types = %v, want %v", got[40029], want)
			}
		})
	}
}

func TestDecodeCharacterSpawnTypesRejectsUnknownFlagCount(t *testing.T) {
	index, data := characterSpawnTypeFixtureLayout([]spawnTypeTestRow{{key: 40029, types: []int{4}}}, 4, 48)
	if _, err := DecodeCharacterSpawnTypes(index, data); err == nil || !strings.Contains(err.Error(), "48 role flags") {
		t.Fatalf("flag count error = %v", err)
	}
}

type spawnTypeTestRow struct {
	key   uint32
	types []int
}

// characterSpawnTypeFixture builds the client 5321 layout: u32 character keys
// and 47 role flags.
func characterSpawnTypeFixture(rows []spawnTypeTestRow) ([]byte, []byte) {
	return characterSpawnTypeFixtureLayout(rows, 4, 47)
}

// characterSpawnTypeFixtureLayout builds a PABR index (rows and the 12-byte
// footer) and the records with keyWidth-byte character keys and flagCount flags.
func characterSpawnTypeFixtureLayout(rows []spawnTypeTestRow, keyWidth, flagCount int) ([]byte, []byte) {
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
		flags := make([]byte, flagCount)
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
