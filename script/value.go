//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package script

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type Kind uint8

const (
	KindNil Kind = iota
	KindBool
	KindNumber
	KindString
	KindTable
	KindFunc
	KindGoFunc
	KindUserData
)

func (k Kind) String() string {
	switch k {
	case KindNil:
		return "nil"
	case KindBool:
		return "boolean"
	case KindNumber:
		return "number"
	case KindString:
		return "string"
	case KindTable:
		return "table"
	case KindFunc, KindGoFunc:
		return "function"
	case KindUserData:
		return "userdata"
	default:
		return "nil"
	}
}

type GoFunc func(vm *VM, args []Value) ([]Value, error)

type UserData struct {
	TypeName string
	Raw      interface{}
	Methods  map[string]GoFunc
	GetField func(name string) (Value, bool)
	SetField func(name string, val Value) error
	ToString func() string
}

type Closure struct {
	Name    string
	Params  []string
	Vararg  bool
	Body    []Stmt
	Env     *env
	Source  string
	DefLine int
}

type Value struct {
	Kind Kind
	B    bool
	N    float64
	S    string
	T    *Table
	F    *Closure
	GF   GoFunc
	UD   *UserData
}

func Nil() Value              { return Value{Kind: KindNil} }
func Bool(b bool) Value       { return Value{Kind: KindBool, B: b} }
func Num(n float64) Value     { return Value{Kind: KindNumber, N: n} }
func Int(n int64) Value       { return Value{Kind: KindNumber, N: float64(n)} }
func Str(s string) Value      { return Value{Kind: KindString, S: s} }
func Tbl(t *Table) Value      { return Value{Kind: KindTable, T: t} }
func Func(fn *Closure) Value  { return Value{Kind: KindFunc, F: fn} }
func Native(fn GoFunc) Value  { return Value{Kind: KindGoFunc, GF: fn} }
func User(ud *UserData) Value { return Value{Kind: KindUserData, UD: ud} }

func (v Value) IsNil() bool      { return v.Kind == KindNil }
func (v Value) Truthy() bool     { return v.Kind != KindNil && (v.Kind != KindBool || v.B) }
func (v Value) TypeName() string { return v.Kind.String() }

