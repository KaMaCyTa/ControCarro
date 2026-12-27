//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package script

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"
)

func installStdlib(vm *VM) {
	g := vm.Globals
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	bootAt := time.Now()

	g.SetStr("print", Native(func(vm *VM, args []Value) ([]Value, error) {
		line := FormatValues(args)
		if vm.PrintFn != nil {
			vm.PrintFn(line)
		}
		return nil, nil
	}))

	g.SetStr("type", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 {
			return []Value{Str("nil")}, nil
		}
		return []Value{Str(args[0].TypeName())}, nil
	}))

	g.SetStr("tostring", Native(func(vm *VM, args []Value) ([]Value, error) {
		if len(args) == 0 {
			return []Value{Str("nil")}, nil
		}
		v := args[0]
		if v.Kind == KindTable && v.T != nil && v.T.Meta != nil {
			ts := v.T.Meta.GetStr("__tostring")
			if ts.Kind == KindFunc || ts.Kind == KindGoFunc {
				out, err := vm.callValue(ts, []Value{v}, 0)
				if err != nil {
					return nil, err
				}
				if len(out) > 0 {
					return []Value{Str(out[0].String())}, nil
				}
			}
		}
		return []Value{Str(v.String())}, nil
	}))

	g.SetStr("tonumber", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 {
			return []Value{Nil()}, nil
		}
		if len(args) >= 2 && !args[1].IsNil() {
			base, ok := args[1].AsInt()
			if !ok || base < 2 || base > 36 {
				return nil, fmt.Errorf("tonumber: base out of range (2..36)")
			}
			s := strings.TrimSpace(args[0].String())
			iv, err := strconv.ParseInt(s, int(base), 64)
			if err != nil {
				return []Value{Nil()}, nil
			}
			return []Value{Num(float64(iv))}, nil
		}
		if n, ok := args[0].AsNumber(); ok {
			return []Value{Num(n)}, nil
		}
		return []Value{Nil()}, nil
	}))

	nextFn := Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("next: table expected")
		}
		prev := Nil()
		if len(args) > 1 {
			prev = args[1]
		}
		k, v, ok := args[0].T.Next(prev)
		if !ok {
			return []Value{Nil()}, nil
		}
		return []Value{k, v}, nil
	})
	g.SetStr("next", nextFn)

	g.SetStr("pairs", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("pairs: table expected")
		}
		return []Value{nextFn, args[0], Nil()}, nil
	}))

	ipairsNext := Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 2 || args[0].Kind != KindTable {
			return []Value{Nil()}, nil
		}
		idx, _ := args[1].AsInt()
		nextIdx := int(idx) + 1
		v := args[0].T.GetInt(nextIdx)
		if v.IsNil() {
			return []Value{Nil()}, nil
		}
		return []Value{Int(int64(nextIdx)), v}, nil
	})
	g.SetStr("ipairs", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("ipairs: table expected")
		}
		return []Value{ipairsNext, args[0], Int(0)}, nil
	}))

	g.SetStr("select", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 {
			return nil, fmt.Errorf("select: missing index")
		}
		if args[0].Kind == KindString && args[0].S == "#" {
			return []Value{Int(int64(len(args) - 1))}, nil
		}
		idx, ok := args[0].AsInt()
		if !ok {
			return nil, fmt.Errorf("select: number or '#' expected")
		}
		rest := args[1:]
		if idx < 0 {
			idx = int64(len(rest)) + idx + 1
		}
		if idx < 1 || int(idx) > len(rest) {
			return nil, nil
		}
		return rest[idx-1:], nil
	}))

	unpackFn := Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("unpack: table expected")
		}
		t := args[0].T
		i := int(ArgInt(args, 1, 1))
		j := int(ArgInt(args, 2, int64(t.Len())))
		if i > j {
			return nil, nil
		}
		out := make([]Value, 0, j-i+1)
		for k := i; k <= j; k++ {
			out = append(out, t.GetInt(k))
		}
		return out, nil
	})
	g.SetStr("unpack", unpackFn)

	g.SetStr("error", Native(func(_ *VM, args []Value) ([]Value, error) {
		msg := "error"
		if len(args) > 0 {
			msg = args[0].String()
		}
		return nil, fmt.Errorf("%s", msg)
	}))

	g.SetStr("assert", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 || !args[0].Truthy() {
			msg := "assertion failed!"
			if len(args) > 1 && !args[1].IsNil() {
				msg = args[1].String()
			}
			return nil, fmt.Errorf("%s", msg)
		}
		return args, nil
	}))

	g.SetStr("pcall", Native(func(vm *VM, args []Value) ([]Value, error) {
		if len(args) == 0 {
			return []Value{Bool(false), Str("pcall: missing function")}, nil
		}
		out, err := vm.callValue(args[0], args[1:], 0)
		if err != nil {
			return []Value{Bool(false), Str(err.Error())}, nil
		}
		res := make([]Value, 0, len(out)+1)
		res = append(res, Bool(true))
		res = append(res, out...)
		return res, nil
	}))

	g.SetStr("rawget", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 2 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("rawget: table and key expected")
		}
		return []Value{args[0].T.Get(args[1])}, nil
	}))

	g.SetStr("rawset", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 3 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("rawset: table, key, value expected")
		}
		if err := args[0].T.Set(args[1], args[2]); err != nil {
			return nil, err
		}
		return []Value{args[0]}, nil
	}))

	g.SetStr("rawequal", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 2 {
			return []Value{Bool(false)}, nil
		}
		return []Value{Bool(args[0].Equal(args[1]))}, nil
	}))

	g.SetStr("setmetatable", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 2 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("setmetatable: table expected")
		}
		if args[1].IsNil() {
			args[0].T.Meta = nil
		} else if args[1].Kind == KindTable {
			args[0].T.Meta = args[1].T
		} else {
			return nil, fmt.Errorf("setmetatable: metatable must be table or nil")
		}
		return []Value{args[0]}, nil
	}))

	g.SetStr("getmetatable", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 || args[0].Kind != KindTable || args[0].T.Meta == nil {
			return []Value{Nil()}, nil
		}
		return []Value{Tbl(args[0].T.Meta)}, nil
	}))

	g.SetStr("require", Native(func(vm *VM, args []Value) ([]Value, error) {
		mod := ArgStr(args, 0, "")
		if mod == "" {
			return nil, fmt.Errorf("require: module name expected")
		}
		if cached, ok := vm.loadedMods[mod]; ok {
			return []Value{cached}, nil
		}
		if vm.RequireFn == nil {
			return nil, fmt.Errorf("require: module %q not available", mod)
		}
		srcName, src, err := vm.RequireFn(mod)
		if err != nil {
			return nil, err
		}
		stmts, err := Parse(srcName, src)
		if err != nil {
			return nil, err
		}
		out, err := vm.runChunk(srcName, stmts)
		if err != nil {
			return nil, err
		}
		val := Bool(true)
		if len(out) > 0 && !out[0].IsNil() {
			val = out[0]
		}
		vm.loadedMods[mod] = val
		return []Value{val}, nil
	}))

	strLib := NewTable()
	strLib.SetStr("len", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Int(int64(len(ArgStr(args, 0, ""))))}, nil
	}))
	strLib.SetStr("lower", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Str(strings.ToLower(ArgStr(args, 0, "")))}, nil
	}))
	strLib.SetStr("upper", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Str(strings.ToUpper(ArgStr(args, 0, "")))}, nil
	}))
	strLib.SetStr("trim", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Str(strings.TrimSpace(ArgStr(args, 0, "")))}, nil
	}))
	strLib.SetStr("startsWith", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Bool(strings.HasPrefix(ArgStr(args, 0, ""), ArgStr(args, 1, "")))}, nil
	}))
	strLib.SetStr("endsWith", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Bool(strings.HasSuffix(ArgStr(args, 0, ""), ArgStr(args, 1, "")))}, nil
	}))
	strLib.SetStr("replace", Native(func(_ *VM, args []Value) ([]Value, error) {
		n := int(ArgInt(args, 3, -1))
		return []Value{Str(strings.Replace(ArgStr(args, 0, ""), ArgStr(args, 1, ""), ArgStr(args, 2, ""), n))}, nil
	}))
	strLib.SetStr("gsub", Native(func(_ *VM, args []Value) ([]Value, error) {
		s := ArgStr(args, 0, "")
		oldStr := ArgStr(args, 1, "")
		newStr := ArgStr(args, 2, "")
		n := int(ArgInt(args, 3, -1))
		if oldStr == "" {
			return []Value{Str(s), Int(0)}, nil
		}
		count := strings.Count(s, oldStr)
		if n >= 0 && count > n {
			count = n
		}
		return []Value{Str(strings.Replace(s, oldStr, newStr, n)), Int(int64(count))}, nil
	}))
	strLib.SetStr("split", Native(func(_ *VM, args []Value) ([]Value, error) {
		s := ArgStr(args, 0, "")
		sep := ArgStr(args, 1, " ")
		parts := strings.Split(s, sep)
		t := NewTable()
		for i, p := range parts {
			t.SetInt(i+1, Str(p))
		}
		return []Value{Tbl(t)}, nil
	}))
	strLib.SetStr("rep", Native(func(_ *VM, args []Value) ([]Value, error) {
		s := ArgStr(args, 0, "")
		n := int(ArgInt(args, 1, 0))
		sep := ArgStr(args, 2, "")
		if n <= 0 {
			return []Value{Str("")}, nil
		}
		if n > 100000 {
			return nil, fmt.Errorf("string.rep: count too large")
		}
		if sep == "" {
			return []Value{Str(strings.Repeat(s, n))}, nil
		}
		parts := make([]string, n)
		for i := range parts {
			parts[i] = s
		}
		return []Value{Str(strings.Join(parts, sep))}, nil
	}))
	strLib.SetStr("reverse", Native(func(_ *VM, args []Value) ([]Value, error) {
		r := []rune(ArgStr(args, 0, ""))
		for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
			r[i], r[j] = r[j], r[i]
		}
		return []Value{Str(string(r))}, nil
	}))
	strLib.SetStr("sub", Native(func(_ *VM, args []Value) ([]Value, error) {
		s := ArgStr(args, 0, "")
		n := len(s)
		i := int(ArgInt(args, 1, 1))
		j := int(ArgInt(args, 2, int64(n)))
		if i < 0 {
			i = n + i + 1
		}
		if j < 0 {
			j = n + j + 1
		}
		if i < 1 {
			i = 1
		}
		if j > n {
			j = n
		}
		if i > j {
			return []Value{Str("")}, nil
		}
		return []Value{Str(s[i-1 : j])}, nil
	}))
	strLib.SetStr("find", Native(func(_ *VM, args []Value) ([]Value, error) {
		s := ArgStr(args, 0, "")
		needle := ArgStr(args, 1, "")
		initPos := int(ArgInt(args, 2, 1))
		if initPos < 0 {
			initPos = len(s) + initPos + 1
		}
		if initPos < 1 {
			initPos = 1
		}
		if initPos > len(s)+1 {
			return []Value{Nil()}, nil
		}
		idx := strings.Index(s[initPos-1:], needle)
		if idx < 0 {
			return []Value{Nil()}, nil
		}
		start := initPos + idx
		end := start + len(needle) - 1
		return []Value{Int(int64(start)), Int(int64(end))}, nil
	}))
	strLib.SetStr("byte", Native(func(_ *VM, args []Value) ([]Value, error) {
		s := ArgStr(args, 0, "")
		i := int(ArgInt(args, 1, 1))
		j := int(ArgInt(args, 2, int64(i)))
		if i < 0 {
			i = len(s) + i + 1
		}
		if j < 0 {
			j = len(s) + j + 1
		}
		if i < 1 {
			i = 1
		}
		if j > len(s) {
			j = len(s)
		}
		var out []Value
		for k := i; k <= j; k++ {
			out = append(out, Int(int64(s[k-1])))
		}
		return out, nil
	}))
	strLib.SetStr("char", Native(func(_ *VM, args []Value) ([]Value, error) {
		b := make([]byte, 0, len(args))
		for _, a := range args {
			n, _ := a.AsInt()
			b = append(b, byte(n))
		}
		return []Value{Str(string(b))}, nil
	}))
	strLib.SetStr("format", Native(func(_ *VM, args []Value) ([]Value, error) {
		fmtStr := ArgStr(args, 0, "")
		return []Value{Str(luaFormat(fmtStr, args[1:]))}, nil
	}))
	g.SetStr("string", Tbl(strLib))
	vm.StringMeta = strLib

	tblLib := NewTable()
	tblLib.SetStr("insert", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 2 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("table.insert: table and value expected")
		}
		t := args[0].T
		n := t.Len()
		if len(args) == 2 {
			t.SetInt(n+1, args[1])
			return nil, nil
		}
		pos := int(ArgInt(args, 1, int64(n+1)))
		if pos < 1 {
			pos = 1
		}
		if pos > n+1 {
			pos = n + 1
		}
		for i := n; i >= pos; i-- {
			t.SetInt(i+1, t.GetInt(i))
		}
		t.SetInt(pos, args[2])
		return nil, nil
	}))
	tblLib.SetStr("remove", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 1 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("table.remove: table expected")
		}
		t := args[0].T
		n := t.Len()
		if n == 0 {
			return []Value{Nil()}, nil
		}
		pos := int(ArgInt(args, 1, int64(n)))
		if pos < 1 || pos > n {
			return []Value{Nil()}, nil
		}
		removed := t.GetInt(pos)
		for i := pos; i < n; i++ {
			t.SetInt(i, t.GetInt(i+1))
		}
		t.SetInt(n, Nil())
		return []Value{removed}, nil
	}))
	tblLib.SetStr("concat", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 1 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("table.concat: table expected")
		}
		t := args[0].T
		sep := ArgStr(args, 1, "")
		i := int(ArgInt(args, 2, 1))
		j := int(ArgInt(args, 3, int64(t.Len())))
		var parts []string
		for k := i; k <= j; k++ {
			parts = append(parts, t.GetInt(k).String())
		}
		return []Value{Str(strings.Join(parts, sep))}, nil
	}))
	tblLib.SetStr("sort", Native(func(vm *VM, args []Value) ([]Value, error) {
		if len(args) < 1 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("table.sort: table expected")
		}
		t := args[0].T
		n := t.Len()
		items := make([]Value, n)
		for i := 0; i < n; i++ {
			items[i] = t.GetInt(i + 1)
		}
		var sortErr error
		var cmp Value
		if len(args) >= 2 && !args[1].IsNil() {
			cmp = args[1]
		}
		sort.SliceStable(items, func(i, j int) bool {
			if sortErr != nil {
				return false
			}
			if !cmp.IsNil() {
				out, err := vm.callValue(cmp, []Value{items[i], items[j]}, 0)
				if err != nil {
					sortErr = err
					return false
				}
				return len(out) > 0 && out[0].Truthy()
			}
			res, err := vm.evalBinary(tokLt, items[i], items[j], 0)
			if err != nil {
				sortErr = err
				return false
			}
			return res.Truthy()
		})
		if sortErr != nil {
			return nil, sortErr
		}
		for i, v := range items {
			t.SetInt(i+1, v)
		}
		return nil, nil
	}))
	tblLib.SetStr("unpack", unpackFn)
	tblLib.SetStr("pack", Native(func(_ *VM, args []Value) ([]Value, error) {
		t := NewTable()
		for i, v := range args {
			t.SetInt(i+1, v)
		}
		t.SetStr("n", Int(int64(len(args))))
		return []Value{Tbl(t)}, nil
	}))
	tblLib.SetStr("keys", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 1 || args[0].Kind != KindTable {
			return nil, fmt.Errorf("table.keys: table expected")
		}
		out := NewTable()
		for i, k := range args[0].T.Keys() {
			out.SetInt(i+1, k)
		}
		return []Value{Tbl(out)}, nil
	}))
	tblLib.SetStr("contains", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) < 2 || args[0].Kind != KindTable {
			return []Value{Bool(false)}, nil
		}
		t := args[0].T
		for _, k := range t.order {
			if t.entries[k].Equal(args[1]) {
				return []Value{Bool(true)}, nil
			}
		}
		return []Value{Bool(false)}, nil
	}))
	g.SetStr("table", Tbl(tblLib))

	mathLib := NewTable()
	mathLib.SetStr("pi", Num(math.Pi))
	mathLib.SetStr("huge", Num(math.Inf(1)))
	mathLib.SetStr("abs", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Abs(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("floor", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Floor(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("ceil", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Ceil(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("round", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Round(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("sqrt", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Sqrt(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("pow", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Num(math.Pow(ArgNum(args, 0, 0), ArgNum(args, 1, 1)))}, nil
	}))
	mathLib.SetStr("sin", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Sin(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("cos", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Cos(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("tan", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Tan(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("atan2", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Num(math.Atan2(ArgNum(args, 0, 0), ArgNum(args, 1, 1)))}, nil
	}))
	mathLib.SetStr("deg", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Num(ArgNum(args, 0, 0) * 180 / math.Pi)}, nil
	}))
	mathLib.SetStr("rad", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Num(ArgNum(args, 0, 0) * math.Pi / 180)}, nil
	}))
	mathLib.SetStr("log", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Log(ArgNum(args, 0, 1)))}, nil }))
	mathLib.SetStr("exp", Native(func(_ *VM, args []Value) ([]Value, error) { return []Value{Num(math.Exp(ArgNum(args, 0, 0)))}, nil }))
	mathLib.SetStr("fmod", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Num(math.Mod(ArgNum(args, 0, 0), ArgNum(args, 1, 1)))}, nil
	}))
	mathLib.SetStr("clamp", Native(func(_ *VM, args []Value) ([]Value, error) {
		v, lo, hi := ArgNum(args, 0, 0), ArgNum(args, 1, 0), ArgNum(args, 2, 1)
		if v < lo {
			v = lo
		}
		if v > hi {
			v = hi
		}
		return []Value{Num(v)}, nil
	}))
	mathLib.SetStr("min", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 {
			return []Value{Nil()}, nil
		}
		best := ArgNum(args, 0, 0)
		for i := 1; i < len(args); i++ {
			if n := ArgNum(args, i, best); n < best {
				best = n
			}
		}
		return []Value{Num(best)}, nil
	}))
	mathLib.SetStr("max", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 {
			return []Value{Nil()}, nil
		}
		best := ArgNum(args, 0, 0)
		for i := 1; i < len(args); i++ {
			if n := ArgNum(args, i, best); n > best {
				best = n
			}
		}
		return []Value{Num(best)}, nil
	}))
	mathLib.SetStr("random", Native(func(_ *VM, args []Value) ([]Value, error) {
		switch len(args) {
		case 0:
			return []Value{Num(rng.Float64())}, nil
		case 1:
			hi := ArgInt(args, 0, 1)
			if hi < 1 {
				return nil, fmt.Errorf("math.random: upper bound must be >= 1")
			}
			return []Value{Int(rng.Int63n(hi) + 1)}, nil
		default:
			lo := ArgInt(args, 0, 1)
			hi := ArgInt(args, 1, lo)
			if hi < lo {
				return nil, fmt.Errorf("math.random: empty interval")
			}
			return []Value{Int(rng.Int63n(hi-lo+1) + lo)}, nil
		}
	}))
	mathLib.SetStr("randomseed", Native(func(_ *VM, args []Value) ([]Value, error) {
		rng.Seed(ArgInt(args, 0, time.Now().UnixNano()))
		return nil, nil
	}))
	g.SetStr("math", Tbl(mathLib))

	osLib := NewTable()
	osLib.SetStr("time", Native(func(_ *VM, _ []Value) ([]Value, error) {
		return []Value{Int(time.Now().Unix())}, nil
	}))
	osLib.SetStr("clock", Native(func(_ *VM, _ []Value) ([]Value, error) {
		return []Value{Num(time.Since(bootAt).Seconds())}, nil
	}))
	osLib.SetStr("difftime", Native(func(_ *VM, args []Value) ([]Value, error) {
		return []Value{Num(ArgNum(args, 0, 0) - ArgNum(args, 1, 0))}, nil
	}))
	osLib.SetStr("date", Native(func(_ *VM, args []Value) ([]Value, error) {
		fmtSpec := ArgStr(args, 0, "%Y-%m-%d %H:%M:%S")
		now := time.Now()
		if len(args) >= 2 && !args[1].IsNil() {
			now = time.Unix(ArgInt(args, 1, now.Unix()), 0)
		}
		repl := strings.NewReplacer(
			"%Y", now.Format("2006"),
			"%m", now.Format("01"),
			"%d", now.Format("02"),
			"%H", now.Format("15"),
			"%M", now.Format("04"),
			"%S", now.Format("05"),
		)
		return []Value{Str(repl.Replace(fmtSpec))}, nil
	}))
	g.SetStr("os", Tbl(osLib))

	jsonLib := NewTable()
	jsonLib.SetStr("encode", Native(func(_ *VM, args []Value) ([]Value, error) {
		if len(args) == 0 {
			return []Value{Str("null")}, nil
		}
		raw, err := json.Marshal(args[0].ToGo())
		if err != nil {
			return nil, err
		}
		return []Value{Str(string(raw))}, nil
	}))
	jsonLib.SetStr("decode", Native(func(_ *VM, args []Value) ([]Value, error) {
		raw := ArgStr(args, 0, "")
		var parsed interface{}
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			return []Value{Nil(), Str(err.Error())}, nil
		}
		return []Value{FromGo(parsed)}, nil
	}))
	g.SetStr("json", Tbl(jsonLib))
}

