package script

// instrument.go — THE STEP ORACLE and the stack redaction: an AST pass
// between goja's parser and its compiler.
//
// goja has no instruction counter, so the deterministic op-count budget
// (design: "the host answers interrupt when the per-result
// deterministic op-count budget ... is spent") is planted in the
// program: a STEP call opens every loop body and every function body.
// One step = one loop iteration or one function entry. A budget spent
// makes the step call interrupt the VM (interrupt.go), which halts on
// the next instruction — uncatchable, through any try/catch.
//
// The walker is reflective on purpose: it descends every exported field
// of every goja ast node, so a loop or a function hidden anywhere
// (a default parameter value, a computed class key, a static block, a
// tagged template) is found without enumerating the grammar by hand.
// engine_test.go pins the coverage with a syntax torture script.
//
// THE ORACLE'S IMMUNITY. The injected callee is an identifier no SOURCE
// can declare (it starts with a space) — and that alone was never enough:
// a global the runtime merely SET is writable and configurable (source
// reaches it as globalThis[" testorama:step"] = Math.abs), and a `with`
// object shadows every free name. So the runtime defines the oracle's
// names non-writable and non-configurable (purity.go), and this pass
// REFUSES the with statement at compile time: it is the one construct
// that puts a scope in front of the global object. A ruling: `with` is
// not available to a detector (engine_test.go pins both halves).
//
// THE DIRECTIVE PROLOGUE. In a function body the step call goes AFTER
// the leading string-literal statements: ahead of them it would demote
// "use strict" to a plain expression and turn a strict function sloppy.

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/dop251/goja"
	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/parser"
	"github.com/dop251/goja/token"
	"github.com/dop251/goja/unistring"
)

// The unforgeable global names. A leading space is invalid in source.
const (
	stepName   = " testorama:step"   // counts a step
	redactName = " testorama:redact" // blinds an error's stack
	caughtName = " testorama:caught" // the rebinding of a destructured catch
)

var (
	astPkg = reflect.TypeOf(ast.Program{}).PkgPath()

	stepIdent   = &ast.Identifier{Name: unistring.NewFromString(stepName)}
	redactIdent = &ast.Identifier{Name: unistring.NewFromString(redactName)}

	// errorConstructors: `new X(...)` / `X(...)` for these names is
	// wrapped in the redaction call, so an error the script creates
	// and never catches carries a refusing stack too.
	errorConstructors = map[string]bool{
		"Error": true, "TypeError": true, "RangeError": true, "ReferenceError": true,
		"SyntaxError": true, "EvalError": true, "URIError": true, "AggregateError": true, "GoError": true,
	}
)

// Instrumented reports what the pass planted (diagnostics for tests).
type Instrumented struct {
	Loops     int
	Functions int
	Catches   int
	Errors    int
}

// compileDetector parses, instruments and compiles detector source.
// A syntax error answers a *CompileError.
func compileDetector(src string) (*goja.Program, Instrumented, error) {
	prg, err := parser.ParseFile(nil, "detector", src, 0, parser.WithDisableSourceMaps)
	if err != nil {
		return nil, Instrumented{}, syntaxError(src, err)
	}
	in := &instrumenter{wrapped: map[any]bool{}}
	in.walk(reflect.ValueOf(prg))
	if in.withAt > 0 {
		line, col := lineCol(src, in.withAt-1)
		return nil, Instrumented{}, &CompileError{Msg: "the with statement is refused: it can shadow the step oracle (a detector is a pure function of its source)", Line: line, Col: col}
	}
	prog, err := goja.CompileAST(prg, false)
	if err != nil {
		return nil, Instrumented{}, &CompileError{Msg: err.Error()}
	}
	return prog, Instrumented{Loops: in.loops, Functions: in.functions, Catches: in.catches, Errors: in.errors}, nil
}

// syntaxError converts goja's parser error into a CompileError with a
// line/column: the fields are read directly (a multi-error parse
// answers an ErrorList) and the 0-based offset is counted here.
func syntaxError(src string, err error) error {
	// the parser answers with its own concrete types; errors.As names each
	var pe parser.Error
	var list parser.ErrorList
	var one *parser.Error
	switch {
	case errors.As(err, &list): // several errors: the first one names the line
		if len(list) == 0 || list[0] == nil {
			return &CompileError{Msg: "the parser reported no error", Line: 1, Col: 1}
		}
		pe = *list[0]
		if n := len(list) - 1; n > 0 {
			pe.Message = fmt.Sprintf("%s (and %d more errors)", pe.Message, n)
		}
	case errors.As(err, &one) && one != nil:
		pe = *one
	case errors.As(err, &pe):
	default:
		return &CompileError{Msg: err.Error(), Line: 1, Col: 1}
	}
	off := pe.Offset // the parser's offsets are 0-based (it parses at base 1)
	ce := &CompileError{Msg: pe.Message}
	ce.Line, ce.Col = lineCol(src, off)
	return ce
}

