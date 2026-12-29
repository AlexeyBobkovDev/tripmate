package places_osm_provider

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"
)

// Limits of one OSM PBF block. The format caps a blob header at 64 KiB and an
// uncompressed blob at 32 MiB, so these bounds also protect against a corrupt
// or truncated file.
const (
	maxPBFBlobHeaderBytes = 64 << 10
	maxPBFBlobBytes       = 32 << 20
)

// ErrPBFUnsupported marks a PBF file the reader cannot decode: an unknown
// compression, an unsupported required feature, or a corrupt structure.
var ErrPBFUnsupported = errors.New("unsupported osm pbf")

// PBFNode is one OpenStreetMap node read from a PBF file.
type PBFNode struct {
	// Tags are the raw OSM tags of the node.
	Tags map[string]string
	// Timestamp is the last edit time reported by the file, zero when the
	// file omits it.
	Timestamp time.Time
	// ID is the OSM node id.
	ID int64
	// Lat and Lon are the coordinates in degrees.
	Lat, Lon float64
}

// PBFReader streams nodes from an OSM PBF file. It keeps one block at a time
// in memory, so it also works for country-sized Geofabrik extracts.
type PBFReader struct {
	reader *bufio.Reader
	// Nodes counts the nodes read so far.
	Nodes int64
	// Ways and Relations count the non-node elements that were read and
	// skipped: the importer maps nodes only.
	Ways, Relations int64
}

// NewPBFReader returns a streaming reader for an OSM PBF file.
func NewPBFReader(r io.Reader) *PBFReader {
	if buffered, ok := r.(*bufio.Reader); ok {
		return &PBFReader{reader: buffered}
	}
	return &PBFReader{reader: bufio.NewReaderSize(r, 64<<10)}
}

// Each calls visit for every node in the file until the file ends, visit
// returns an error, or ctx is canceled. Ways and relations are counted and
// skipped: a place is a node in this importer.
//
//nolint:gocyclo,govet // binary protobuf decoding: branchy by format, err shadowed in cases
func (r *PBFReader) Each(ctx context.Context, visit func(PBFNode) error) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		var sizeBuf [4]byte
		if _, err := io.ReadFull(r.reader, sizeBuf[:]); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("read pbf blob header size: %w", err)
		}
		headerSize := int(binary.BigEndian.Uint32(sizeBuf[:]))
		if headerSize <= 0 || headerSize > maxPBFBlobHeaderBytes {
			return fmt.Errorf("%w: blob header size %d", ErrPBFUnsupported, headerSize)
		}
		headerBytes := make([]byte, headerSize)
		if _, err := io.ReadFull(r.reader, headerBytes); err != nil {
			return fmt.Errorf("read pbf blob header: %w", err)
		}
		blobType, dataSize, err := parsePBFBlobHeader(headerBytes)
		if err != nil {
			return err
		}
		if dataSize <= 0 || dataSize > maxPBFBlobBytes {
			return fmt.Errorf("%w: blob size %d", ErrPBFUnsupported, dataSize)
		}
		blobBytes := make([]byte, dataSize)
		if _, err := io.ReadFull(r.reader, blobBytes); err != nil {
			return fmt.Errorf("read pbf blob: %w", err)
		}
		payload, err := decodePBFBlob(blobBytes)
		if err != nil {
			return err
		}
		switch blobType {
		case "OSMHeader":
			if err := checkPBFHeader(payload); err != nil {
				return err
			}
		case "OSMData":
			if err := r.eachDataBlock(ctx, payload, visit); err != nil {
				return err
			}
		default:
			// Unknown block types are forward-compatible additions.
		}
	}
}