func luaFormat(format string, args []Value) string {
	var b strings.Builder
	argIdx := 0
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			b.WriteByte(format[i])
			continue
		}
		if i+1 < len(format) && format[i+1] == '%' {
			b.WriteByte('%')
			i++
			continue
		}
		start := i
		i++
		for i < len(format) && strings.ContainsRune("-+ #0123456789.", rune(format[i])) {
			i++
		}
		if i >= len(format) {
			b.WriteString(format[start:])
			break
		}
		verb := format[i]
		spec := format[start : i+1]
		val := Nil()
		if argIdx < len(args) {
			val = args[argIdx]
			argIdx++
		}
		switch verb {
		case 's':
			b.WriteString(fmt.Sprintf(spec, val.String()))
		case 'q':
			b.WriteString(strconv.Quote(val.String()))
		case 'd', 'i', 'u', 'x', 'X', 'o':
			n, _ := val.AsInt()
			if verb == 'i' || verb == 'u' {
				spec = spec[:len(spec)-1] + "d"
			}
			b.WriteString(fmt.Sprintf(spec, n))
		case 'f', 'e', 'E', 'g', 'G':
			n, _ := val.AsNumber()
			b.WriteString(fmt.Sprintf(spec, n))
		case 'c':
			n, _ := val.AsInt()
			b.WriteByte(byte(n))
		default:
			b.WriteString(val.String())
		}
	}
	return b.String()
}
