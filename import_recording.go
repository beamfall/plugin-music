package music

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"strings"
)

func recordingTag(name string) bool {
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "")) {
	case "musicbrainz_trackid", "musicbrainz_recordingid", "musicbrainztrackid", "musicbrainzrecordingid":
		return true
	}
	return false
}

// Inspect metadata only. Bad or absent tags leave path matching available.
func containerRecordingID(ctx context.Context, src io.Reader, header []byte, rest io.Reader) (string, error) {
	var id string
	if string(header[:4]) == "fLaC" {
		id = flacRecordingID(io.LimitReader(io.MultiReader(bytes.NewReader(header[4:]), rest), maxLocalM3UMediaBytes))
	} else if r, ok := src.(io.ReaderAt); ok {
		// Skip mdat without reading it, including when moov follows the audio.
		atoms := 4096
		id = mp4RecordingID(ctx, r, 0, 1<<62, []string{"moov", "udta", "meta", "ilst", "----"}, &atoms)
	}
	return id, ctx.Err()
}

func flacRecordingID(r io.Reader) string {
	var block [4]byte
	for range 1024 {
		if _, err := io.ReadFull(r, block[:]); err != nil {
			break
		}
		size := int64(binary.BigEndian.Uint32(block[:]) & 0xffffff)
		if block[0]&0x7f == 4 { // Vorbis comment
			body, err := io.ReadAll(io.LimitReader(r, size))
			if err != nil || int64(len(body)) != size {
				break
			}
			take := func() ([]byte, bool) {
				if len(body) < 4 {
					return nil, false
				}
				n := binary.LittleEndian.Uint32(body)
				body = body[4:]
				if uint64(n) > uint64(len(body)) {
					return nil, false
				}
				v := body[:n]
				body = body[n:]
				return v, true
			}
			if _, ok := take(); !ok || len(body) < 4 {
				break
			}
			count := binary.LittleEndian.Uint32(body)
			body = body[4:]
			for range min(count, 65536) {
				comment, ok := take()
				if !ok {
					break
				}
				key, value, _ := bytes.Cut(comment, []byte("="))
				if recordingTag(string(key)) && mbidPattern.Match(value) {
					return strings.ToLower(string(value))
				}
			}
			break
		}
		if block[0]&0x80 != 0 {
			break
		}
		if _, err := io.CopyN(io.Discard, r, size); err != nil {
			break
		}
	}
	return ""
}

// Walk only the iTunes freeform metadata hierarchy. Both nesting depth
// and total atom reads are bounded independently of file length.
func mp4RecordingID(ctx context.Context, r io.ReaderAt, pos, end int64, path []string, remaining *int) string {
	var mean, name, value string
	var buf [16]byte
	for end-pos >= 8 && *remaining > 0 && ctx.Err() == nil {
		*remaining--
		if _, err := r.ReadAt(buf[:8], pos); err != nil {
			break
		}
		size, header := int64(binary.BigEndian.Uint32(buf[:4])), int64(8)
		if size == 1 {
			if _, err := r.ReadAt(buf[8:], pos+8); err != nil {
				break
			}
			size, header = int64(binary.BigEndian.Uint64(buf[8:])), 16
		}
		if size < header || size > end-pos {
			break
		}
		start := pos + header
		pos += size
		kind := string(buf[4:8])
		if len(path) > 0 {
			if kind != path[0] {
				continue
			}
			if kind == "meta" {
				start += 4
			}
			if id := mp4RecordingID(ctx, r, start, pos, path[1:], remaining); id != "" {
				return id
			}
			continue
		}
		if pos-start < 4 || pos-start > 256 {
			continue
		}
		data := make([]byte, pos-start)
		if _, err := r.ReadAt(data, start); err != nil {
			break
		}
		switch kind {
		case "mean":
			mean = string(data[4:])
		case "name":
			name = string(data[4:])
		case "data":
			if len(data) >= 8 {
				value = string(data[8:])
			}
		}
	}
	if mean == "com.apple.iTunes" && recordingTag(name) && mbidPattern.MatchString(value) {
		return strings.ToLower(value)
	}
	return ""
}
