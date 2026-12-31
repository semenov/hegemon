package main

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
)

// ONNX Runtime's C interface, the few calls we need, without cgo: so this program is built for all four systems on one Mac.
// The numbers are places in `struct OrtApi` (onnxruntime_c_api.h). They never move: new functions are only added at the end.
const (
	ortAPI = 23 // of 1.23, the library that lies beside; a later one gives it too

	fnGetErrorMessage          = 2
	fnCreateEnv                = 3
	fnCreateSession            = 7
	fnRun                      = 9
	fnCreateSessionOptions     = 10
	fnSetGraphOptimization     = 23
	fnSetIntraOpNumThreads     = 24
	fnSetInterOpNumThreads     = 25
	fnCreateTensorWithData     = 49
	fnGetTensorMutableData     = 51
	fnGetDimensionsCount       = 61
	fnGetDimensions            = 62
	fnGetTensorTypeAndShape    = 65
	fnCreateCPUMemoryInfo      = 69
	fnReleaseStatus            = 93
	fnReleaseValue             = 96
	fnReleaseTensorTypeAndInfo = 99
	fnAddSessionConfigEntry    = 130
)

const (
	typeFloat = 1
	typeInt32 = 6
	typeInt64 = 7
)

type ort struct {
	fn        *[fnAddSessionConfigEntry + 1]uintptr
	env, info uintptr
	opts      uintptr
}

func cstr(s string) *byte { b := append([]byte(s), 0); return &b[0] }

func openORT(lib string, threads int) (*ort, error) {
	h, err := purego.Dlopen(lib, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	base, err := purego.Dlsym(h, "OrtGetApiBase")
	if err != nil {
		return nil, err
	}
	b, _, _ := purego.SyscallN(base)
	if b == 0 {
		return nil, errors.New("the library gives nothing")
	}
	getAPI := **(**uintptr)(unsafe.Pointer(&b))
	a, _, _ := purego.SyscallN(getAPI, ortAPI)
	if a == 0 {
		return nil, errors.New("the library is too old")
	}
	o := &ort{}
	o.fn = *(**[fnAddSessionConfigEntry + 1]uintptr)(unsafe.Pointer(&a))
	name := cstr("hear")
	if err := o.call(fnCreateEnv, 3 /* errors only */, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&o.env))); err != nil {
		return nil, err
	}
	if err := o.call(fnCreateCPUMemoryInfo, 0, 0, uintptr(unsafe.Pointer(&o.info))); err != nil {
		return nil, err
	}
	if err := o.call(fnCreateSessionOptions, uintptr(unsafe.Pointer(&o.opts))); err != nil {
		return nil, err
	}
	// Its threads mustn't spin while they wait: between two steps there's half a second of nothing.
	k, v := cstr("session.intra_op.allow_spinning"), cstr("0")
	return o, errors.Join(
		o.call(fnSetIntraOpNumThreads, o.opts, uintptr(threads)),
		o.call(fnSetInterOpNumThreads, o.opts, 1),
		o.call(fnSetGraphOptimization, o.opts, 99),
		o.call(fnAddSessionConfigEntry, o.opts, uintptr(unsafe.Pointer(k)), uintptr(unsafe.Pointer(v))),
	)
}

// call: every function used here answers with a status, 0 when all is well. What the arguments point to has to be on the heap, not on a stack
// that grows and moves meanwhile: the line below sees to that.
//
//go:uintptrescapes
func (o *ort) call(fn int, args ...uintptr) error {
	st, _, _ := purego.SyscallN(o.fn[fn], args...)
	if st == 0 {
		return nil
	}
	m, _, _ := purego.SyscallN(o.fn[fnGetErrorMessage], st)
	var s []byte
	for p := *(*unsafe.Pointer)(unsafe.Pointer(&m)); p != nil && len(s) < 500; p = unsafe.Add(p, 1) {
		c := *(*byte)(p)
		if c == 0 {
			break
		}
		s = append(s, c)
	}
	purego.SyscallN(o.fn[fnReleaseStatus], st)
	return errors.New(string(s))
}

type tensor struct {
	shape []int64
	f     []float32
	i     []int64 // instead of f
	n     []int32 // or this, only to give
}

func zeros(shape ...int64) tensor {
	n := int64(1)
	for _, d := range shape {
		n *= d
	}
	return tensor{shape: shape, f: make([]float32, n)}
}

