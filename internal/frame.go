package internal

import (
	"encoding/base64"
	"fmt"
	"image/color"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unsafe"

	"github.com/muesli/termenv"
)

type Frame struct {
	width  int
	height int
	data   [][3]uint8
}

func (f *Frame) SendFrame(url string) error {
	byteSlice := unsafe.Slice((*byte)(unsafe.Pointer(&f.data[0][0])), len(f.data)*3)

	b64String := base64.StdEncoding.EncodeToString(byteSlice)

	jsonVal := fmt.Sprintf("{\"stack\":false,\"draw\":[[\"bitmap\",0,0,32,8,\"%s\"]]}", b64String)

	_, err := http.Post(url, "application/json", strings.NewReader(jsonVal))
	if err != nil {
		return err
	}

	return nil
}

func (f *Frame) ReceiveFrame(url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	for index, v := range strings.Split(strings.Trim(string(body), "[]"), ",") {
		num, err := strconv.ParseUint(v, 10, 24)
		if err != nil {
			return err
		}

		f.data[index] = [3]uint8{uint8((num & 0xFF0000) >> 16), uint8((num & 0x00FF00) >> 8), uint8((num & 0x0000FF) >> 0)}
	}

	return nil
}

func (f *Frame) View() string {
	var s strings.Builder

	for i := 0; i < f.height; i++ {
		for j := 0; j < f.width; j++ {
			s.WriteString(termenv.
				String("██").
				Foreground(termenv.ColorProfile().FromColor(color.RGBA{f.data[i*f.width+j][0], f.data[i*f.width+j][1], f.data[i*f.width+j][2], 255})).
				String(),
			)
		}
		s.WriteRune('\n')
	}

	return s.String()
}