// eachDataBlock decodes one PrimitiveBlock and visits its nodes in file order.
//
//nolint:gocyclo,gosec // binary protobuf decoding: branchy by format, explicit width casts
func (r *PBFReader) eachDataBlock(ctx context.Context, data []byte, visit func(PBFNode) error) error {
	block := pbfBlock{granularity: 100, dateGranularity: 1000}
	var stringTableBytes []byte
	var groups [][]byte
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, err := msg.key()
		if err != nil {
			return err
		}
		switch field {
		case 1:
			if stringTableBytes, err = msg.bytesValue(); err != nil {
				return err
			}
		case 2:
			group, err := msg.bytesValue()
			if err != nil {
				return err
			}
			groups = append(groups, group)
		case 17:
			value, err := msg.varintValue()
			if err != nil {
				return err
			}
			block.granularity = int64(int32(value))
		case 18:
			value, err := msg.varintValue()
			if err != nil {
				return err
			}
			block.dateGranularity = int64(int32(value))
		case 19:
			value, err := msg.varintValue()
			if err != nil {
				return err
			}
			block.latOffset = int64(value)
		case 20:
			value, err := msg.varintValue()
			if err != nil {
				return err
			}
			block.lonOffset = int64(value)
		default:
			if err := msg.skip(wire); err != nil {
				return err
			}
		}
	}
	strings, err := parsePBFStringTable(stringTableBytes)
	if err != nil {
		return err
	}
	for _, group := range groups {
		if err := r.eachGroup(ctx, group, block, strings, visit); err != nil {
			return err
		}
	}
	return nil
}

// eachGroup visits the nodes of one PrimitiveGroup and counts the skipped
// ways and relations.
//
//nolint:gocyclo // binary protobuf decoding is branchy by format
func (r *PBFReader) eachGroup(
	ctx context.Context,
	group []byte,
	block pbfBlock,
	strings []string,
	visit func(PBFNode) error,
) error {
	msg := pbfMessage{data: group}
	for msg.more() {
		if err := ctx.Err(); err != nil {
			return err
		}
		field, wire, err := msg.key()
		if err != nil {
			return err
		}
		switch field {
		case 1:
			nodeBytes, err := msg.bytesValue()
			if err != nil {
				return err
			}
			node, err := decodePBFNode(nodeBytes, block, strings)
			if err != nil {
				return err
			}
			r.Nodes++
			if err := visit(node); err != nil {
				return err
			}
		case 2:
			denseBytes, err := msg.bytesValue()
			if err != nil {
				return err
			}
			if err := r.eachDenseNode(ctx, denseBytes, block, strings, visit); err != nil {
				return err
			}
		case 3:
			if err := msg.skip(wire); err != nil {
				return err
			}
			r.Ways++
		case 4:
			if err := msg.skip(wire); err != nil {
				return err
			}
			r.Relations++
		default:
			if err := msg.skip(wire); err != nil {
				return err
			}
		}
	}
	return nil
}

// decodePBFNode decodes one plain Node message.
//
//nolint:gocyclo,govet // binary protobuf decoding: branchy by format, err shadowed in cases
func decodePBFNode(data []byte, block pbfBlock, strings []string) (PBFNode, error) {
	var (
		id, lat, lon int64
		timestamp    int64
		keys, vals   []uint64
	)
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, err := msg.key()
		if err != nil {
			return PBFNode{}, err
		}
		switch field {
		case 1:
			value, err := msg.varintValue()
			if err != nil {
				return PBFNode{}, err
			}
			id = zigzag(value)
		case 2:
			if keys, err = msg.packedVarints(); err != nil {
				return PBFNode{}, err
			}
		case 3:
			if vals, err = msg.packedVarints(); err != nil {
				return PBFNode{}, err
			}
		case 4:
			info, err := msg.bytesValue()
			if err != nil {
				return PBFNode{}, err
			}
			if timestamp, err = parsePBFInfoTimestamp(info); err != nil {
				return PBFNode{}, err
			}
		case 8:
			value, err := msg.varintValue()
			if err != nil {
				return PBFNode{}, err
			}
			lat = zigzag(value)
		case 9:
			value, err := msg.varintValue()
			if err != nil {
				return PBFNode{}, err
			}
			lon = zigzag(value)
		default:
			if err := msg.skip(wire); err != nil {
				return PBFNode{}, err
			}
		}
	}
	if len(keys) != len(vals) {
		return PBFNode{}, fmt.Errorf("%w: node %d has %d keys and %d values", ErrPBFUnsupported, id, len(keys), len(vals))
	}
	tags := make(map[string]string, len(keys))
	for index := range keys {
		key := stringAt(strings, keys[index])
		if key == "" {
			continue
		}
		tags[key] = stringAt(strings, vals[index])
	}
	return PBFNode{
		ID:        id,
		Lat:       block.latitude(lat),
		Lon:       block.longitude(lon),
		Tags:      tags,
		Timestamp: block.timestamp(timestamp),
	}, nil
}