// lineCol names a 0-based source offset as a 1-based line and column.
func lineCol(src string, off int) (line, col int) {
	if off > len(src) {
		off = len(src)
	}
	if off < 0 {
		off = 0
	}
	before := src[:off]
	line = 1 + strings.Count(before, "\n")
	if nl := strings.LastIndexByte(before, '\n'); nl >= 0 {
		col = 1 + len(before[nl+1:])
	} else {
		col = 1 + len(before)
	}
	return line, col
}

type instrumenter struct {
	loops, functions, catches, errors int
	wrapped                           map[any]bool
	withAt                            int // 1-based source offset of the first with statement, 0 = none
}

// inAST reports whether t is (a pointer/slice/Interface to) a node of
// goja's ast package.
func inAST(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice:
		return inAST(t.Elem())
	case reflect.Interface, reflect.Struct:
		return t.PkgPath() == astPkg
	}
	return false
}

func (in *instrumenter) walk(v reflect.Value) {
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		if v.CanSet() {
			in.rewrap(v)
		}
		in.walk(v.Elem())
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		in.node(v)
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			in.walk(v.Index(i))
		}
	case reflect.Struct:
		in.fields(v)
	}
}

// node handles one statement/expression node (a pointer) and descends.
func (in *instrumenter) node(p reflect.Value) {
	switch p.Type() {
	case reflect.TypeOf(&ast.WithStatement{}):
		// refused by compileDetector: recorded, not instrumented
		if at := int(p.Elem().FieldByName("With").Int()); in.withAt == 0 || at < in.withAt {
			in.withAt = at
		}
	case reflect.TypeOf(&ast.ForStatement{}), reflect.TypeOf(&ast.ForInStatement{}), reflect.TypeOf(&ast.ForOfStatement{}),
		reflect.TypeOf(&ast.WhileStatement{}), reflect.TypeOf(&ast.DoWhileStatement{}):
		body := p.Elem().FieldByName("Body")
		if body.Kind() == reflect.Interface && !body.IsNil() {
			if b, ok := body.Interface().(*ast.BlockStatement); ok {
				prepend(reflect.ValueOf(b).Elem().FieldByName("List"), in.stepStmt())
			} else {
				// a single statement without braces: brace it
				body.Set(reflect.ValueOf(&ast.BlockStatement{
					List: []ast.Statement{in.stepStmt(), body.Interface().(ast.Statement)},
				}))
			}
			in.loops++
		}
	case reflect.TypeOf(&ast.FunctionLiteral{}):
		body := p.Elem().FieldByName("Body")
		if !body.IsNil() {
			insertAt(body.Elem().FieldByName("List"), prologueEnd(body.Elem().FieldByName("List")), in.stepStmt())
			in.functions++
		}
	case reflect.TypeOf(&ast.ArrowFunctionLiteral{}):
		body := p.Elem().FieldByName("Body")
		switch b := body.Interface().(type) {
		case *ast.BlockStatement:
			list := reflect.ValueOf(b).Elem().FieldByName("List")
			insertAt(list, prologueEnd(list), in.stepStmt())
		case *ast.ExpressionBody:
			// `x => expr` runs expr per call: native loops drive it
			// (Array.from({length: 3e5}, x => 0) was ONE step) — brace it
			body.Set(reflect.ValueOf(ast.ConciseBody(&ast.BlockStatement{
				LeftBrace: b.Expression.Idx0(),
				List:      []ast.Statement{in.stepStmt(), &ast.ReturnStatement{Return: b.Expression.Idx0(), Argument: b.Expression}},
			})))
		default:
			panic(fmt.Sprintf("script: unsupported concise body %T", b))
		}
		in.functions++
	case reflect.TypeOf(&ast.TryStatement{}):
		c := p.Elem().FieldByName("Catch")
		if !c.IsNil() {
			in.rewriteCatch(c.Interface().(*ast.CatchStatement))
		}
	case reflect.TypeOf(&ast.ClassStaticBlock{}):
		// a static block runs at class definition: a step there counts
		// its loops' work from the first iteration
		blk := p.Elem().FieldByName("Block")
		if !blk.IsNil() {
			if b, ok := blk.Interface().(*ast.BlockStatement); ok {
				list := reflect.ValueOf(b).Elem().FieldByName("List")
				insertAt(list, prologueEnd(list), in.stepStmt())
			}
		}
	}
	in.fields(p.Elem())
}

