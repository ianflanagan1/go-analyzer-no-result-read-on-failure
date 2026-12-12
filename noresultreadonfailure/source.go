package noresultreadonfailure

import (
	"go/ast"
	"go/token"
	"go/types"
)

// source holds what the syntax tells about the failing operations, keyed by
// the position go/ssa gives the operation's instruction: a call's Lparen, a
// map lookup's Lbrack, a type assertion's Lparen and a receive's OpPos.
type source struct {
	// Assigned holds the left-hand sides an operation's results are
	// assigned or declared to.
	Assigned map[token.Pos][]ast.Expr
	// Described holds the operation as a message names it.
	Described map[token.Pos]string
	// Returned holds the calls that are the whole of a return statement's
	// results, as in return f(), which a message describes differently.
	Returned map[token.Pos]bool
}

func indexSource(files []*ast.File) source {
	src := source{
		Assigned:  map[token.Pos][]ast.Expr{},
		Described: map[token.Pos]string{},
		Returned:  map[token.Pos]bool{},
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			src.add(n)
			return true
		})
	}
	return src
}

func (s source) add(n ast.Node) {
	switch n := n.(type) {
	case *ast.AssignStmt:
		s.addAssigned(n.Lhs, n.Rhs)
	case *ast.ValueSpec:
		s.addAssigned(expressions(n.Names), n.Values)
	case *ast.ReturnStmt:
		if call, ok := returnedCall(n); ok {
			s.Returned[call.Lparen] = true
		}
	case ast.Expr:
		if description := describe(n); description != "" {
			s.Described[operationPos(n)] = description
		}
	}
}

// addAssigned records lhs as what the results of rhs are assigned or declared
// to, where rhs is one operation that gives several.
func (s source) addAssigned(lhs []ast.Expr, rhs []ast.Expr) {
	if len(lhs) > 1 && len(rhs) == 1 {
		s.Assigned[operationPos(rhs[0])] = lhs
	}
}

// expressions returns names as the expressions they are.
func expressions(names []*ast.Ident) []ast.Expr {
	out := make([]ast.Expr, 0, len(names))
	for _, name := range names {
		out = append(out, name)
	}
	return out
}

// returnedCall returns the call that is the whole of ret's results, as in
// return f(), if one is.
func returnedCall(ret *ast.ReturnStmt) (*ast.CallExpr, bool) {
	if len(ret.Results) != 1 {
		return nil, false
	}
	call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	return call, true
}

// operationPos returns the position go/ssa gives the instruction for e.
func operationPos(e ast.Expr) token.Pos {
	switch e := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		return e.Lparen
	case *ast.IndexExpr:
		return e.Lbrack
	case *ast.TypeAssertExpr:
		return e.Lparen
	case *ast.UnaryExpr:
		return e.OpPos
	default:
		return token.NoPos
	}
}

func describe(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.CallExpr:
		return "the call to " + types.ExprString(e.Fun)
	case *ast.IndexExpr:
		return "the map lookup " + types.ExprString(e)
	case *ast.TypeAssertExpr:
		return "the type assertion " + types.ExprString(e)
	case *ast.UnaryExpr:
		if e.Op == token.ARROW {
			return "the receive " + types.ExprString(e)
		}
		return ""
	default:
		return ""
	}
}
