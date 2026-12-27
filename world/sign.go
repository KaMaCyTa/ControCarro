//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

type SignText [4]string

type signRecord struct {
	X     int32     `json:"x"`
	Y     int32     `json:"y"`
	Z     int32     `json:"z"`
	Lines [4]string `json:"lines"`
}

func (w *World) SetSignText(x, y, z int32, lines SignText) {
	ts := w.ensureTiles()
	ts.signsMu.Lock()
	ts.signs[[3]int32{x, y, z}] = lines
	ts.signsMu.Unlock()
	w.InvalidateChunk(x>>4, z>>4)
}

func (w *World) SignTextAt(x, y, z int32) SignText {
	ts := w.ensureTiles()
	ts.signsMu.RLock()
	v := ts.signs[[3]int32{x, y, z}]
	ts.signsMu.RUnlock()
	return v
}

func (w *World) ClearSignText(x, y, z int32) {
	ts := w.ensureTiles()
	ts.signsMu.Lock()
	delete(ts.signs, [3]int32{x, y, z})
	ts.signsMu.Unlock()
	w.InvalidateChunk(x>>4, z>>4)
}

func (w *World) signRecords() []signRecord {
	ts := w.ensureTiles()
	ts.signsMu.RLock()
	out := make([]signRecord, 0, len(ts.signs))
	for p, lines := range ts.signs {
		out = append(out, signRecord{X: p[0], Y: p[1], Z: p[2], Lines: lines})
	}
	ts.signsMu.RUnlock()
	return out
}

func (w *World) restoreSigns(records []signRecord) {
	ts := w.ensureTiles()
	ts.signsMu.Lock()
	for k := range ts.signs {
		delete(ts.signs, k)
	}
	for _, r := range records {
		ts.signs[[3]int32{r.X, r.Y, r.Z}] = r.Lines
	}
	ts.signsMu.Unlock()
}

func SetSignText(x, y, z int32, lines SignText) { Default.SetSignText(x, y, z, lines) }
func SignTextAt(x, y, z int32) SignText         { return Default.SignTextAt(x, y, z) }
func ClearSignText(x, y, z int32)               { Default.ClearSignText(x, y, z) }
func signRecords() []signRecord                 { return Default.signRecords() }
func restoreSigns(records []signRecord)         { Default.restoreSigns(records) }
