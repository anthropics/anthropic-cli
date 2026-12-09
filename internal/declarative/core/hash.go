package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// hashLength is how much of the digest lands in the lockfile. 128 bits is far
// past what change detection needs and keeps the file readable; the actual
// integrity anchor for URL-sourced content is the pinned commit SHA, not this.
const hashLength = 32

// digest fingerprints data for the lockfile. The length prefix is part of
// every recorded hash, so dropping it would make every resource look changed.
func digest(data []byte) string {
	h := sha256.New()
	fmt.Fprintf(h, "%d:", len(data))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))[:hashLength]
}

// canonicalJSON renders a decoded JSON value so that two bodies meaning the
// same thing hash the same. encoding/json already sorts map keys; what this
// adds is one spelling per number, since YAML's int and JSON's float64 would
// otherwise disagree.
func canonicalJSON(v any) ([]byte, error) {
	return json.Marshal(canonicalize(v))
}

func canonicalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = canonicalize(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = canonicalize(val)
		}
		return out
	case json.Number:
		// Straight from a UseNumber decode. Re-render it through the same
		// rules as everything else so a server-side 4.0 and a local 4 agree.
		if i, err := t.Int64(); err == nil {
			return json.Number(strconv.FormatInt(i, 10))
		}
		if f, err := t.Float64(); err == nil {
			return canonicalize(f)
		}
		return t
	case int, int64, uint64:
		return json.Number(fmt.Sprint(t))
	case float64:
		// A YAML `4` decodes to int, a JSON `4` to float64. Render whole
		// floats as integers so the two agree. Everything else goes through
		// the shortest round-trippable form: fixed-point would round 1e-9 to
		// zero and overflow on anything past the int64 range.
		if t == math.Trunc(t) && math.Abs(t) < 1<<53 {
			return json.Number(strconv.FormatInt(int64(t), 10))
		}
		return json.Number(strconv.FormatFloat(t, 'g', -1, 64))
	default:
		return v
	}
}

func hashBody(body map[string]any) (string, error) {
	data, err := canonicalJSON(body)
	if err != nil {
		return "", err
	}
	return digest(data), nil
}
