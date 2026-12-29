package xfercodec

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/fxamacker/cbor/v2"
)

type Message interface {
	CBORType() string
}

type UnknownTypeError struct {
	Type string
}

func (e *UnknownTypeError) Error() string {
	return fmt.Sprintf("unsupported CBOR xfer type %q", e.Type)
}

type EntryDecodeError struct {
	Type string
	Err  error
}

func (e *EntryDecodeError) Error() string {
	return fmt.Sprintf("cannot decode CBOR xfer %q: %v", e.Type, e.Err)
}

func (e *EntryDecodeError) Unwrap() error {
	return e.Err
}

type entry struct {
	_    struct{} `cbor:",toarray"`
	Type string
	Data cbor.RawMessage
}

type Registry struct {
	types map[string]reflect.Type
}

func NewRegistry() *Registry {
	return &Registry{
		types: make(map[string]reflect.Type),
	}
}

func (r *Registry) Register(m Message) {
	if m == nil {
		panic("nil message")
	}
	typ := m.CBORType()
	if r.types == nil {
		r.types = make(map[string]reflect.Type)
	}
	if _, ok := r.types[typ]; ok {
		panic("already registered")
	}
	rt := reflect.TypeOf(m)
	if rt.Kind() != reflect.Pointer {
		panic("must be a pointer")
	}
	r.types[typ] = rt.Elem()
}

func (r *Registry) Encode(msgs []Message) ([]byte, error) {
	batch := make([]entry, 0, len(msgs))
	for _, m := range msgs {
		inner, err := cbor.Marshal(m)
		if err != nil {
			return nil, err
		}
		batch = append(batch, entry{Type: m.CBORType(), Data: inner})
	}
	return cbor.Marshal(batch)
}

// Decode decodes a CBOR transfer batch.
// If the outer batch itself is malformed, Decode returns (nil, err).
// If individual entries are unknown or malformed, Decode skips them, preserves all
// valid entries in order, and returns the partial slice alongside a joined error.
func (r *Registry) Decode(data []byte) ([]Message, error) {
	var arr []entry
	if err := cbor.Unmarshal(data, &arr); err != nil {
		return nil, fmt.Errorf("cannot decode CBOR xfer: %w", err)
	}
	var (
		msgs []Message
		errs []error
	)
	for _, m := range arr {
		rt, ok := r.types[m.Type]
		if !ok {
			errs = append(errs, &UnknownTypeError{Type: m.Type})
			continue
		}
		obj := reflect.New(rt).Interface().(Message)
		if err := cbor.Unmarshal(m.Data, obj); err != nil {
			errs = append(errs, &EntryDecodeError{Type: m.Type, Err: err})
			continue
		}
		msgs = append(msgs, obj)
	}
	return msgs, errors.Join(errs...)
}
