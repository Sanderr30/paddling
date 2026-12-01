package images

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"io"
	"mime"
)

func imageType(header, detected string, data []byte) string {
	declared, _, err := mime.ParseMediaType(header)
	if err != nil {
		return ""
	}
	switch declared {
	case "image/svg+xml":
		if isSVG(data) {
			return declared
		}
		return ""
	case "image/avif", "image/avif-sequence":
		if isAVIF(data) {
			return "image/avif"
		}
		return ""
	case "image/pjpeg", "image/jpg":
		declared = "image/jpeg"
	case "image/x-png":
		declared = "image/png"
	case "image/vnd.microsoft.icon":
		declared = "image/x-icon"
	case "image/x-ms-bmp":
		declared = "image/bmp"
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp", "image/x-icon":
	default:
		return ""
	}
	if declared == detected {
		return declared
	}
	return ""
}

func isSVG(data []byte) bool {
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	foundRoot := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return foundRoot
		}
		if err != nil {
			return false
		}
		switch tok := token.(type) {
		case xml.StartElement:
			if foundRoot || tok.Name.Space != "http://www.w3.org/2000/svg" || tok.Name.Local != "svg" {
				return false
			}
			if err := decoder.Skip(); err != nil {
				return false
			}
			foundRoot = true
		case xml.CharData:
			if len(bytes.TrimSpace(tok)) != 0 {
				return false
			}
		}
	}
}

// An AVIF file identifies itself with the avif or avis major or compatible
// brand in its ISO Base Media File Format file-type box.
func isAVIF(data []byte) bool {
	if len(data) < 16 || string(data[4:8]) != "ftyp" {
		return false
	}
	end := uint64(binary.BigEndian.Uint32(data[:4]))
	headerSize := 8
	switch end {
	case 0:
		end = uint64(len(data))
	case 1:
		end = binary.BigEndian.Uint64(data[8:16])
		headerSize = 16
	}
	if end > uint64(len(data)) || end < uint64(headerSize+8) || (end-uint64(headerSize))%4 != 0 {
		return false
	}
	for pos := headerSize; pos < int(end); pos += 4 {
		if pos == headerSize+4 {
			continue
		} // Minor version, not a brand.
		brand := string(data[pos : pos+4])
		if brand == "avif" || brand == "avis" {
			return true
		}
	}
	return false
}
