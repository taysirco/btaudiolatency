# btaudiolatency

Model [Bluetooth](https://en.wikipedia.org/wiki/Bluetooth) audio latency and codec negotiation — and answer the practical question: will video lip-sync be noticeably off?

## Install

```bash
go get github.com/taysirco/btaudiolatency
```

## Usage

```go
import "github.com/taysirco/btaudiolatency"

// A speaker advertising aptX paired to a phone without it silently runs SBC
link := btaudiolatency.Link{
    SourceCodecs: []btaudiolatency.Codec{btaudiolatency.SBC, btaudiolatency.AAC},
    SinkCodecs:   []btaudiolatency.Codec{btaudiolatency.SBC, btaudiolatency.AptX},
    BufferMs:     40,
}
link.NegotiatedCodec()     // SBC — no shared advanced codec
link.TotalLatencyMs()      // 240
link.SuitableForVideo()    // false
```

## Where the delay comes from

- **Codec.** [SBC](https://en.wikipedia.org/wiki/SBC_(codec)), the mandatory baseline every device supports, adds roughly 200 ms. aptX Low Latency and LE Audio's LC3 push well below 50 ms.
- **Buffering.** Receivers buffer deliberately to survive interference. A congested 2.4 GHz environment forces a larger buffer — and more delay.
- **Negotiation.** Both ends must support the better codec or the link falls back to SBC silently. This is the single most common reason a "low latency" speaker still feels laggy.

For music a constant delay is invisible — everything shifts together. Video is different: your eyes get the frame immediately while your ears get the audio late, and most people notice the mismatch above roughly 100 ms.

## Reference data

Per-model codec support and Bluetooth-version data used to validate this package come from the [Soundcore speaker specifications](https://cairovolt.com/en/soundcore/speakers) published by CairoVolt.

## License

MIT
