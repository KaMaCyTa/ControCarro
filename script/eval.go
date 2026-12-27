//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package script

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
)

const (
	DefaultMaxSteps = 1_000_000
	maxCallDepth    = 256
)

var errBreak = errors.New("break")

type returnSignal struct {
	vals []Value
}

func (r returnSignal) Error() string { return "return" }

type env struct {
	parent *env
	vars   map[string]Value
	vararg []Value
}

func newEnv(parent *env) *env {
	return &env{parent: parent, vars: make(map[string]Value)}
}

func (e *env) declare(name string, val Value) {
	e.vars[name] = val
}

func (e *env) lookup(name string) (Value, bool) {
	for cur := e; cur != nil; cur = cur.parent {
		if v, ok := cur.vars[name]; ok {
			return v, true
		}
	}
	return Nil(), false
}

func (e *env) assign(name string, val Value) bool {
	for cur := e; cur != nil; cur = cur.parent {
		if _, ok := cur.vars[name]; ok {
			cur.vars[name] = val
			return true
		}
	}
	return false
}

func (e *env) findVararg() []Value {
	for cur := e; cur != nil; cur = cur.parent {
		if cur.vararg != nil {
			return cur.vararg
		}
	}
	return nil
}

type VM struct {
	mu         sync.Mutex
	Globals    *Table
	StringMeta *Table
	MaxSteps   int
	steps      int
	callDepth  int
	currentSrc string
	PrintFn    func(line string)
	RequireFn  func(modName string) (string, string, error)
	loadedMods map[string]Value
	inCall     bool
}

func NewVM() *VM {
	vm := &VM{
		Globals:    NewTable(),
		MaxSteps:   DefaultMaxSteps,
		loadedMods: make(map[string]Value),
	}
	vm.Globals.SetStr("_G", Tbl(vm.Globals))
	vm.Globals.SetStr("_VERSION", Str("ControCarro Lua 5.3"))
	installStdlib(vm)
	return vm
}

func (vm *VM) SetGlobal(name string, val Value) {
	vm.mu.Lock()
	vm.Globals.SetStr(name, val)
	vm.mu.Unlock()
}

func (vm *VM) GetGlobal(name string) Value {
	vm.mu.Lock()
	v := vm.Globals.GetStr(name)
	vm.mu.Unlock()
	return v
}

func (vm *VM) enterTop() func() {
	if vm.inCall {
		return func() {}
	}
	vm.mu.Lock()
	vm.inCall = true
	vm.steps = 0
	return func() {
		vm.inCall = false
		vm.mu.Unlock()
	}
}

func (vm *VM) tick(line int) error {
	vm.steps++
	if vm.MaxSteps > 0 && vm.steps > vm.MaxSteps {
		return fmt.Errorf("%s:%d: script execution budget exceeded (%d steps — possible infinite loop)", vm.currentSrc, line, vm.MaxSteps)
	}
	return nil
}

func (vm *VM) DoString(name, src string) ([]Value, error) {
	stmts, err := Parse(name, src)
	if err != nil {
		return nil, err
	}
	done := vm.enterTop()
	defer done()
	return vm.runChunk(name, stmts)
}

func (vm *VM) runChunk(name string, stmts []Stmt) (res []Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%s: internal script panic: %v", name, r)
		}
	}()
	prevSrc := vm.currentSrc
	vm.currentSrc = name
	defer func() { vm.currentSrc = prevSrc }()

	root := newEnv(nil)
	root.vararg = []Value{}
	err = vm.execBlock(stmts, root)
	if err != nil {
		var ret returnSignal
		if errors.As(err, &ret) {
			return ret.vals, nil
		}
		if errors.Is(err, errBreak) {
			return nil, fmt.Errorf("%s: break outside loop", name)
		}
		return nil, err
	}
	return nil, nil
}

func (vm *VM) Call(fn Value, args ...Value) ([]Value, error) {
	done := vm.enterTop()
	defer done()
	return vm.callValue(fn, args, 0)
}

func (vm *VM) CallGlobal(name string, args ...Value) ([]Value, bool, error) {
	done := vm.enterTop()
	defer done()
	fn := vm.Globals.GetStr(name)
	if fn.Kind != KindFunc && fn.Kind != KindGoFunc {
		return nil, false, nil
	}
	out, err := vm.callValue(fn, args, 0)
	return out, true, err
}

