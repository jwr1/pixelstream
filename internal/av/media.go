package av

import (
	"errors"
	"fmt"
	"image"
	"time"

	"github.com/asticode/go-astiav"
)

type stream struct {
	inputStream *astiav.Stream
	codecCtx    *astiav.CodecContext
}

type Media struct {
	formatCtx   *astiav.FormatContext
	videoStream stream
	swsCtx      *astiav.SoftwareScaleContext
	packet      *astiav.Packet
	srcFrame    *astiav.Frame
	outFrame    *astiav.Frame
	image       *image.RGBA

	duration time.Duration
	elapsed  time.Duration
	eof      bool
}

// Open a the media file at the specified input for decoding.
// A scaler is created with targetWidth & targetHeight to set the resolution of returned frames.
func Open(input string, targetWidth int, targetHeight int) (*Media, error) {
	var m Media

	astiav.SetLogLevel(astiav.LogLevelQuiet)

	m.formatCtx = astiav.AllocFormatContext()

	if err := m.formatCtx.OpenInput(input, nil, nil); err != nil {
		m.Close()
		return nil, fmt.Errorf("opening input failed: %w", err)
	}

	if err := m.formatCtx.FindStreamInfo(nil); err != nil {
		m.Close()
		return nil, fmt.Errorf("finding stream info failed: %w", err)
	}

	// Find video stream
	for _, stream := range m.formatCtx.Streams() {
		if stream.CodecParameters().MediaType() == astiav.MediaTypeVideo {
			m.videoStream.inputStream = stream
			break
		}
	}
	if m.videoStream.inputStream == nil {
		m.Close()
		return nil, fmt.Errorf("no video stream found")
	}

	// Find decoder
	var codec *astiav.Codec
	if codec = astiav.FindDecoder(m.videoStream.inputStream.CodecParameters().CodecID()); codec == nil {
		m.Close()
		return nil, errors.New("codec not found")
	}

	// Alloc codec context
	m.videoStream.codecCtx = astiav.AllocCodecContext(codec)

	// Update codec context
	if err := m.videoStream.inputStream.CodecParameters().ToCodecContext(m.videoStream.codecCtx); err != nil {
		m.Close()
		return nil, fmt.Errorf("updating codec context failed: %w", err)
	}

	// Open codec context
	if err := m.videoStream.codecCtx.Open(codec, nil); err != nil {
		m.Close()
		return nil, fmt.Errorf("opening codec context failed: %w", err)
	}

	// Create software scale context
	var err error
	if m.swsCtx, err = astiav.CreateSoftwareScaleContext(
		m.videoStream.codecCtx.Width(),
		m.videoStream.codecCtx.Height(),
		m.videoStream.codecCtx.PixelFormat(),
		targetWidth,
		targetHeight,
		astiav.PixelFormatRgba,
		astiav.NewSoftwareScaleContextFlags(astiav.SoftwareScaleContextFlagBilinear),
	); err != nil {
		m.Close()
		return nil, fmt.Errorf("creating software scale context failed: %w", err)
	}

	m.packet = astiav.AllocPacket()
	m.srcFrame = astiav.AllocFrame()
	m.outFrame = astiav.AllocFrame()

	m.image = &image.RGBA{}

	m.duration = time.Duration(((float64(m.formatCtx.Duration()) / float64(astiav.TimeBase)) * float64(time.Second)))

	return &m, nil
}

// Closes the file and frees the Media's resources.
// Do not use Media again after calling this.
func (m *Media) Close() {
	if m.outFrame != nil {
		m.outFrame.Free()
	}

	if m.srcFrame != nil {
		m.srcFrame.Free()
	}

	if m.packet != nil {
		m.packet.Free()
	}

	if m.videoStream.codecCtx != nil {
		m.videoStream.codecCtx.Free()
	}

	if m.formatCtx != nil {
		m.formatCtx.CloseInput()
		m.formatCtx.Free()
	}
}

// Read the next frame from Media.
func (m *Media) DecodeFrame() error {
	// Read next packet
	m.eof = false
	if err := m.formatCtx.ReadFrame(m.packet); err != nil {
		if errors.Is(err, astiav.ErrEof) {
			m.eof = true
			return nil
		}
		return fmt.Errorf("reading frame failed: %w", err)
	}

	// Check that the packet belongs to the video stream
	if m.packet.StreamIndex() != m.videoStream.inputStream.Index() {
		return nil
	}

	// Send compressed packet data to decoder
	if err := m.videoStream.codecCtx.SendPacket(m.packet); err != nil {
		return fmt.Errorf("sending packet failed: %w", err)
	}

	// Receive uncompressed frame data
	if err := m.videoStream.codecCtx.ReceiveFrame(m.srcFrame); err != nil {
		if errors.Is(err, astiav.ErrEof) || errors.Is(err, astiav.ErrEagain) {
			return nil
		}
		return fmt.Errorf("receiving frame failed: %w", err)
	}

	m.elapsed = avToDuration(m.srcFrame.Pts(), m.videoStream.inputStream.TimeBase())

	return nil
}

// Scale the current frame down to target size and output to image.
// Should be called after DecodeFrame().
// The same image pointer is used between reads, so make sure to fully consume the returned image before calling again.
func (m *Media) ScaleAndOutputImage() (*image.RGBA, error) {
	// Scale frame to target size
	if err := m.swsCtx.ScaleFrame(m.srcFrame, m.outFrame); err != nil {
		return nil, fmt.Errorf("scaling frame failed: %w", err)
	}

	// Copy frame data to image
	if err := m.outFrame.Data().ToImage(m.image); err != nil {
		return nil, fmt.Errorf("copying frame data to the image failed: %w", err)
	}

	return m.image, nil
}

func (m *Media) Seek(newTime time.Duration) error {
	showpanic := m.eof
	if err := m.formatCtx.SeekFrame(m.videoStream.inputStream.Index(), avFromDuration(newTime, m.videoStream.inputStream.TimeBase()), astiav.NewSeekFlags(astiav.SeekFlagBackward)); err != nil {
		return fmt.Errorf("seeking frame failed: %w", err)
	}

	if showpanic {
		panic("end of file")
		data := ""
		for i := 1; i < 1000; i++ {
			data += fmt.Sprintln(i, m.eof, m.elapsed)
		}
	}

	// If seeking backwards, consume frames till the decoder has finally moved to slightly before the target time.
	if newTime < m.elapsed {
		for i := 0; m.elapsed > newTime; i++ {
			if err := m.DecodeFrame(); err != nil {
				return fmt.Errorf("seeking frame failed (consume frame): %w", err)
			}
		}
	}

	// Consume frames till the decoder has caught up with the target time.
	for i := 0; m.elapsed < newTime; i++ {
		if err := m.DecodeFrame(); err != nil {
			return fmt.Errorf("seeking frame failed (consume frame): %w", err)
		}
	}

	return nil
}

// The total time the Media can run.
func (m *Media) Duration() time.Duration {
	return m.duration
}

// The total time the Media can run.
func (m *Media) Elapsed() time.Duration {
	return m.elapsed
}

// Whether or not the video has finished
func (m *Media) IsEOF() bool {
	return m.eof
}