// eachDenseNode decodes one DenseNodes message. The ids, coordinates and
// timestamps are delta-encoded, and keys_vals holds zero-terminated tag index
// pairs for each node.
//
//nolint:gocyclo,govet // binary protobuf decoding: branchy by format, err shadowed in cases
func (r *PBFReader) eachDenseNode(
	ctx context.Context,
	data []byte,
	block pbfBlock,
	strings []string,
	visit func(PBFNode) error,
) error {
	var ids, lats, lons, keysVals []uint64
	var timestamps []int64
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, err := msg.key()
		if err != nil {
			return err
		}
		switch field {
		case 1:
			if ids, err = msg.packedVarints(); err != nil {
				return err
			}
		case 5:
			info, err := msg.bytesValue()
			if err != nil {
				return err
			}
			if timestamps, err = parsePBFDenseInfoTimestamps(info); err != nil {
				return err
			}
		case 8:
			if lats, err = msg.packedVarints(); err != nil {
				return err
			}
		case 9:
			if lons, err = msg.packedVarints(); err != nil {
				return err
			}
		case 10:
			if keysVals, err = msg.packedVarints(); err != nil {
				return err
			}
		default:
			if err := msg.skip(wire); err != nil {
				return err
			}
		}
	}
	if len(lats) != len(ids) || len(lons) != len(ids) {
		return fmt.Errorf("%w: dense nodes with %d ids, %d latitudes and %d longitudes",
			ErrPBFUnsupported, len(ids), len(lats), len(lons))
	}

	var id, lat, lon int64
	keysValsIndex := 0
	for index := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		id += zigzag(ids[index])
		lat += zigzag(lats[index])
		lon += zigzag(lons[index])

		tags := map[string]string{}
		for keysValsIndex < len(keysVals) {
			key := keysVals[keysValsIndex]
			keysValsIndex++
			if key == 0 {
				break
			}
			if keysValsIndex >= len(keysVals) {
				return fmt.Errorf("%w: dense node %d has a dangling tag key", ErrPBFUnsupported, id)
			}
			value := keysVals[keysValsIndex]
			keysValsIndex++
			if name := stringAt(strings, key); name != "" {
				tags[name] = stringAt(strings, value)
			}
		}

		var timestamp int64
		if index < len(timestamps) {
			timestamp = timestamps[index]
		}
		r.Nodes++
		if err := visit(PBFNode{
			ID:        id,
			Lat:       block.latitude(lat),
			Lon:       block.longitude(lon),
			Tags:      tags,
			Timestamp: block.timestamp(timestamp),
		}); err != nil {
			return err
		}
	}
	return nil
}

// pbfBlock carries the coordinate and timestamp scaling of one PrimitiveBlock.
type pbfBlock struct {
	// granularity is the coordinate unit in nanodegrees.
	granularity int64
	// dateGranularity is the timestamp unit in milliseconds.
	dateGranularity int64
	// latOffset and lonOffset shift the block origin in nanodegrees.
	latOffset int64
	lonOffset int64
}

// latitude converts a raw dense latitude to degrees.
func (b pbfBlock) latitude(raw int64) float64 {
	return 1e-9 * float64(b.latOffset+b.granularity*raw)
}

// longitude converts a raw dense longitude to degrees.
func (b pbfBlock) longitude(raw int64) float64 {
	return 1e-9 * float64(b.lonOffset+b.granularity*raw)
}

// timestamp converts a raw date value to a time, returning the zero time for
// the absent value.
func (b pbfBlock) timestamp(raw int64) time.Time {
	if raw == 0 {
		return time.Time{}
	}
	return time.UnixMilli(b.dateGranularity * raw).UTC()
}

