// Package noresultreadonfailure reports code that reads a result of a call
// on a path where the call may have failed: where its error may be non-nil,
// or its ok may be false.
//
// The failing operations are a call whose last result is an error or a
// bool, which is its ok, and the comma-ok forms of a map lookup, a type
// assertion and a channel receive. Their other results are guarded: each
// read of one must sit where the failure is known not to have happened,
// that is where every path from the operation to the read crosses the
// success edge of a branch on its error or ok: the true edge of
// err == nil or ok, the false edge of err != nil or !ok. Short-circuit
// conditions and switch cases on the error are branches too. A branch that
// ends in a return, a panic or a call that never returns, such as t.Fatal,
// log.Fatal or os.Exit, leaves the paths after it on success.
//
// A read is any use of the value: passing it, selecting a field or method
// on it, returning it beside the error, storing it anywhere but a local
// variable, or calling a closure that reads it. A result held in a local
// variable is read wherever that variable is read before it is assigned
// again. A result assigned to _ is never read. A call whose error is itself
// dropped, as in v, _ := f(), is left to errcheck. A return of the whole
// call, return f(), forwards its results beside its error or ok, and is
// reported like return v, err.
//
// A last result of the built-in bool is always an ok. Project code whose
// last bool isn't one, such as whether a call changed anything, declares a
// named bool type for it (type Changed bool), which isn't treated as an ok.
// The standard library's functions and methods whose docs say their other
// results are meaningful when the bool is false are exempt: strings' and
// bytes' Cut, CutLast, CutPrefix and CutSuffix, (*sync.Map).LoadOrStore,
// go/constant's Float32Val and Float64Val, (*big.Rat)'s Float32, Float64
// and FloatPrec, (*regexp.Regexp).LiteralPrefix, (*syntax.Prog).Prefix,
// runtime's BlockProfile, GoroutineProfile, MemProfile, MutexProfile and
// ThreadCreateProfile, (*runtime.Frames).Next, slices.BinarySearch,
// slices.BinarySearchFunc, sort.Find, go/types' LookupFieldOrMethod and
// MissingMethod, and reflect.Select.
//
// The byte count of the io contract may be read anywhere, since the io
// docs say to handle it before the error: the results of a method, on any
// receiver, with one of the signatures Read([]byte) (int, error),
// ReadAt([]byte, int64) (int, error), Write([]byte) (int, error),
// WriteString(string) (int, error) and WriteAt([]byte, int64) (int, error),
// and of the functions io.ReadFull, io.ReadAtLeast, io.Copy, io.CopyN,
// io.CopyBuffer and io.WriteString.
//
// It reports in test files and generic code too, in every package it is
// run on except the standard library's, whose code is the language's own
// implementation.
package noresultreadonfailure

import (
	"flag"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
)

// NewAnalyzer returns the analyzer.
func NewAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "noresultreadonfailure",
		Doc:              "reports code that reads a call's other results where its error may be non-nil or its ok false, outside the standard library",
		Requires:         []*analysis.Analyzer{buildssa.Analyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("noresultreadonfailure", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			if isStandard(pass) {
				return nil, nil
			}
			built, ok := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA)
			if !ok {
				return nil, nil
			}
			for _, d := range diagnostics(built.SrcFuncs, indexSource(pass.Files)) {
				pass.Report(d)
			}
			return nil, nil
		},
	}
}

// isStandard reports whether the package being analyzed is the standard
// library's, or one of its tests: one in no module with a path, whose
// import path's first element has no dot, once the .test that names a
// generated test main is set aside. A driver gives a standard-library
// package no module, or one with no path: analysistest gives every package
// a module with no path, so a test for nil alone would analyze the
// standard library. A package in a module, even one whose path has no dot,
// is analyzed, and so is one in no module whose path has a dot.
func isStandard(pass *analysis.Pass) bool {
	first, _, _ := strings.Cut(strings.TrimSuffix(pass.Pkg.Path(), ".test"), "/")
	inModule := pass.Module != nil && pass.Module.Path != ""
	return !inModule && !strings.Contains(first, ".")
}
