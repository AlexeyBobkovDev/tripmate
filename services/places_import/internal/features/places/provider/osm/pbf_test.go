package places_osm_provider

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fixtureNode is one node the fixture writer encodes into a PBF file.
type fixtureNode struct {
	timestamp time.Time
	tags      map[string]string
	id        int64
	lat, lon  float64
}

// pbVarint appends a base-128 varint.
func pbVarint(dst []byte, value uint64) []byte {
	for value >= 0x80 {
		dst = append(dst, byte(value)|0x80)
		value >>= 7
	}
	return append(dst, byte(value))
}

// pbTag appends a field tag.
func pbTag(dst []byte, field, wire int) []byte {
	return pbVarint(dst, uint64(field)<<3|uint64(wire))
}

// pbVarintField appends a varint field.
func pbVarintField(dst []byte, field int, value uint64) []byte {
	return pbVarint(pbTag(dst, field, 0), value)
}

// pbBytesField appends a length-delimited field.
func pbBytesField(dst []byte, field int, value []byte) []byte {
	dst = pbTag(dst, field, 2)
	dst = pbVarint(dst, uint64(len(value)))
	return append(dst, value...)
}

// pbPackedField appends a packed repeated varint field.
func pbPackedField(dst []byte, field int, values ...uint64) []byte {
	var packed []byte
	for _, value := range values {
		packed = pbVarint(packed, value)
	}
	return pbBytesField(dst, field, packed)
}

// pbZigzag encodes a signed value the protobuf sint way.
func pbZigzag(value int64) uint64 {
	return uint64(value<<1) ^ uint64(value>>63)
}

// writePBFBlock appends one length-prefixed, zlib-compressed PBF block.
func writePBFBlock(t *testing.T, out *bytes.Buffer, blobType string, payload []byte) {
	t.Helper()
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	_, err := writer.Write(payload)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	blob := pbVarintField(nil, 2, uint64(len(payload)))
	blob = pbBytesField(blob, 3, compressed.Bytes())
	header := pbBytesField(nil, 1, []byte(blobType))
	header = pbVarintField(header, 3, uint64(len(blob)))

	var size [4]byte
	binary.BigEndian.PutUint32(size[:], uint32(len(header)))
	out.Write(size[:])
	out.Write(header)
	out.Write(blob)
}

// writePBF encodes nodes as a dense-node PBF file with granularity 100 and
// date granularity 1000, the Geofabrik defaults.
func writePBF(t *testing.T, nodes []fixtureNode) []byte {
	t.Helper()
	var out bytes.Buffer
	writePBFBlock(t, &out, "OSMHeader",
		pbBytesField(pbBytesField(nil, 4, []byte("OsmSchema-V0.6")), 4, []byte("DenseNodes")))

	table := []string{""}
	index := map[string]uint64{}
	intern := func(value string) uint64 {
		if position, ok := index[value]; ok {
			return position
		}
		index[value] = uint64(len(table))
		table = append(table, value)
		return index[value]
	}

	var ids, lats, lons, keysVals, timestamps []uint64
	var id, lat, lon, timestamp int64
	for _, node := range nodes {
		rawLat := int64(node.lat * 1e7)
		rawLon := int64(node.lon * 1e7)
		ids = append(ids, pbZigzag(node.id-id))
		lats = append(lats, pbZigzag(rawLat-lat))
		lons = append(lons, pbZigzag(rawLon-lon))
		id, lat, lon = node.id, rawLat, rawLon

		if node.timestamp.IsZero() {
			timestamps = append(timestamps, pbZigzag(-timestamp))
		} else {
			raw := node.timestamp.UnixMilli() / 1000
			timestamps = append(timestamps, pbZigzag(raw-timestamp))
			timestamp = raw
		}

		keys := make([]string, 0, len(node.tags))
		for key := range node.tags {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			keysVals = append(keysVals, intern(key), intern(node.tags[key]))
		}
		keysVals = append(keysVals, 0)
	}

	dense := pbPackedField(nil, 1, ids...)
	if len(timestamps) > 0 {
		dense = pbBytesField(dense, 5, pbPackedField(nil, 2, timestamps...))
	}
	dense = pbPackedField(dense, 8, lats...)
	dense = pbPackedField(dense, 9, lons...)
	dense = pbPackedField(dense, 10, keysVals...)

	var stringTable []byte
	for _, value := range table {
		stringTable = pbBytesField(stringTable, 1, []byte(value))
	}
	block := pbBytesField(nil, 1, stringTable)
	block = pbBytesField(block, 2, pbBytesField(nil, 2, dense))
	block = pbVarintField(block, 17, 100)
	block = pbVarintField(block, 18, 1000)
	writePBFBlock(t, &out, "OSMData", block)
	return out.Bytes()
}

func TestDecodePBFBlobIgnoresAnOversizedRawSizeHint(t *testing.T) {
	t.Parallel()

	payload := make([]byte, maxPBFBlobBytes+1)
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	_, err := writer.Write(payload)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	blob := pbVarintField(nil, 2, uint64(1<<30))
	blob = pbBytesField(blob, 3, compressed.Bytes())

	_, err = decodePBFBlob(blob)
	require.ErrorIs(t, err, ErrPBFUnsupported)
}

