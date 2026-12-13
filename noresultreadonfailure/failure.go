package noresultreadonfailure

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ssa"
)

// failure is an operation that may fail, with the paths on which it may
// have: the blocks reached from it without crossing a success edge.
type failure struct {
	Block      *ssa.BasicBlock
	Index      int
	IsError    bool
	Described  string
	StatusName string
	// Returned is whether the operation is the whole of a return
	// statement's results, as in return f().
	Returned bool
	Success  map[edge]bool
	Reached  map[*ssa.BasicBlock]bool
}

// edge is the edge from a block to its successor at Index.
type edge struct {
	From  *ssa.BasicBlock
	Index int
}

// diagnostics returns a report for each read of a guarded result where its
// operation may have failed, one for each position and message.
func diagnostics(fns []*ssa.Function, src source) []analysis.Diagnostic {
	var out []analysis.Diagnostic
	for _, fn := range fns {
		out = append(out, diagnosticsIn(fn, src)...)
	}
	return withoutRepeats(out)
}

// diagnosticsIn returns the reports for the guarded results of every
// operation in fn that may fail, repeats included.
func diagnosticsIn(fn *ssa.Function, src source) []analysis.Diagnostic {
	var out []analysis.Diagnostic
	for _, b := range fn.Blocks {
		for i, instr := range b.Instrs {
			out = append(out, diagnosticsAt(instr, i, src)...)
		}
	}
	return out
}

// withoutRepeats returns the first of the reports at each position with each
// message, in order.
func withoutRepeats(reports []analysis.Diagnostic) []analysis.Diagnostic {
	var out []analysis.Diagnostic
	seen := map[string]bool{}
	for _, d := range reports {
		key := fmt.Sprint(d.Pos, d.Message)
		if !seen[key] {
			seen[key] = true
			out = append(out, d)
		}
	}
	return out
}

// diagnosticsAt returns the reports for the guarded results of the
// operation instr, at index i in its block, if it is one that may fail.
func diagnosticsAt(instr ssa.Instruction, i int, src source) []analysis.Diagnostic {
	isError, ok := failingStatus(instr)
	if !ok {
		return nil
	}
	value, ok := instr.(ssa.Value)
	if !ok {
		return nil
	}
	tuple, ok := value.Type().(*types.Tuple)
	if !ok {
		return nil
	}
	results := extracts(value, tuple.Len())
	last := tuple.Len() - 1
	lhs := src.Assigned[instr.Pos()]
	status := results[last]
	if status == nil || isBlank(lhs, last) {
		return nil
	}
	f := newFailure(instr, i, isError, describedAt(src, instr.Pos()), statusName(lhs, last, isError), src.Returned[instr.Pos()], status)
	var out []analysis.Diagnostic
	for index, result := range results[:last] {
		if result != nil {
			out = append(out, f.valueReads(result, resultName(lhs, index, f.Described), map[*ssa.Phi]bool{})...)
		}
	}
	return out
}

// failingStatus reports whether instr is an operation that may fail, and
// whether its status, its last result, is an error rather than an ok.
func failingStatus(instr ssa.Instruction) (bool, bool) {
	switch x := instr.(type) {
	case *ssa.Call:
		results := x.Call.Signature().Results()
		if results.Len() < 2 || countsAnywhere(&x.Call) {
			return false, false
		}
		last := results.At(results.Len() - 1).Type()
		if types.Identical(last, errorType()) {
			return true, true
		}
		return false, types.Identical(last, types.Typ[types.Bool]) && !meaningfulBesideFalse(&x.Call)
	case *ssa.Lookup:
		return false, x.CommaOk
	case *ssa.TypeAssert:
		return false, x.CommaOk
	case *ssa.UnOp:
		return false, x.Op == token.ARROW && x.CommaOk
	default:
		return false, false
	}
}

// extracts returns the results taken out of the tuple v, which has n, in
// the order of the tuple, with nil for a result assigned to _.
func extracts(v ssa.Value, n int) []*ssa.Extract {
	out := make([]*ssa.Extract, n)
	for _, r := range referrers(v) {
		if e, ok := r.(*ssa.Extract); ok {
			out[e.Index] = e
		}
	}
	return out
}

func newFailure(instr ssa.Instruction, index int, isError bool, described string, statusName string, returned bool, status *ssa.Extract) failure {
	success := successEdges(statusValues(status), isError)
	return failure{
		Block:      instr.Block(),
		Index:      index,
		IsError:    isError,
		Described:  described,
		StatusName: statusName,
		Returned:   returned,
		Success:    success,
		Reached:    reachable(instr.Block(), success),
	}
}

