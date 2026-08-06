package btaudiolatency

import "testing"

func TestFallsBackToSBCWithoutSharedCodec(t *testing.T) {
	l := Link{SourceCodecs: []Codec{SBC, AAC}, SinkCodecs: []Codec{SBC, AptX}}
	if got := l.NegotiatedCodec(); got != SBC {
		t.Errorf("no shared advanced codec: got %v, want SBC", got)
	}
}

func TestPicksBestSharedCodec(t *testing.T) {
	l := Link{SourceCodecs: []Codec{SBC, AptX, LC3}, SinkCodecs: []Codec{SBC, LC3}}
	if got := l.NegotiatedCodec(); got != LC3 {
		t.Errorf("shared LC3: got %v, want LC3", got)
	}
}

func TestSBCIsUnsuitableForVideo(t *testing.T) {
	sbc := Link{SourceCodecs: []Codec{SBC}, SinkCodecs: []Codec{SBC}, BufferMs: 40}
	if sbc.SuitableForVideo() {
		t.Errorf("SBC at %dms should not be video-suitable", sbc.TotalLatencyMs())
	}
	low := Link{SourceCodecs: []Codec{LC3}, SinkCodecs: []Codec{LC3}, BufferMs: 20}
	if !low.SuitableForVideo() {
		t.Errorf("LC3 at %dms should be video-suitable", low.TotalLatencyMs())
	}
}

func TestBufferingPushesLinkOverThreshold(t *testing.T) {
	clean := Link{SourceCodecs: []Codec{AptXLowLatency}, SinkCodecs: []Codec{AptXLowLatency}, BufferMs: 20}
	noisy := Link{SourceCodecs: []Codec{AptXLowLatency}, SinkCodecs: []Codec{AptXLowLatency}, BufferMs: 120}
	if !clean.SuitableForVideo() {
		t.Error("low-latency codec in a clean RF environment should be fine")
	}
	if noisy.SuitableForVideo() {
		t.Error("heavy buffering should push the same codec past the threshold")
	}
}