// fields descends every ast-typed field of an addressable node struct.
func (in *instrumenter) fields(s reflect.Value) {
	// every node struct of the ast package is descended (its non-ast
	// fields, like Program.File, are filtered per field below)
	if s.Kind() != reflect.Struct || s.Type().PkgPath() != astPkg {
		return
	}
	for i := 0; i < s.NumField(); i++ {
		f := s.Field(i)
		if !inAST(f.Type()) {
			continue
		}
		switch f.Kind() {
		case reflect.Struct:
			if f.CanAddr() {
				in.walk(f.Addr())
			}
		case reflect.Interface, reflect.Pointer, reflect.Slice:
			in.walk(f)
		}
	}
}

// rewrap replaces a `new Error(...)` / `Error(...)` expression in its
// slot (v is settable) with `redact(<it>)`. The redaction of a created
// error blinds its stack before any code reads it; the caught case is
// rewriteCatch. Only the direct spelling is wrapped (an aliased
// constructor is not): the caught path covers the rest.
func (in *instrumenter) rewrap(v reflect.Value) {
	if v.Kind() != reflect.Interface || !v.CanSet() || v.IsNil() {
		return
	}
	var callee ast.Expression
	node := v.Interface()
	switch x := node.(type) {
	case *ast.NewExpression:
		callee = x.Callee
	case *ast.CallExpression:
		callee = x.Callee
	default:
		return
	}
	id, ok := callee.(*ast.Identifier)
	if !ok || !errorConstructors[id.Name.String()] || in.wrapped[node] {
		return
	}
	in.wrapped[node] = true
	orig := node.(ast.Expression)
	v.Set(reflect.ValueOf(ast.Expression(&ast.CallExpression{
		Callee:       &ast.Identifier{Name: unistring.NewFromString(redactName)},
		ArgumentList: []ast.Expression{orig},
	})))
	in.errors++
}

// rewriteCatch blinds the caught error's stack before the handler runs:
//
//	catch (e) {...}            ->  catch (e) { e = redact(e); ... }
//	catch ({message}) {...}    ->  catch (<caught>) { let {message} = redact(<caught>); ... }
//	catch {...}                ->  nothing bound, nothing to blind
//
// The identifier form stays an ASSIGNMENT (no new binding: the
// original body may legally `var e`). The pattern form must rebind, and
// a pattern's names can never be redeclared in that block anyway.
func (in *instrumenter) rewriteCatch(c *ast.CatchStatement) {
	switch p := c.Parameter.(type) {
	case nil:
		return
	case *ast.Identifier:
		c.Body.List = append([]ast.Statement{&ast.ExpressionStatement{Expression: &ast.AssignExpression{
			Operator: token.ASSIGN,
			Left:     &ast.Identifier{Name: p.Name},
			Right:    in.redactCall(&ast.Identifier{Name: p.Name}),
		}}}, c.Body.List...)
	default:
		target := p // the switch's static type already is BindingTarget
		caught := &ast.Identifier{Name: unistring.NewFromString(caughtName)}
		c.Parameter = caught
		c.Body.List = append([]ast.Statement{&ast.LexicalDeclaration{
			Token: token.LET,
			List:  []*ast.Binding{{Target: target, Initializer: in.redactCall(&ast.Identifier{Name: caught.Name})}},
		}}, c.Body.List...)
	}
	in.catches++
}

func (in *instrumenter) stepStmt() ast.Statement {
	return &ast.ExpressionStatement{Expression: &ast.CallExpression{Callee: stepIdent}}
}

func (in *instrumenter) redactCall(arg ast.Expression) ast.Expression {
	return &ast.CallExpression{Callee: redactIdent, ArgumentList: []ast.Expression{arg}}
}

// prologueEnd is where a function body's directive prologue ends: the
// index of its first statement that is not a string-literal expression.
// Everything before it must stay first — "use strict" is a directive
// only while it leads.
func prologueEnd(list reflect.Value) int {
	for i := 0; i < list.Len(); i++ {
		st, ok := list.Index(i).Interface().(*ast.ExpressionStatement)
		if !ok {
			return i
		}
		if _, ok := st.Expression.(*ast.StringLiteral); !ok {
			return i
		}
	}
	return list.Len()
}

// prepend inserts stmt at the head of a settable []ast.Statement.
func prepend(lst reflect.Value, stmt ast.Statement) { insertAt(lst, 0, stmt) }

// insertAt puts stmt at index idx of a settable []ast.Statement.
func insertAt(lst reflect.Value, idx int, stmt ast.Statement) {
	if lst.Kind() != reflect.Slice || !lst.CanSet() || idx < 0 || idx > lst.Len() {
		panic("script: instrumentation target is not a settable statement list")
	}
	n := reflect.MakeSlice(lst.Type(), 0, lst.Len()+1)
	n = reflect.AppendSlice(n, lst.Slice(0, idx))
	n = reflect.Append(n, reflect.ValueOf(stmt))
	n = reflect.AppendSlice(n, lst.Slice(idx, lst.Len()))
	lst.Set(n)
}