// isBlank reports whether the result at index is assigned to _, which
// go/ssa extracts all the same.
func isBlank(lhs []ast.Expr, index int) bool {
	if index >= len(lhs) {
		return false
	}
	id, ok := lhs[index].(*ast.Ident)
	return ok && id.Name == "_"
}

func describedAt(src source, pos token.Pos) string {
	if d, ok := src.Described[pos]; ok {
		return d
	}
	return "the operation"
}

func statusName(lhs []ast.Expr, last int, isError bool) string {
	if last < len(lhs) {
		if id, ok := lhs[last].(*ast.Ident); ok && id.Name != "_" {
			return id.Name
		}
	}
	if isError {
		return "err"
	}
	return "ok"
}

func resultName(lhs []ast.Expr, index int, described string) string {
	if index < len(lhs) {
		return types.ExprString(lhs[index])
	}
	return fmt.Sprintf("result %d of %s", index+1, described)
}

// statusValues returns the status and, where it is stored to a local
// variable that go/ssa didn't lift, the loads of that variable that see it.
func statusValues(status *ssa.Extract) []ssa.Value {
	out := []ssa.Value{status}
	for _, r := range referrers(status) {
		store, ok := r.(*ssa.Store)
		if !ok || store.Val != status {
			continue
		}
		if alloc, ok := store.Addr.(*ssa.Alloc); ok {
			out = append(out, loadsSeeing(store, alloc)...)
		}
	}
	return out
}

// loadsSeeing returns the loads of the local variable alloc that see the
// value store puts in it.
func loadsSeeing(store *ssa.Store, alloc *ssa.Alloc) []ssa.Value {
	var out []ssa.Value
	for _, instr := range reachedFrom(store, allSuccessors) {
		if load, ok := instr.(*ssa.UnOp); ok && load.Op == token.MUL && load.X == alloc {
			out = append(out, load)
		}
	}
	return out
}

// successEdges returns the edges taken only when a status shows success.
func successEdges(statuses []ssa.Value, isError bool) map[edge]bool {
	out := map[edge]bool{}
	for _, s := range statuses {
		for _, r := range referrers(s) {
			for _, e := range successEdgesOf(s, r, isError) {
				out[e] = true
			}
		}
	}
	return out
}

// successEdgesOf returns the success edges of the branches that r, a
// referrer of the status s, makes or feeds.
func successEdgesOf(s ssa.Value, r ssa.Instruction, isError bool) []edge {
	switch r := r.(type) {
	case *ssa.If:
		if isError {
			return nil
		}
		return branchEdges(s, 0)
	case *ssa.UnOp:
		if isError || r.Op != token.NOT {
			return nil
		}
		return branchEdges(r, 1)
	case *ssa.BinOp:
		whenTrue, ok := comparesStatus(r, s, isError)
		if !ok {
			return nil
		}
		if whenTrue {
			return branchEdges(r, 0)
		}
		return branchEdges(r, 1)
	default:
		return nil
	}
}

// comparesStatus reports whether op compares the status s with a constant,
// and whether the comparison is true on success.
func comparesStatus(op *ssa.BinOp, s ssa.Value, isError bool) (bool, bool) {
	if op.Op != token.EQL && op.Op != token.NEQ {
		return false, false
	}
	other := op.X
	if other == s {
		other = op.Y
	}
	c, ok := other.(*ssa.Const)
	if !ok {
		return false, false
	}
	equalMeansSuccess, ok := constantMeansSuccess(c, isError)
	if !ok {
		return false, false
	}
	return equalMeansSuccess == (op.Op == token.EQL), true
}

// constantMeansSuccess reports whether a status equal to c has succeeded,
// for the constants a status is compared with: nil, true and false.
func constantMeansSuccess(c *ssa.Const, isError bool) (bool, bool) {
	if isError {
		return true, c.IsNil()
	}
	if c.Value == nil || c.Value.Kind() != constant.Bool {
		return false, false
	}
	return constant.BoolVal(c.Value), true
}

// branchEdges returns the edge at successIndex of each branch on cond whose
// two successors differ.
func branchEdges(cond ssa.Value, successIndex int) []edge {
	var out []edge
	for _, r := range referrers(cond) {
		branch, ok := r.(*ssa.If)
		if !ok || branch.Cond != cond {
			continue
		}
		b := branch.Block()
		if b.Succs[0] != b.Succs[1] {
			out = append(out, edge{From: b, Index: successIndex})
		}
	}
	return out
}

// reachable returns the blocks reached from start's successors without
// crossing a success edge or passing a block that never returns.
func reachable(start *ssa.BasicBlock, success map[edge]bool) map[*ssa.BasicBlock]bool {
	reached := map[*ssa.BasicBlock]bool{}
	queue := failureSuccessors(success)(start)
	for len(queue) > 0 {
		b := queue[0]
		queue = queue[1:]
		if !reached[b] {
			reached[b] = true
			queue = append(queue, failureSuccessors(success)(b)...)
		}
	}
	return reached
}

