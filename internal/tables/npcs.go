package tables

import (
	"fmt"

	"github.com/idevelopthings/bdo-data-extractor/internal/bss"
	"github.com/idevelopthings/bdo-data-extractor/src/model"
	"github.com/idevelopthings/bdo-data-extractor/src/models"
)

// DecodeNPCs reads npcsimply.bss. It is a PABR table laid out as
// [PABR][u32 rowCount][rowCount × 35-byte records][string table], where the
// string table is appended at the pointer stored in the last 8 bytes. Each record
// holds the NPC id at u32@0 and two string references at u32@22 / u32@26 (the
// index is the value >> 8) into the (UTF-8) string table: name and title.
// Before client 5312 the id was a u16, so records were 33 bytes with the
// references at @20 / @24; both layouts are read.
func DecodeNPCs(data []byte) ([]model.NPC, error) {
	h, err := bss.OpenPABR(data)
	if err != nil {
		return nil, fmt.Errorf("npcsimply: %w", err)
	}
	strs := bss.ReadStringTable(data, h.StringTablePos)
	str := func(i int) string {
		if i >= 0 && i < len(strs) {
			return strs[i]
		}
		return ""
	}
	recSize := (h.StringTablePos - h.RecordsStart) / h.Rows
	if h.Rows <= 0 || recSize*h.Rows != h.StringTablePos-h.RecordsStart || (recSize != 33 && recSize != 35) {
		return nil, fmt.Errorf("npcsimply: %d rows do not tile %d record bytes as 33- or 35-byte records", h.Rows, h.StringTablePos-h.RecordsStart)
	}
	idWidth := recSize - 31 // 2 (u16 id) or 4 (u32 id); the rest of the record is the same
	out := make([]model.NPC, 0, h.Rows)
	for i := 0; i < h.Rows; i++ {
		o := h.RecordsStart + i*recSize
		rec := data[o : o+recSize]
		name := str(int(bss.U32(rec, idWidth+18) >> 8))
		if name == "" {
			continue
		}
		id := bss.U32(rec, 0)
		if idWidth == 2 {
			id = uint32(bss.U16(rec, 0))
		}
		out = append(
			out, model.NPC{
				BaseFor: models.NewBaseFor[model.NPC](id),
				ID:      id,
				Name:    name,
				Title:   str(int(bss.U32(rec, idWidth+22) >> 8)),
			},
		)
	}
	return out, nil
}