// parsePBFBlobHeader decodes a BlobHeader message into its type and blob size.
func parsePBFBlobHeader(data []byte) (string, int, error) {
	var (
		blobType string
		dataSize int64 = -1
	)
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, err := msg.key()
		if err != nil {
			return "", 0, err
		}
		switch field {
		case 1:
			value, err := msg.bytesValue()
			if err != nil {
				return "", 0, err
			}
			blobType = string(value)
		case 3:
			value, err := msg.varintValue()
			if err != nil {
				return "", 0, err
			}
			dataSize = int64(int32(value)) //nolint:gosec // the field is a protobuf int32
		default:
			if err := msg.skip(wire); err != nil {
				return "", 0, err
			}
		}
	}
	if blobType == "" {
		return "", 0, fmt.Errorf("%w: blob header without a type", ErrPBFUnsupported)
	}
	if dataSize < 0 {
		return "", 0, fmt.Errorf("%w: %s blob without a size", ErrPBFUnsupported, blobType)
	}
	return blobType, int(dataSize), nil
}

// decodePBFBlob returns the uncompressed payload of a Blob message. Only raw
// and zlib payloads are supported; the other compression schemes are rare in
// Geofabrik extracts.
//
//nolint:gocyclo,gosec,govet // binary protobuf decoding: branchy by format, explicit width casts, err shadowed in cases
func decodePBFBlob(data []byte) ([]byte, error) {
	var (
		raw      []byte
		zlibData []byte
		rawSize  int64 = -1
	)
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, err := msg.key()
		if err != nil {
			return nil, err
		}
		switch field {
		case 1:
			if raw, err = msg.bytesValue(); err != nil {
				return nil, err
			}
		case 2:
			value, err := msg.varintValue()
			if err != nil {
				return nil, err
			}
			rawSize = int64(int32(value))
		case 3:
			if zlibData, err = msg.bytesValue(); err != nil {
				return nil, err
			}
		case 4, 5, 6, 7:
			return nil, fmt.Errorf("%w: compressed blob %d", ErrPBFUnsupported, field)
		default:
			if err := msg.skip(wire); err != nil {
				return nil, err
			}
		}
	}
	if zlibData == nil {
		if raw == nil {
			return nil, fmt.Errorf("%w: empty blob", ErrPBFUnsupported)
		}
		return raw, nil
	}

	// raw_size is a hint from the file: never let it raise the uncompressed
	// limit above maxPBFBlobBytes.
	limit := int64(maxPBFBlobBytes)
	if rawSize > 0 && rawSize < limit {
		limit = rawSize
	}
	reader, err := zlib.NewReader(bytes.NewReader(zlibData))
	if err != nil {
		return nil, fmt.Errorf("open zlib blob: %w", err)
	}
	defer reader.Close() //nolint:errcheck // read-only handle: a close error is not actionable
	decoded, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, fmt.Errorf("inflate zlib blob: %w", err)
	}
	if int64(len(decoded)) > limit {
		return nil, fmt.Errorf("%w: zlib blob larger than %d bytes", ErrPBFUnsupported, limit)
	}
	return decoded, nil
}

// checkPBFHeader verifies that the required features of the file are the ones
// the reader implements.
func checkPBFHeader(data []byte) error {
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, keyErr := msg.key()
		if keyErr != nil {
			return keyErr
		}
		if field != 4 {
			if err := msg.skip(wire); err != nil {
				return err
			}
			continue
		}
		feature, err := msg.bytesValue()
		if err != nil {
			return err
		}
		switch string(feature) {
		case "OsmSchema-V0.6", "DenseNodes":
		default:
			return fmt.Errorf("%w: required feature %q", ErrPBFUnsupported, string(feature))
		}
	}
	return nil
}

// parsePBFStringTable decodes the per-block string table.
func parsePBFStringTable(data []byte) ([]string, error) {
	var table []string
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, keyErr := msg.key()
		if keyErr != nil {
			return nil, keyErr
		}
		if field != 1 {
			if err := msg.skip(wire); err != nil {
				return nil, err
			}
			continue
		}
		value, err := msg.bytesValue()
		if err != nil {
			return nil, err
		}
		table = append(table, string(value))
	}
	return table, nil
}

// parsePBFInfoTimestamp returns the timestamp of an Info message, in the
// block's date units.
func parsePBFInfoTimestamp(data []byte) (int64, error) {
	var timestamp int64
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, keyErr := msg.key()
		if keyErr != nil {
			return 0, keyErr
		}
		if field != 2 {
			if err := msg.skip(wire); err != nil {
				return 0, err
			}
			continue
		}
		value, err := msg.varintValue()
		if err != nil {
			return 0, err
		}
		timestamp = int64(value) //nolint:gosec // the field is a protobuf int64
	}
	return timestamp, nil
}