// failureSuccessors returns the successors of a block reached on the
// paths where the operation with success edges may have failed.
func failureSuccessors(success map[edge]bool) func(*ssa.BasicBlock) []*ssa.BasicBlock {
	return func(b *ssa.BasicBlock) []*ssa.BasicBlock {
		if neverReturns(b) {
			return nil
		}
		var out []*ssa.BasicBlock
		for i, s := range b.Succs {
			if !success[edge{From: b, Index: i}] {
				out = append(out, s)
			}
		}
		return out
	}
}

func allSuccessors(b *ssa.BasicBlock) []*ssa.BasicBlock {
	return b.Succs
}

// reachedFrom returns the instructions reached from store, following
// successors, before a later store to the same address.
func reachedFrom(store *ssa.Store, successors func(*ssa.BasicBlock) []*ssa.BasicBlock) []ssa.Instruction {
	b := store.Block()
	rest := b.Instrs[indexOf(b, store)+1:]
	out := beforeStore(rest, store.Addr)
	if len(out) < len(rest) {
		return out
	}
	seen := map[*ssa.BasicBlock]bool{}
	queue := successors(b)
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		if seen[next] {
			continue
		}
		seen[next] = true
		instrs := beforeStore(next.Instrs, store.Addr)
		out = append(out, instrs...)
		if len(instrs) == len(next.Instrs) {
			queue = append(queue, successors(next)...)
		}
	}
	return out
}

// beforeStore returns the instructions before the first store to addr, all
// of them if none stores to it.
func beforeStore(instrs []ssa.Instruction, addr ssa.Value) []ssa.Instruction {
	for i, instr := range instrs {
		if s, ok := instr.(*ssa.Store); ok && s.Addr == addr {
			return instrs[:i]
		}
	}
	return instrs
}

// valueReads returns the reports for the reads of x, a guarded result or a
// phi it flows into on a path where the operation may have failed.
func (f failure) valueReads(x ssa.Value, name string, seenPhis map[*ssa.Phi]bool) []analysis.Diagnostic {
	var out []analysis.Diagnostic
	for _, r := range referrers(x) {
		switch r := r.(type) {
		case *ssa.DebugRef:
		case *ssa.Phi:
			out = append(out, f.phiReads(x, r, name, seenPhis)...)
		case *ssa.Store:
			out = append(out, f.storeReads(x, r, name)...)
		default:
			if f.mayHaveFailedAt(r) {
				out = append(out, f.diagnostic(r, name))
			}
		}
	}
	return out
}

// phiReads returns the reports for the reads of phi, where x flows into it on
// a path where the operation may have failed and it isn't in seenPhis, the
// phis already followed, to which it adds phi.
func (f failure) phiReads(x ssa.Value, phi *ssa.Phi, name string, seenPhis map[*ssa.Phi]bool) []analysis.Diagnostic {
	if seenPhis[phi] || !f.flowsOnFailure(x, phi) {
		return nil
	}
	seenPhis[phi] = true
	return f.valueReads(phi, name, seenPhis)
}

// storeReads returns the reports for a store of x: for a store to a local
// variable, those for the reads of the variable that see x; for any other
// store, which puts x where other code can read it, the store's own. A
// store made only where the operation succeeded, as go/ssa makes when it
// copies a type switch's variable into a local in its case, holds a value
// from a success, so no read of it is reported.
func (f failure) storeReads(x ssa.Value, store *ssa.Store, name string) []analysis.Diagnostic {
	if !f.mayHaveFailedAt(store) {
		return nil
	}
	alloc, ok := store.Addr.(*ssa.Alloc)
	if !ok || store.Val != x {
		return []analysis.Diagnostic{f.diagnostic(store, name)}
	}
	readers := variableReaders(alloc)
	var out []analysis.Diagnostic
	for _, instr := range reachedFrom(store, failureSuccessors(f.Success)) {
		if readers[instr] {
			out = append(out, f.diagnostic(instr, name))
		}
	}
	return out
}

// flowsOnFailure reports whether x flows into phi along an edge taken
// where the operation may have failed.
func (f failure) flowsOnFailure(x ssa.Value, phi *ssa.Phi) bool {
	for i, e := range phi.Edges {
		if e == x && f.edgeMayHaveFailed(phi.Block().Preds[i], phi.Block()) {
			return true
		}
	}
	return false
}

func (f failure) edgeMayHaveFailed(from *ssa.BasicBlock, to *ssa.BasicBlock) bool {
	if from != f.Block && !f.Reached[from] {
		return false
	}
	for i, s := range from.Succs {
		if s == to && f.Success[edge{From: from, Index: i}] {
			return false
		}
	}
	return true
}