func ints(v ...int64) tensor { return tensor{shape: []int64{int64(len(v))}, i: v} }

type session struct {
	o       *ort
	h       uintptr
	in, out []*byte
}

func (o *ort) open(path string, in, out []string) (*session, error) {
	s := &session{o: o}
	p := cstr(path)
	if err := o.call(fnCreateSession, o.env, uintptr(unsafe.Pointer(p)), o.opts, uintptr(unsafe.Pointer(&s.h))); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, n := range in {
		s.in = append(s.in, cstr(n))
	}
	for _, n := range out {
		s.out = append(s.out, cstr(n))
	}
	return s, nil
}

// run copies the outputs into Go's memory and lets the library's go.
func (s *session) run(in ...tensor) ([]tensor, error) {
	if len(in) != len(s.in) {
		return nil, fmt.Errorf("%d inputs, not %d", len(in), len(s.in))
	}
	var pin runtime.Pinner
	defer pin.Unpin()
	inNames, outNames := make([]uintptr, len(s.in)), make([]uintptr, len(s.out))
	for i, n := range s.in {
		pin.Pin(n)
		inNames[i] = uintptr(unsafe.Pointer(n))
	}
	for i, n := range s.out {
		pin.Pin(n)
		outNames[i] = uintptr(unsafe.Pointer(n))
	}
	ins, outs := make([]uintptr, len(in)), make([]uintptr, len(s.out))
	defer func() {
		for _, v := range append(ins, outs...) {
			if v != 0 {
				purego.SyscallN(s.o.fn[fnReleaseValue], v)
			}
		}
	}()
	for i, t := range in {
		var data unsafe.Pointer
		var size, kind uintptr
		if t.i != nil {
			data, size, kind = unsafe.Pointer(&t.i[0]), uintptr(len(t.i)*8), typeInt64
		} else if t.n != nil {
			data, size, kind = unsafe.Pointer(&t.n[0]), uintptr(len(t.n)*4), typeInt32
		} else {
			data, size, kind = unsafe.Pointer(&t.f[0]), uintptr(len(t.f)*4), typeFloat
		}
		pin.Pin(data)
		pin.Pin(&t.shape[0])
		if err := s.o.call(fnCreateTensorWithData, s.o.info, uintptr(data), size, uintptr(unsafe.Pointer(&t.shape[0])), uintptr(len(t.shape)), kind,
			uintptr(unsafe.Pointer(&ins[i]))); err != nil {
			return nil, err
		}
	}
	if err := s.o.call(fnRun, s.h, 0, uintptr(unsafe.Pointer(&inNames[0])), uintptr(unsafe.Pointer(&ins[0])), uintptr(len(ins)),
		uintptr(unsafe.Pointer(&outNames[0])), uintptr(len(outs)), uintptr(unsafe.Pointer(&outs[0]))); err != nil {
		return nil, err
	}
	res := make([]tensor, len(outs))
	for i, v := range outs {
		t, err := s.o.read(v)
		if err != nil {
			return nil, err
		}
		res[i] = t
	}
	return res, nil
}

func (o *ort) read(v uintptr) (t tensor, err error) {
	var info, n, data uintptr
	if err := o.call(fnGetTensorTypeAndShape, v, uintptr(unsafe.Pointer(&info))); err != nil {
		return t, err
	}
	defer purego.SyscallN(o.fn[fnReleaseTensorTypeAndInfo], info)
	if err := o.call(fnGetDimensionsCount, info, uintptr(unsafe.Pointer(&n))); err != nil {
		return t, err
	}
	t.shape = make([]int64, max(n, 1))
	if err := o.call(fnGetDimensions, info, uintptr(unsafe.Pointer(&t.shape[0])), n); err != nil {
		return t, err
	}
	if err := o.call(fnGetTensorMutableData, v, uintptr(unsafe.Pointer(&data))); err != nil {
		return t, err
	}
	size := int64(1)
	for _, d := range t.shape[:n] {
		size *= d
	}
	p := *(*unsafe.Pointer)(unsafe.Pointer(&data))
	if n == 1 { // only the lengths and the places are so, all int64
		t.i = append([]int64(nil), unsafe.Slice((*int64)(p), size)...)
	} else {
		t.f = append([]float32(nil), unsafe.Slice((*float32)(p), size)...)
	}
	return t, nil
}