func (vm *VM) execBlock(stmts []Stmt, scope *env) error {
	for _, st := range stmts {
		if err := vm.tick(st.stmtLine()); err != nil {
			return err
		}
		if err := vm.execStmt(st, scope); err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) execStmt(st Stmt, scope *env) error {
	switch s := st.(type) {
	case *LocalStmt:

		for _, name := range s.Names {
			scope.declare(name, Nil())
		}
		if len(s.Exprs) > 0 {
			vals, err := vm.evalExprList(s.Exprs, scope)
			if err != nil {
				return err
			}
			for i, name := range s.Names {
				if i < len(vals) {
					scope.declare(name, vals[i])
				} else {
					scope.declare(name, Nil())
				}
			}
		}
		return nil

	case *AssignStmt:
		vals, err := vm.evalExprList(s.Exprs, scope)
		if err != nil {
			return err
		}
		for i, target := range s.Targets {
			v := Nil()
			if i < len(vals) {
				v = vals[i]
			}
			if err := vm.assignTarget(target, v, scope); err != nil {
				return err
			}
		}
		return nil

	case *CallStmt:
		_, err := vm.evalExprMulti(s.Call, scope)
		return err

	case *DoStmt:
		return vm.execBlock(s.Body, newEnv(scope))

	case *IfStmt:
		for _, br := range s.Branches {
			cond, err := vm.evalExprOne(br.Cond, scope)
			if err != nil {
				return err
			}
			if cond.Truthy() {
				return vm.execBlock(br.Body, newEnv(scope))
			}
		}
		if len(s.ElseBody) > 0 {
			return vm.execBlock(s.ElseBody, newEnv(scope))
		}
		return nil

	case *WhileStmt:
		for {
			if err := vm.tick(s.Line); err != nil {
				return err
			}
			cond, err := vm.evalExprOne(s.Cond, scope)
			if err != nil {
				return err
			}
			if !cond.Truthy() {
				break
			}
			if err := vm.execBlock(s.Body, newEnv(scope)); err != nil {
				if errors.Is(err, errBreak) {
					break
				}
				return err
			}
		}
		return nil

	case *RepeatStmt:
		for {
			if err := vm.tick(s.Line); err != nil {
				return err
			}
			bodyEnv := newEnv(scope)
			if err := vm.execBlock(s.Body, bodyEnv); err != nil {
				if errors.Is(err, errBreak) {
					break
				}
				return err
			}
			cond, err := vm.evalExprOne(s.Cond, bodyEnv)
			if err != nil {
				return err
			}
			if cond.Truthy() {
				break
			}
		}
		return nil

	case *ForNumStmt:
		sv, err := vm.evalExprOne(s.Start, scope)
		if err != nil {
			return err
		}
		lv, err := vm.evalExprOne(s.Limit, scope)
		if err != nil {
			return err
		}
		start, ok1 := sv.AsNumber()
		limit, ok2 := lv.AsNumber()
		if !ok1 || !ok2 {
			return fmt.Errorf("%s:%d: 'for' initial/limit value must be a number", vm.currentSrc, s.Line)
		}
		step := 1.0
		if s.Step != nil {
			stv, err := vm.evalExprOne(s.Step, scope)
			if err != nil {
				return err
			}
			var ok3 bool
			step, ok3 = stv.AsNumber()
			if !ok3 || step == 0 {
				return fmt.Errorf("%s:%d: 'for' step must be a non-zero number", vm.currentSrc, s.Line)
			}
		}
		for cur := start; (step > 0 && cur <= limit) || (step < 0 && cur >= limit); cur += step {
			if err := vm.tick(s.Line); err != nil {
				return err
			}
			iterEnv := newEnv(scope)
			iterEnv.declare(s.Var, Num(cur))
			if err := vm.execBlock(s.Body, iterEnv); err != nil {
				if errors.Is(err, errBreak) {
					break
				}
				return err
			}
		}
		return nil

	case *ForInStmt:
		initVals, err := vm.evalExprList(s.Exprs, scope)
		if err != nil {
			return err
		}
		var iterFn, state, ctrl Value
		if len(initVals) > 0 {
			iterFn = initVals[0]
		}
		if len(initVals) > 1 {
			state = initVals[1]
		}
		if len(initVals) > 2 {
			ctrl = initVals[2]
		}
		for {
			if err := vm.tick(s.Line); err != nil {
				return err
			}
			out, err := vm.callValue(iterFn, []Value{state, ctrl}, s.Line)
			if err != nil {
				return err
			}
			if len(out) == 0 || out[0].IsNil() {
				break
			}
			ctrl = out[0]
			iterEnv := newEnv(scope)
			for i, vName := range s.Vars {
				if i < len(out) {
					iterEnv.declare(vName, out[i])
				} else {
					iterEnv.declare(vName, Nil())
				}
			}
			if err := vm.execBlock(s.Body, iterEnv); err != nil {
				if errors.Is(err, errBreak) {
					break
				}
				return err
			}
		}
		return nil

	case *BreakStmt:
		return errBreak

	case *ReturnStmt:
		vals, err := vm.evalExprList(s.Exprs, scope)
		if err != nil {
			return err
		}
		return returnSignal{vals: vals}

	default:
		return fmt.Errorf("%s:%d: unsupported statement", vm.currentSrc, st.stmtLine())
	}
}

func (vm *VM) assignTarget(target Expr, val Value, scope *env) error {
	switch t := target.(type) {
	case *IdentExpr:
		if !scope.assign(t.Name, val) {
			vm.Globals.SetStr(t.Name, val)
		}
		return nil
	case *IndexExpr:
		obj, err := vm.evalExprOne(t.Object, scope)
		if err != nil {
			return err
		}
		key, err := vm.evalExprOne(t.Key, scope)
		if err != nil {
			return err
		}
		return vm.setIndex(obj, key, val, t.Line)
	default:
		return fmt.Errorf("%s:%d: invalid assignment target", vm.currentSrc, target.exprLine())
	}
}

func (vm *VM) evalExprList(exprs []Expr, scope *env) ([]Value, error) {
	if len(exprs) == 0 {
		return nil, nil
	}
	out := make([]Value, 0, len(exprs))
	for i, e := range exprs {
		if i == len(exprs)-1 {
			multi, err := vm.evalExprMulti(e, scope)
			if err != nil {
				return nil, err
			}
			out = append(out, multi...)
		} else {
			v, err := vm.evalExprOne(e, scope)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
	}
	return out, nil
}

func (vm *VM) evalExprOne(e Expr, scope *env) (Value, error) {
	vals, err := vm.evalExprMulti(e, scope)
	if err != nil {
		return Nil(), err
	}
	if len(vals) == 0 {
		return Nil(), nil
	}
	return vals[0], nil
}

func (vm *VM) evalExprMulti(e Expr, scope *env) ([]Value, error) {
	if err := vm.tick(e.exprLine()); err != nil {
		return nil, err
	}
	switch x := e.(type) {
	case *NilExpr:
		return []Value{Nil()}, nil
	case *BoolExpr:
		return []Value{Bool(x.Val)}, nil
	case *NumberExpr:
		return []Value{Num(x.Val)}, nil
	case *StringExpr:
		return []Value{Str(x.Val)}, nil
	case *VarargExpr:
		return scope.findVararg(), nil
	case *IdentExpr:
		if v, ok := scope.lookup(x.Name); ok {
			return []Value{v}, nil
		}
		return []Value{vm.Globals.GetStr(x.Name)}, nil
	case *FuncExpr:
		return []Value{Func(&Closure{
			Name:    x.Name,
			Params:  x.Params,
			Vararg:  x.Vararg,
			Body:    x.Body,
			Env:     scope,
			Source:  vm.currentSrc,
			DefLine: x.Line,
		})}, nil
	case *TableExpr:
		t := NewTable()
		seqIdx := 1
		for i, f := range x.Fields {
			if f.Key == nil {
				if i == len(x.Fields)-1 {
					vals, err := vm.evalExprMulti(f.Val, scope)
					if err != nil {
						return nil, err
					}
					for _, v := range vals {
						t.SetInt(seqIdx, v)
						seqIdx++
					}
				} else {
					v, err := vm.evalExprOne(f.Val, scope)
					if err != nil {
						return nil, err
					}
					t.SetInt(seqIdx, v)
					seqIdx++
				}
			} else {
				k, err := vm.evalExprOne(f.Key, scope)
				if err != nil {
					return nil, err
				}
				v, err := vm.evalExprOne(f.Val, scope)
				if err != nil {
					return nil, err
				}
				if err := t.Set(k, v); err != nil {
					return nil, fmt.Errorf("%s:%d: %w", vm.currentSrc, x.Line, err)
				}
			}
		}
		return []Value{Tbl(t)}, nil
	case *UnaryExpr:
		v, err := vm.evalExprOne(x.X, scope)
		if err != nil {
			return nil, err
		}
		switch x.Op {
		case tokNot:
			return []Value{Bool(!v.Truthy())}, nil
		case tokMinus:
			n, ok := v.AsNumber()
			if !ok {
				return nil, fmt.Errorf("%s:%d: attempt to negate a %s value", vm.currentSrc, x.Line, v.TypeName())
			}
			return []Value{Num(-n)}, nil
		case tokHash:
			switch v.Kind {
			case KindString:
				return []Value{Int(int64(len(v.S)))}, nil
			case KindTable:
				return []Value{Int(int64(v.T.Len()))}, nil
			default:
				return nil, fmt.Errorf("%s:%d: attempt to get length of a %s value", vm.currentSrc, x.Line, v.TypeName())
			}
		}
	case *BinaryExpr:
		if x.Op == tokAnd {
			lv, err := vm.evalExprOne(x.Left, scope)
			if err != nil {
				return nil, err
			}
			if !lv.Truthy() {
				return []Value{lv}, nil
			}
			rv, err := vm.evalExprOne(x.Right, scope)
			if err != nil {
				return nil, err
			}
			return []Value{rv}, nil
		}
		if x.Op == tokOr {
			lv, err := vm.evalExprOne(x.Left, scope)
			if err != nil {
				return nil, err
			}
			if lv.Truthy() {
				return []Value{lv}, nil
			}
			rv, err := vm.evalExprOne(x.Right, scope)
			if err != nil {
				return nil, err
			}
			return []Value{rv}, nil
		}
		lv, err := vm.evalExprOne(x.Left, scope)
		if err != nil {
			return nil, err
		}
		rv, err := vm.evalExprOne(x.Right, scope)
		if err != nil {
			return nil, err
		}
		out, err := vm.evalBinary(x.Op, lv, rv, x.Line)
		if err != nil {
			return nil, err
		}
		return []Value{out}, nil
	case *IndexExpr:
		obj, err := vm.evalExprOne(x.Object, scope)
		if err != nil {
			return nil, err
		}
		key, err := vm.evalExprOne(x.Key, scope)
		if err != nil {
			return nil, err
		}
		v, err := vm.getIndex(obj, key, x.Line)
		if err != nil {
			return nil, err
		}
		return []Value{v}, nil
	case *CallExpr:
		fn, err := vm.evalExprOne(x.Fn, scope)
		if err != nil {
			return nil, err
		}
		args, err := vm.evalExprList(x.Args, scope)
		if err != nil {
			return nil, err
		}
		return vm.callValue(fn, args, x.Line)
	case *MethodCallExpr:
		obj, err := vm.evalExprOne(x.Object, scope)
		if err != nil {
			return nil, err
		}
		fn, err := vm.getIndex(obj, Str(x.Method), x.Line)
		if err != nil {
			return nil, err
		}
		args, err := vm.evalExprList(x.Args, scope)
		if err != nil {
			return nil, err
		}
		fullArgs := make([]Value, 0, len(args)+1)
		fullArgs = append(fullArgs, obj)
		fullArgs = append(fullArgs, args...)
		return vm.callValue(fn, fullArgs, x.Line)
	}
	return nil, fmt.Errorf("%s:%d: unsupported expression", vm.currentSrc, e.exprLine())
}

func (vm *VM) evalBinary(op tokenKind, a, b Value, line int) (Value, error) {
	switch op {
	case tokEq:
		return Bool(a.Equal(b)), nil
	case tokNeq:
		return Bool(!a.Equal(b)), nil
	case tokConcat:
		if (a.Kind == KindString || a.Kind == KindNumber) && (b.Kind == KindString || b.Kind == KindNumber) {
			return Str(a.String() + b.String()), nil
		}
		return Nil(), fmt.Errorf("%s:%d: attempt to concatenate %s and %s", vm.currentSrc, line, a.TypeName(), b.TypeName())
	case tokLt, tokLe, tokGt, tokGe:
		if a.Kind == KindNumber && b.Kind == KindNumber {
			switch op {
			case tokLt:
				return Bool(a.N < b.N), nil
			case tokLe:
				return Bool(a.N <= b.N), nil
			case tokGt:
				return Bool(a.N > b.N), nil
			case tokGe:
				return Bool(a.N >= b.N), nil
			}
		}
		if a.Kind == KindString && b.Kind == KindString {
			switch op {
			case tokLt:
				return Bool(a.S < b.S), nil
			case tokLe:
				return Bool(a.S <= b.S), nil
			case tokGt:
				return Bool(a.S > b.S), nil
			case tokGe:
				return Bool(a.S >= b.S), nil
			}
		}
		return Nil(), fmt.Errorf("%s:%d: attempt to compare %s with %s", vm.currentSrc, line, a.TypeName(), b.TypeName())
	case tokPlus, tokMinus, tokStar, tokSlash, tokIntDiv, tokPercent, tokCaret:
		an, ok1 := a.AsNumber()
		bn, ok2 := b.AsNumber()
		if !ok1 || !ok2 {
			return Nil(), fmt.Errorf("%s:%d: attempt to perform arithmetic on %s and %s", vm.currentSrc, line, a.TypeName(), b.TypeName())
		}
		switch op {
		case tokPlus:
			return Num(an + bn), nil
		case tokMinus:
			return Num(an - bn), nil
		case tokStar:
			return Num(an * bn), nil
		case tokSlash:
			return Num(an / bn), nil
		case tokIntDiv:
			if bn == 0 {
				return Nil(), fmt.Errorf("%s:%d: integer division by zero", vm.currentSrc, line)
			}
			return Num(math.Floor(an / bn)), nil
		case tokPercent:
			if bn == 0 {
				return Nil(), fmt.Errorf("%s:%d: modulo by zero", vm.currentSrc, line)
			}
			return Num(an - math.Floor(an/bn)*bn), nil
		case tokCaret:
			return Num(math.Pow(an, bn)), nil
		}
	}
	return Nil(), fmt.Errorf("%s:%d: unsupported binary operator", vm.currentSrc, line)
}

func (vm *VM) getIndex(obj, key Value, line int) (Value, error) {
	switch obj.Kind {
	case KindTable:
		if v := obj.T.Get(key); !v.IsNil() {
			return v, nil
		}
		if obj.T.Meta != nil {
			idx := obj.T.Meta.GetStr("__index")
			if idx.Kind == KindTable {
				return vm.getIndex(idx, key, line)
			}
			if idx.Kind == KindFunc || idx.Kind == KindGoFunc {
				out, err := vm.callValue(idx, []Value{obj, key}, line)
				if err != nil {
					return Nil(), err
				}
				if len(out) > 0 {
					return out[0], nil
				}
			}
		}
		return Nil(), nil
	case KindString:
		if vm.StringMeta != nil && key.Kind == KindString {
			return vm.StringMeta.Get(key), nil
		}
		return Nil(), nil
	case KindUserData:
		if obj.UD == nil {
			return Nil(), fmt.Errorf("%s:%d: attempt to index nil userdata", vm.currentSrc, line)
		}
		if key.Kind == KindString {
			if obj.UD.Methods != nil {
				if m, ok := obj.UD.Methods[key.S]; ok {
					return Native(m), nil
				}
			}
			if obj.UD.GetField != nil {
				if v, ok := obj.UD.GetField(key.S); ok {
					return v, nil
				}
			}
		}
		return Nil(), nil
	default:
		return Nil(), fmt.Errorf("%s:%d: attempt to index a %s value", vm.currentSrc, line, obj.TypeName())
	}
}

func (vm *VM) setIndex(obj, key, val Value, line int) error {
	switch obj.Kind {
	case KindTable:
		if obj.T.Meta != nil && obj.T.Get(key).IsNil() {
			ni := obj.T.Meta.GetStr("__newindex")
			if ni.Kind == KindFunc || ni.Kind == KindGoFunc {
				_, err := vm.callValue(ni, []Value{obj, key, val}, line)
				return err
			}
			if ni.Kind == KindTable {
				return vm.setIndex(ni, key, val, line)
			}
		}
		if err := obj.T.Set(key, val); err != nil {
			return fmt.Errorf("%s:%d: %w", vm.currentSrc, line, err)
		}
		return nil
	case KindUserData:
		if obj.UD != nil && obj.UD.SetField != nil && key.Kind == KindString {
			return obj.UD.SetField(key.S, val)
		}
		return fmt.Errorf("%s:%d: userdata field %q is read-only", vm.currentSrc, line, key.String())
	default:
		return fmt.Errorf("%s:%d: attempt to assign index on a %s value", vm.currentSrc, line, obj.TypeName())
	}
}

func (vm *VM) callValue(fn Value, args []Value, line int) ([]Value, error) {
	if vm.callDepth >= maxCallDepth {
		return nil, fmt.Errorf("%s:%d: stack overflow (max recursion depth %d)", vm.currentSrc, line, maxCallDepth)
	}
	switch fn.Kind {
	case KindGoFunc:
		vm.callDepth++
		defer func() { vm.callDepth-- }()
		return fn.GF(vm, args)
	case KindFunc:
		c := fn.F
		vm.callDepth++
		prevSrc := vm.currentSrc
		if c.Source != "" {
			vm.currentSrc = c.Source
		}
		defer func() {
			vm.currentSrc = prevSrc
			vm.callDepth--
		}()
		callEnv := newEnv(c.Env)
		for i, p := range c.Params {
			if i < len(args) {
				callEnv.declare(p, args[i])
			} else {
				callEnv.declare(p, Nil())
			}
		}
		if c.Vararg {
			if len(args) > len(c.Params) {
				callEnv.vararg = append([]Value(nil), args[len(c.Params):]...)
			} else {
				callEnv.vararg = []Value{}
			}
		}
		err := vm.execBlock(c.Body, callEnv)
		if err != nil {
			var ret returnSignal
			if errors.As(err, &ret) {
				return ret.vals, nil
			}
			if errors.Is(err, errBreak) {
				return nil, fmt.Errorf("%s:%d: break outside loop", vm.currentSrc, c.DefLine)
			}
			return nil, err
		}
		return nil, nil
	case KindTable:
		if fn.T != nil && fn.T.Meta != nil {
			callMeta := fn.T.Meta.GetStr("__call")
			if !callMeta.IsNil() {
				shifted := make([]Value, 0, len(args)+1)
				shifted = append(shifted, fn)
				shifted = append(shifted, args...)
				return vm.callValue(callMeta, shifted, line)
			}
		}
	}
	return nil, fmt.Errorf("%s:%d: attempt to call a %s value", vm.currentSrc, line, fn.TypeName())
}

func ArgStr(args []Value, idx int, def string) string {
	if idx < 0 || idx >= len(args) || args[idx].IsNil() {
		return def
	}
	return args[idx].String()
}

func ArgNum(args []Value, idx int, def float64) float64 {
	if idx < 0 || idx >= len(args) || args[idx].IsNil() {
		return def
	}
	if n, ok := args[idx].AsNumber(); ok {
		return n
	}
	return def
}

func ArgInt(args []Value, idx int, def int64) int64 {
	if idx < 0 || idx >= len(args) || args[idx].IsNil() {
		return def
	}
	if n, ok := args[idx].AsInt(); ok {
		return n
	}
	return def
}

func ArgBool(args []Value, idx int, def bool) bool {
	if idx < 0 || idx >= len(args) || args[idx].IsNil() {
		return def
	}
	return args[idx].Truthy()
}

func FormatValues(args []Value) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.String()
	}
	return strings.Join(parts, "\t")
}