// mayHaveFailedAt reports whether instr runs on a path where the operation
// may have failed: after it in its block, before the branch that ends the
// block, or in a block reached without crossing a success edge.
func (f failure) mayHaveFailedAt(instr ssa.Instruction) bool {
	b := instr.Block()
	if b == f.Block && indexOf(b, instr) > f.Index {
		return true
	}
	return f.Reached[b]
}

func (f failure) diagnostic(instr ssa.Instruction, name string) analysis.Diagnostic {
	return analysis.Diagnostic{
		Pos:            positionOf(instr),
		End:            token.NoPos,
		Category:       "",
		Message:        f.message(name),
		URL:            "",
		SuggestedFixes: nil,
		Related:        nil,
	}
}

func (f failure) message(name string) string {
	if f.Returned {
		return f.returnedMessage()
	}
	if f.IsError {
		return fmt.Sprintf("%s is read where %s may have failed: read it only after %s is known to be nil (if %s != nil { return … }), and beside the error return your own zero value, not %s",
			name, f.Described, f.StatusName, f.StatusName, name)
	}
	return fmt.Sprintf("%s is read where %s may have failed: read it only after %s is known to be true (if !%s { return … }), and beside a false %s return your own zero value, not %s",
		name, f.Described, f.StatusName, f.StatusName, f.StatusName, name)
}

// variableReaders returns the instructions that read the local variable
// alloc: every use of its address but a store to it, with a closure that
// reads it counted where the closure is used, called or passed on, rather
// than where it is made.
func variableReaders(alloc *ssa.Alloc) map[ssa.Instruction]bool {
	out := map[ssa.Instruction]bool{}
	for _, r := range referrers(alloc) {
		switch r := r.(type) {
		case *ssa.DebugRef:
		case *ssa.Store:
			if r.Addr != alloc {
				out[r] = true
			}
		case *ssa.MakeClosure:
			for _, use := range closureUses(r, alloc) {
				out[use] = true
			}
		default:
			out[r] = true
		}
	}
	return out
}

// closureUses returns the instructions that use the closure mc makes, if it
// reads the variable alloc.
func closureUses(mc *ssa.MakeClosure, alloc *ssa.Alloc) []ssa.Instruction {
	if !closureReads(mc, alloc) {
		return nil
	}
	return referrers(mc)
}

// closureReads reports whether the closure mc makes reads the variable
// alloc it captures: uses it other than by storing to it.
func closureReads(mc *ssa.MakeClosure, alloc *ssa.Alloc) bool {
	fn, ok := mc.Fn.(*ssa.Function)
	if !ok {
		return true
	}
	for i, binding := range mc.Bindings {
		if binding != alloc {
			continue
		}
		for _, r := range referrers(fn.FreeVars[i]) {
			if !isStoreTo(r, fn.FreeVars[i]) {
				return true
			}
		}
	}
	return false
}

func isStoreTo(instr ssa.Instruction, addr ssa.Value) bool {
	if _, ok := instr.(*ssa.DebugRef); ok {
		return true
	}
	s, ok := instr.(*ssa.Store)
	return ok && s.Addr == addr && s.Val != addr
}

// positionOf returns the position of instr, or where it has none, that of
// the first referrer that has one, else that of the nearest instruction
// before it in its block that has one.
func positionOf(instr ssa.Instruction) token.Pos {
	if instr.Pos().IsValid() {
		return instr.Pos()
	}
	if v, ok := instr.(ssa.Value); ok {
		for _, r := range referrers(v) {
			if r.Pos().IsValid() {
				return r.Pos()
			}
		}
	}
	b := instr.Block()
	for i := indexOf(b, instr); i >= 0; i-- {
		if b.Instrs[i].Pos().IsValid() {
			return b.Instrs[i].Pos()
		}
	}
	return instr.Parent().Pos()
}

func indexOf(b *ssa.BasicBlock, instr ssa.Instruction) int {
	for i, x := range b.Instrs {
		if x == instr {
			return i
		}
	}
	return -1
}

func referrers(v ssa.Value) []ssa.Instruction {
	if refs := v.Referrers(); refs != nil {
		return *refs
	}
	return nil
}

// returnedMessage is the message for return f(), which passes all of f's
// results on, so names none of them.
func (f failure) returnedMessage() string {
	if f.IsError {
		return fmt.Sprintf("returning %s whole passes on its results where it may have failed: assign them, check the error (if err != nil { return …, err }), and beside the error return your own zero value", f.Described)
	}
	return fmt.Sprintf("returning %s whole passes on its results where it may have failed: assign them, check ok (if !ok { return …, false }), and beside a false ok return your own zero value", f.Described)
}
