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
		if len(n.Lhs) > 1 && len(n.Rhs) == 1 {
			s.Assigned[operationPos(n.Rhs[0])] = n.Lhs
		}
	case *ast.ValueSpec:
		if len(n.Names) > 1 && len(n.Values) == 1 {
			lhs := make([]ast.Expr, 0, len(n.Names))
			for _, name := range n.Names {
				lhs = append(lhs, name)
			}
			s.Assigned[operationPos(n.Values[0])] = lhs
		}
	case *ast.ReturnStmt:
		if len(n.Results) == 1 {
			if call, ok := ast.Unparen(n.Results[0]).(*ast.CallExpr); ok {
				s.Returned[call.Lparen] = true
			}
		}
	case ast.Expr:
		if description := describe(n); description != "" {
			s.Described[operationPos(n)] = description
		}
	}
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