// parsePBFDenseInfoTimestamps returns the per-node timestamps of a DenseInfo
// message, decoded from their delta encoding, in the block's date units.
func parsePBFDenseInfoTimestamps(data []byte) ([]int64, error) {
	var deltas []uint64
	msg := pbfMessage{data: data}
	for msg.more() {
		field, wire, keyErr := msg.key()
		if keyErr != nil {
			return nil, keyErr
		}
		if field != 2 {
			if err := msg.skip(wire); err != nil {
				return nil, err
			}
			continue
		}
		packed, packedErr := msg.packedVarints()
		if packedErr != nil {
			return nil, packedErr
		}
		deltas = packed
	}
	timestamps := make([]int64, len(deltas))
	var current int64
	for index, delta := range deltas {
		current += zigzag(delta)
		timestamps[index] = current
	}
	return timestamps, nil
}

// stringAt returns table[index], or an empty string for an out-of-range index.
func stringAt(table []string, index uint64) string {
	if index >= uint64(len(table)) {
		return ""
	}
	return table[index]
}

// zigzag decodes a protobuf sint64/sint32 value.
func zigzag(value uint64) int64 {
	return int64(value>>1) ^ -int64(value&1)
}

// pbfMessage is a minimal protobuf wire-format decoder over one message.
type pbfMessage struct {
	data []byte
	pos  int
}

// more reports whether unread fields remain.
func (m *pbfMessage) more() bool { return m.pos < len(m.data) }

// varintValue decodes one base-128 varint.
func (m *pbfMessage) varintValue() (uint64, error) {
	var value uint64
	for shift := uint(0); shift < 70; shift += 7 {
		if m.pos >= len(m.data) {
			return 0, fmt.Errorf("%w: truncated varint", ErrPBFUnsupported)
		}
		b := m.data[m.pos]
		m.pos++
		value |= uint64(b&0x7f) << shift
		if b < 0x80 {
			return value, nil
		}
	}
	return 0, fmt.Errorf("%w: varint longer than 10 bytes", ErrPBFUnsupported)
}

// key decodes a field tag into its field number and wire type.
func (m *pbfMessage) key() (int, int, error) {
	value, err := m.varintValue()
	if err != nil {
		return 0, 0, err
	}
	return int(value >> 3), int(value & 7), nil
}

// bytesValue decodes a length-delimited field.
func (m *pbfMessage) bytesValue() ([]byte, error) {
	length, err := m.varintValue()
	if err != nil {
		return nil, err
	}
	//nolint:gosec // the length is checked against the remaining buffer below
	if length > uint64(len(m.data)-m.pos) {
		return nil, fmt.Errorf("%w: length %d exceeds the remaining %d bytes", ErrPBFUnsupported, length, len(m.data)-m.pos)
	}
	value := m.data[m.pos : m.pos+int(length)] //nolint:gosec // length is bounded above
	m.pos += int(length)                       //nolint:gosec // length is bounded above
	return value, nil
}

// packedVarints decodes a packed repeated varint field.
func (m *pbfMessage) packedVarints() ([]uint64, error) {
	data, err := m.bytesValue()
	if err != nil {
		return nil, err
	}
	nested := pbfMessage{data: data}
	values := make([]uint64, 0, len(data)/2)
	for nested.more() {
		value, err := nested.varintValue()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

// skip advances past a field of the given wire type.
func (m *pbfMessage) skip(wire int) error {
	switch wire {
	case 0:
		_, err := m.varintValue()
		return err
	case 1:
		if len(m.data)-m.pos < 8 {
			return fmt.Errorf("%w: truncated fixed64", ErrPBFUnsupported)
		}
		m.pos += 8
		return nil
	case 2:
		_, err := m.bytesValue()
		return err
	case 5:
		if len(m.data)-m.pos < 4 {
			return fmt.Errorf("%w: truncated fixed32", ErrPBFUnsupported)
		}
		m.pos += 4
		return nil
	default:
		return fmt.Errorf("%w: wire type %d", ErrPBFUnsupported, wire)
	}
}