func TestPBFReader_StreamsDenseNodes(t *testing.T) {
	t.Parallel()

	edited := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	file := writePBF(t, []fixtureNode{
		{id: 10, lat: 56.3269, lon: 44.0059, tags: map[string]string{"name": "Кремль", "tourism": "attraction"}, timestamp: edited},
		{id: 12, lat: 56.3200, lon: 44.0100, tags: map[string]string{"name": "Парк"}},
		{id: 15, lat: 56.3300, lon: 43.9900, tags: nil},
	})

	var nodes []PBFNode
	reader := NewPBFReader(bytes.NewReader(file))
	err := reader.Each(context.Background(), func(node PBFNode) error {
		nodes = append(nodes, node)
		return nil
	})
	require.NoError(t, err)
	require.Len(t, nodes, 3)
	require.EqualValues(t, 3, reader.Nodes)

	require.EqualValues(t, 10, nodes[0].ID)
	require.InDelta(t, 56.3269, nodes[0].Lat, 1e-7)
	require.InDelta(t, 44.0059, nodes[0].Lon, 1e-7)
	require.Equal(t, map[string]string{"name": "Кремль", "tourism": "attraction"}, nodes[0].Tags)
	require.Equal(t, edited, nodes[0].Timestamp)

	require.EqualValues(t, 12, nodes[1].ID)
	require.InDelta(t, 56.32, nodes[1].Lat, 1e-7)
	require.InDelta(t, 44.01, nodes[1].Lon, 1e-7)
	require.Equal(t, map[string]string{"name": "Парк"}, nodes[1].Tags)
	require.True(t, nodes[1].Timestamp.IsZero())

	require.EqualValues(t, 15, nodes[2].ID)
	require.Empty(t, nodes[2].Tags)
}

func TestPBFReader_SkipsWaysAndRelations(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	writePBFBlock(t, &out, "OSMHeader", pbBytesField(nil, 4, []byte("OsmSchema-V0.6")))
	// A group with one way, one relation and no nodes.
	group := pbBytesField(nil, 3, pbVarintField(nil, 1, 7))
	group = pbBytesField(group, 4, pbVarintField(nil, 1, 8))
	writePBFBlock(t, &out, "OSMData", pbBytesField(nil, 2, group))

	reader := NewPBFReader(bytes.NewReader(out.Bytes()))
	require.NoError(t, reader.Each(context.Background(), func(PBFNode) error { return nil }))
	require.EqualValues(t, 1, reader.Ways)
	require.EqualValues(t, 1, reader.Relations)
}

func TestPBFReader_RejectsUnsupportedRequiredFeature(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	writePBFBlock(t, &out, "OSMHeader", pbBytesField(nil, 4, []byte("HistoricalInformation")))

	err := NewPBFReader(bytes.NewReader(out.Bytes())).Each(context.Background(), func(PBFNode) error { return nil })
	require.ErrorIs(t, err, ErrPBFUnsupported)
	require.Contains(t, err.Error(), "HistoricalInformation")
}

func TestPBFReader_RejectsTruncatedFile(t *testing.T) {
	t.Parallel()

	file := writePBF(t, []fixtureNode{{id: 1, lat: 56.3, lon: 44}})
	err := NewPBFReader(bytes.NewReader(file[:len(file)-5])).Each(context.Background(), func(PBFNode) error { return nil })
	require.Error(t, err)
}

func TestPBFReader_StopsOnVisitError(t *testing.T) {
	t.Parallel()

	stop := errors.New("stop")
	file := writePBF(t, []fixtureNode{
		{id: 1, lat: 56.3, lon: 44},
		{id: 2, lat: 56.4, lon: 44.1},
	})
	visited := 0
	err := NewPBFReader(bytes.NewReader(file)).Each(context.Background(), func(PBFNode) error {
		visited++
		return stop
	})
	require.ErrorIs(t, err, stop)
	require.Equal(t, 1, visited)
}

func TestPBFReader_StopsOnCanceledContext(t *testing.T) {
	t.Parallel()

	file := writePBF(t, []fixtureNode{{id: 1, lat: 56.3, lon: 44}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := NewPBFReader(bytes.NewReader(file)).Each(ctx, func(PBFNode) error { return nil })
	require.ErrorIs(t, err, context.Canceled)
}

// TestPBFReader_RealGeofabrikFile parses a real Geofabrik extract. It is
// skipped unless TRIPMATE_PBF_FILE points at a downloaded .osm.pbf, so the
// offline suite stays green.
func TestPBFReader_RealGeofabrikFile(t *testing.T) {
	path := os.Getenv("TRIPMATE_PBF_FILE")
	if path == "" {
		t.Skip("TRIPMATE_PBF_FILE is not set")
	}

	file, err := os.Open(path)
	require.NoError(t, err)
	defer file.Close()

	var nodes, museums int
	reader := NewPBFReader(file)
	err = reader.Each(context.Background(), func(node PBFNode) error {
		nodes++
		if node.Tags["tourism"] == "museum" {
			museums++
		}
		return nil
	})
	require.NoError(t, err)
	require.Positive(t, nodes)
	require.Positive(t, reader.Ways)
	t.Logf("nodes=%d museums=%d ways=%d relations=%d", nodes, museums, reader.Ways, reader.Relations)
}