func (v Value) AsNumber() (float64, bool) {
	switch v.Kind {
	case KindNumber:
		return v.N, true
	case KindString:
		s := strings.TrimSpace(v.S)
		if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
			if iv, err := strconv.ParseInt(s[2:], 16, 64); err == nil {
				return float64(iv), true
			}
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func (v Value) AsInt() (int64, bool) {
	n, ok := v.AsNumber()
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return int64(n), true
}

func (v Value) String() string {
	switch v.Kind {
	case KindNil:
		return "nil"
	case KindBool:
		if v.B {
			return "true"
		}
		return "false"
	case KindNumber:
		if math.IsNaN(v.N) {
			return "nan"
		}
		if math.IsInf(v.N, 1) {
			return "inf"
		}
		if math.IsInf(v.N, -1) {
			return "-inf"
		}
		if v.N == math.Trunc(v.N) && math.Abs(v.N) < 1e15 {
			return strconv.FormatInt(int64(v.N), 10)
		}
		return strconv.FormatFloat(v.N, 'g', 14, 64)
	case KindString:
		return v.S
	case KindTable:
		if v.T == nil {
			return "table: nil"
		}
		return fmt.Sprintf("table: %p", v.T)
	case KindFunc:
		return fmt.Sprintf("function: %p", v.F)
	case KindGoFunc:
		return "function: native"
	case KindUserData:
		if v.UD != nil && v.UD.ToString != nil {
			return v.UD.ToString()
		}
		if v.UD != nil && v.UD.TypeName != "" {
			return v.UD.TypeName
		}
		return "userdata"
	default:
		return "nil"
	}
}

func (v Value) Equal(o Value) bool {
	if v.Kind != o.Kind {
		return false
	}
	switch v.Kind {
	case KindNil:
		return true
	case KindBool:
		return v.B == o.B
	case KindNumber:
		return v.N == o.N
	case KindString:
		return v.S == o.S
	case KindTable:
		return v.T == o.T
	case KindFunc:
		return v.F == o.F
	case KindGoFunc:
		return false
	case KindUserData:
		return v.UD == o.UD
	default:
		return false
	}
}

type tableKey struct {
	kind Kind
	b    bool
	n    float64
	s    string
	ptr  interface{}
}

func makeTableKey(v Value) (tableKey, bool) {
	switch v.Kind {
	case KindNil:
		return tableKey{}, false
	case KindBool:
		return tableKey{kind: KindBool, b: v.B}, true
	case KindNumber:
		if math.IsNaN(v.N) {
			return tableKey{}, false
		}
		n := v.N
		if n == 0 {
			n = 0
		}
		return tableKey{kind: KindNumber, n: n}, true
	case KindString:
		return tableKey{kind: KindString, s: v.S}, true
	case KindTable:
		return tableKey{kind: KindTable, ptr: v.T}, true
	case KindFunc:
		return tableKey{kind: KindFunc, ptr: v.F}, true
	case KindUserData:
		return tableKey{kind: KindUserData, ptr: v.UD}, true
	default:
		return tableKey{}, false
	}
}

type Table struct {
	entries   map[tableKey]Value
	order     []tableKey
	keyValues map[tableKey]Value
	Meta      *Table
}

func NewTable() *Table {
	return &Table{
		entries:   make(map[tableKey]Value),
		keyValues: make(map[tableKey]Value),
	}
}

func (t *Table) Get(key Value) Value {
	if t == nil {
		return Nil()
	}
	tk, ok := makeTableKey(key)
	if !ok {
		return Nil()
	}
	if v, exists := t.entries[tk]; exists {
		return v
	}
	return Nil()
}

func (t *Table) GetStr(key string) Value {
	return t.Get(Str(key))
}

func (t *Table) GetInt(idx int) Value {
	return t.Get(Int(int64(idx)))
}

func (t *Table) Set(key, val Value) error {
	if t == nil {
		return fmt.Errorf("attempt to index a nil table")
	}
	tk, ok := makeTableKey(key)
	if !ok {
		return fmt.Errorf("table index is nil or NaN")
	}
	if val.IsNil() {
		if _, exists := t.entries[tk]; exists {
			delete(t.entries, tk)
			delete(t.keyValues, tk)
			for i, k := range t.order {
				if k == tk {
					t.order = append(t.order[:i], t.order[i+1:]...)
					break
				}
			}
		}
		return nil
	}
	if _, exists := t.entries[tk]; !exists {
		t.order = append(t.order, tk)
		t.keyValues[tk] = key
	}
	t.entries[tk] = val
	return nil
}

func (t *Table) SetStr(key string, val Value) {
	_ = t.Set(Str(key), val)
}

func (t *Table) SetInt(idx int, val Value) {
	_ = t.Set(Int(int64(idx)), val)
}

func (t *Table) Len() int {
	if t == nil {
		return 0
	}
	n := 0
	for {
		if t.GetInt(n + 1).IsNil() {
			return n
		}
		n++
	}
}

func (t *Table) Append(val Value) {
	t.SetInt(t.Len()+1, val)
}

func (t *Table) Next(prevKey Value) (Value, Value, bool) {
	if t == nil || len(t.order) == 0 {
		return Nil(), Nil(), false
	}
	if prevKey.IsNil() {
		k := t.order[0]
		return t.keyValues[k], t.entries[k], true
	}
	ptk, ok := makeTableKey(prevKey)
	if !ok {
		return Nil(), Nil(), false
	}
	for i, k := range t.order {
		if k == ptk {
			if i+1 < len(t.order) {
				nk := t.order[i+1]
				return t.keyValues[nk], t.entries[nk], true
			}
			return Nil(), Nil(), false
		}
	}
	return Nil(), Nil(), false
}

func (t *Table) Keys() []Value {
	if t == nil {
		return nil
	}
	out := make([]Value, 0, len(t.order))
	for _, k := range t.order {
		out = append(out, t.keyValues[k])
	}
	return out
}

func (v Value) ToGo() interface{} {
	switch v.Kind {
	case KindNil:
		return nil
	case KindBool:
		return v.B
	case KindNumber:
		if v.N == math.Trunc(v.N) && math.Abs(v.N) < 1e15 {
			return int64(v.N)
		}
		return v.N
	case KindString:
		return v.S
	case KindTable:
		if v.T == nil {
			return map[string]interface{}{}
		}
		seqLen := v.T.Len()
		if seqLen > 0 && seqLen == len(v.T.entries) {
			arr := make([]interface{}, seqLen)
			for i := 1; i <= seqLen; i++ {
				arr[i-1] = v.T.GetInt(i).ToGo()
			}
			return arr
		}
		m := make(map[string]interface{}, len(v.T.entries))
		for _, k := range v.T.order {
			m[v.T.keyValues[k].String()] = v.T.entries[k].ToGo()
		}
		return m
	default:
		return v.String()
	}
}

func FromGo(raw interface{}) Value {
	if raw == nil {
		return Nil()
	}
	switch x := raw.(type) {
	case Value:
		return x
	case bool:
		return Bool(x)
	case int:
		return Int(int64(x))
	case int32:
		return Int(int64(x))
	case int64:
		return Int(x)
	case uint32:
		return Int(int64(x))
	case uint64:
		return Num(float64(x))
	case float32:
		return Num(float64(x))
	case float64:
		return Num(x)
	case string:
		return Str(x)
	case []interface{}:
		t := NewTable()
		for i, item := range x {
			t.SetInt(i+1, FromGo(item))
		}
		return Tbl(t)
	case []string:
		t := NewTable()
		for i, item := range x {
			t.SetInt(i+1, Str(item))
		}
		return Tbl(t)
	case map[string]interface{}:
		t := NewTable()
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			t.SetStr(k, FromGo(x[k]))
		}
		return Tbl(t)
	default:
		return Str(fmt.Sprint(raw))
	}
}
