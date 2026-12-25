package apirt

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
)

// Request represents an incoming RPC request being handled by the server
type Request struct {
	req  *http.Request
	body *bodyReader

	maxBodyLen int64

	w http.ResponseWriter

	validate func(input any) error
}

func wrapRequest(w http.ResponseWriter, req *http.Request, validate func(input any) error, maxBodyLen int64) *Request {
	return &Request{
		req:  req,
		body: newBodyReader(req.Body),

		maxBodyLen: maxBodyLen,

		w:        w,
		validate: validate,
	}
}

func (req *Request) Close() error {
	return req.req.Body.Close()
}

func (req *Request) Header() http.Header {
	return req.req.Header
}

func (req *Request) UnmarshalBody(v any, ser *Serializer) (err error) {
	var bodyBytes []byte
	bodyBytes, err = io.ReadAll(http.MaxBytesReader(req.w, req.body, req.maxBodyLen))
	if err != nil {
		return
	}

	// unserialize body
	if ser == nil {
		return errors.New("nil serializer")
	}

	err = ser.Unmarshal(bodyBytes, v)
	if err != nil {
		return
	}

	// validate input
	err = req.validate(v)
	if err != nil {
		return
	}

	return
}

// ReadMessage reads a single message and returns it.
// Keep-alive messages are returned as msg=nil, err=nil
func (req *Request) ReadMessage() (msg []byte, keepAlive bool, err error) {
	var m message
	err = req.unmarshalStreamingMessage(&m)
	if err != nil {
		return
	}

	switch m.Type {
	case dataMessage:
		msg = m.Payload
	case eofMessage:
		err = io.EOF
	case keepAliveMessage:
		keepAlive = true
	}

	return
}

// unmarshalStreamingMessage reads a single message and decodes it
// returns io.EOF if the end of stream message was sent
func (req *Request) unmarshalStreamingMessage(v *message) error {
	// read message length
	msgLen, err := binary.ReadUvarint(req.body)
	if err != nil {
		return err
	}

	// read message
	if msgLen > uint64(req.maxBodyLen) {
		return &http.MaxBytesError{Limit: req.maxBodyLen}
	}

	msg := make([]byte, msgLen)
	_, err = io.ReadFull(req.body, msg)
	if err != nil {
		return err
	}

	// decode the message
	if err = v.Decode(msg); err != nil {
		return err
	}

	// validate input
	err = req.validate(v)
	if err != nil {
		return err
	}

	return nil
}

type bodyReader struct {
	r   io.ReadCloser
	buf *bufio.Reader
}

func newBodyReader(r io.ReadCloser) *bodyReader {
	return &bodyReader{
		r:   r,
		buf: bufio.NewReader(r),
	}
}

func (r *bodyReader) Read(p []byte) (n int, err error) {
	return r.buf.Read(p)
}

func (r *bodyReader) ReadByte() (byte, error) {
	return r.buf.ReadByte()
}

func (r *bodyReader) Close() error {
	return r.r.Close()
}
