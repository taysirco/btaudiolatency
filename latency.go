// Package btaudiolatency models Bluetooth audio latency and codec behaviour.
//
// Bluetooth audio is not a raw stream: the source encodes it, transmits over the
// 2.4 GHz band, and the receiver buffers and decodes before playback. Each stage
// adds delay. For music a constant delay is invisible; for video it becomes
// visible lip-sync error once it passes roughly 80-100 ms.
//
// Reference codec and Bluetooth-version data used to validate this package are
// published at https://cairovolt.com/en/soundcore/speakers
package btaudiolatency

// Codec identifies a Bluetooth audio codec.
type Codec int

const (
	// SBC is the mandatory baseline every A2DP device supports.
	SBC Codec = iota
	// AAC is common on Apple devices.
	AAC
	// AptX trades bandwidth for lower latency than SBC.
	AptX
	// AptXLowLatency targets sub-40ms for video use.
	AptXLowLatency
	// LC3 is the LE Audio codec introduced with Bluetooth 5.2.
	LC3
)

func (c Codec) String() string {
	switch c {
	case SBC:
		return "SBC"
	case AAC:
		return "AAC"
	case AptX:
		return "aptX"
	case AptXLowLatency:
		return "aptX Low Latency"
	case LC3:
		return "LC3"
	default:
		return "unknown"
	}
}

// TypicalLatencyMs returns a representative end-to-end codec latency in
// milliseconds, excluding receiver buffering.
func (c Codec) TypicalLatencyMs() int {
	switch c {
	case SBC:
		return 200
	case AAC:
		return 150
	case AptX:
		return 130
	case AptXLowLatency:
		return 40
	case LC3:
		return 30
	default:
		return 200
	}
}

// LipSyncThresholdMs is the delay above which most viewers notice that audio
// trails the picture.
const LipSyncThresholdMs = 100

// Link describes a source-to-receiver Bluetooth audio link.
type Link struct {
	// SourceCodecs are the codecs the phone or computer can encode.
	SourceCodecs []Codec
	// SinkCodecs are the codecs the speaker or earbuds can decode.
	SinkCodecs []Codec
	// BufferMs is extra receiver buffering, larger in congested RF environments.
	BufferMs int
}

// NegotiatedCodec returns the best codec both ends support. When no better
// shared codec exists the link silently falls back to SBC — which is why a
// speaker advertising aptX still sounds laggy with a phone that lacks it.
func (l Link) NegotiatedCodec() Codec {
	best := SBC
	for _, s := range l.SourceCodecs {
		for _, k := range l.SinkCodecs {
			if s == k && s.TypicalLatencyMs() < best.TypicalLatencyMs() {
				best = s
			}
		}
	}
	return best
}

// TotalLatencyMs is the codec latency plus receiver buffering.
func (l Link) TotalLatencyMs() int {
	return l.NegotiatedCodec().TypicalLatencyMs() + l.BufferMs
}

// LipSyncNoticeable reports whether the total delay is likely visible as
// out-of-sync video.
func (l Link) LipSyncNoticeable() bool { return l.TotalLatencyMs() > LipSyncThresholdMs }

// SuitableForVideo is the inverse of LipSyncNoticeable, expressed positively.
func (l Link) SuitableForVideo() bool { return !l.LipSyncNoticeable() }
