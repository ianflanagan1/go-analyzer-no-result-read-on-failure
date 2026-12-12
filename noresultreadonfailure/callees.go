package noresultreadonfailure

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// callee returns the function or method a call names, if it names one.
func callee(c *ssa.CallCommon) (*types.Func, bool) {
	if c.IsInvoke() {
		return c.Method, true
	}
	fn, ok := c.Value.(*ssa.Function)
	if !ok {
		return nil, false
	}
	obj, ok := fn.Object().(*types.Func)
	if !ok {
		return nil, false
	}
	return obj.Origin(), true
}

// countsAnywhere reports whether c's results follow the io contract, whose
// byte count may be read before the error: a method with one of the io
// signatures on any receiver, since its implementations follow the
// contract, or one of the io package's functions that report a count.
func countsAnywhere(c *ssa.CallCommon) bool {
	fn, ok := callee(c)
	if !ok || fn.Pkg() == nil {
		return false
	}
	if fn.Signature().Recv() != nil {
		return hasIOSignature(fn)
	}
	if fn.Pkg().Path() != "io" {
		return false
	}
	switch fn.Name() {
	case "ReadFull", "ReadAtLeast", "Copy", "CopyN", "CopyBuffer", "WriteString":
		return true
	default:
		return false
	}
}

// meaningfulBesideFalse reports whether c calls a standard-library function
// or method whose last result is a bool that isn't an ok: its docs say the
// other results are meaningful when the bool is false.
func meaningfulBesideFalse(c *ssa.CallCommon) bool {
	fn, ok := callee(c)
	if !ok {
		return false
	}
	switch fn.FullName() {
	case
		// When sep, the prefix or the suffix isn't found, they return s.
		"strings.Cut", "strings.CutLast", "strings.CutPrefix", "strings.CutSuffix",
		"bytes.Cut", "bytes.CutLast", "bytes.CutPrefix", "bytes.CutSuffix",
		// loaded is false when the value given was stored, and actual is it.
		"(*sync.Map).LoadOrStore",
		// The bool says whether the value, the nearest one, is exact.
		"go/constant.Float32Val", "go/constant.Float64Val",
		"(*math/big.Rat).Float32", "(*math/big.Rat).Float64",
		// The bool says whether the digit count gives the decimal exactly.
		"(*math/big.Rat).FloatPrec",
		// The bool says whether the prefix is the whole match.
		"(*regexp.Regexp).LiteralPrefix", "(*regexp/syntax.Prog).Prefix",
		// n is the size p needs, returned when p is too small.
		"runtime.BlockProfile", "runtime.GoroutineProfile", "runtime.MemProfile",
		"runtime.MutexProfile", "runtime.ThreadCreateProfile",
		// more says whether a later call returns a frame, not this one.
		"(*runtime.Frames).Next",
		// The index is where the target would be inserted when not found.
		"slices.BinarySearch", "slices.BinarySearchFunc", "sort.Find",
		// The bool is indirect or wrongType, which describe the other results.
		"go/types.LookupFieldOrMethod", "go/types.MissingMethod",
		// chosen is the case that ran, whether or not its receive got a value.
		"reflect.Select":
		return true
	default:
		return false
	}
}

func hasIOSignature(fn *types.Func) bool {
	bytes := types.NewSlice(types.Typ[types.Byte])
	switch fn.Name() {
	case "Read", "Write":
		return hasCountSignature(fn.Signature(), bytes)
	case "ReadAt", "WriteAt":
		return hasCountSignature(fn.Signature(), bytes, types.Typ[types.Int64])
	case "WriteString":
		return hasCountSignature(fn.Signature(), types.Typ[types.String])
	default:
		return false
	}
}

// hasCountSignature reports whether sig takes params and returns
// (int, error).
func hasCountSignature(sig *types.Signature, params ...types.Type) bool {
	if sig.Variadic() || sig.Params().Len() != len(params) || sig.Results().Len() != 2 {
		return false
	}
	for i, p := range params {
		if !types.Identical(sig.Params().At(i).Type(), p) {
			return false
		}
	}
	return types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) &&
		types.Identical(sig.Results().At(1).Type(), errorType())
}

func errorType() types.Type {
	return types.Universe.Lookup("error").Type()
}

// neverReturns reports whether b calls a function that never returns, so
// that its successors are never reached through it: os.Exit,
// runtime.Goexit, log's Fatal and Panic functions and methods, and
// testing's Fatal, FailNow and Skip methods, which end the test.
func neverReturns(b *ssa.BasicBlock) bool {
	for _, instr := range b.Instrs {
		call, ok := instr.(*ssa.Call)
		if !ok {
			continue
		}
		if fn, ok := callee(&call.Call); ok && isNoReturn(fn) {
			return true
		}
	}
	return false
}

func isNoReturn(fn *types.Func) bool {
	if fn.Pkg() == nil {
		return false
	}
	isMethod := fn.Signature().Recv() != nil
	switch fn.Pkg().Path() {
	case "os":
		return !isMethod && fn.Name() == "Exit"
	case "runtime":
		return !isMethod && fn.Name() == "Goexit"
	case "log":
		switch fn.Name() {
		case "Fatal", "Fatalf", "Fatalln", "Panic", "Panicf", "Panicln":
			return true
		default:
			return false
		}
	case "testing":
		switch fn.Name() {
		case "Fatal", "Fatalf", "FailNow", "Skip", "Skipf", "SkipNow":
			return isMethod
		default:
			return false
		}
	default:
		return false
	}
}
