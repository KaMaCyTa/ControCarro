//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package script

import "fmt"

type parser struct {
	name   string
	tokens []token
	pos    int
}

func Parse(name, src string) ([]Stmt, error) {
	toks, err := tokenize(name, src)
	if err != nil {
		return nil, err
	}
	p := &parser{name: name, tokens: toks}
	stmts, err := p.parseBlock(tokEOF)
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokEOF {
		t := p.peek()
		return nil, fmt.Errorf("%s:%d: unexpected token %q", p.name, t.line, t.lit)
	}
	return stmts, nil
}

func (p *parser) peek() token {
	if p.pos >= len(p.tokens) {
		return token{kind: tokEOF}
	}
	return p.tokens[p.pos]
}

func (p *parser) peekAt(off int) token {
	i := p.pos + off
	if i < 0 || i >= len(p.tokens) {
		return token{kind: tokEOF}
	}
	return p.tokens[i]
}

func (p *parser) next() token {
	t := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return t
}

func (p *parser) expect(k tokenKind, desc string) (token, error) {
	t := p.peek()
	if t.kind != k {
		got := t.lit
		if t.kind == tokEOF {
			got = "<eof>"
		}
		return token{}, fmt.Errorf("%s:%d: expected %s, got %q", p.name, t.line, desc, got)
	}
	p.pos++
	return t, nil
}

func isBlockStop(k tokenKind, stops ...tokenKind) bool {
	if k == tokEOF {
		return true
	}
	for _, s := range stops {
		if k == s {
			return true
		}
	}
	return false
}

func (p *parser) parseBlock(stops ...tokenKind) ([]Stmt, error) {
	var stmts []Stmt
	for !isBlockStop(p.peek().kind, stops...) {
		if p.peek().kind == tokSemi {
			p.next()
			continue
		}
		st, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, st)
		if _, isRet := st.(*ReturnStmt); isRet {
			if p.peek().kind == tokSemi {
				p.next()
			}
			break
		}
	}
	return stmts, nil
}

func (p *parser) parseStmt() (Stmt, error) {
	t := p.peek()
	switch t.kind {
	case tokLocal:
		return p.parseLocalStmt()
	case tokIf:
		return p.parseIfStmt()
	case tokWhile:
		return p.parseWhileStmt()
	case tokRepeat:
		return p.parseRepeatStmt()
	case tokFor:
		return p.parseForStmt()
	case tokDo:
		p.next()
		body, err := p.parseBlock(tokEnd)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokEnd, "'end'"); err != nil {
			return nil, err
		}
		return &DoStmt{Line: t.line, Body: body}, nil
	case tokFunction:
		return p.parseFuncDeclStmt()
	case tokBreak:
		p.next()
		return &BreakStmt{Line: t.line}, nil
	case tokReturn:
		return p.parseReturnStmt()
	default:
		return p.parseExprOrAssignStmt()
	}
}

func (p *parser) parseLocalStmt() (Stmt, error) {
	start := p.next()
	if p.peek().kind == tokFunction {
		p.next()
		nameTok, err := p.expect(tokIdent, "function name")
		if err != nil {
			return nil, err
		}
		fn, err := p.parseFuncBody(nameTok.lit, start.line, false)
		if err != nil {
			return nil, err
		}

		return &LocalStmt{
			Line:  start.line,
			Names: []string{nameTok.lit},
			Exprs: []Expr{fn},
		}, nil
	}

	first, err := p.expect(tokIdent, "variable name")
	if err != nil {
		return nil, err
	}
	names := []string{first.lit}
	for p.peek().kind == tokComma {
		p.next()
		nt, err := p.expect(tokIdent, "variable name")
		if err != nil {
			return nil, err
		}
		names = append(names, nt.lit)
	}
	var exprs []Expr
	if p.peek().kind == tokAssign {
		p.next()
		exprs, err = p.parseExprList()
		if err != nil {
			return nil, err
		}
	}
	return &LocalStmt{Line: start.line, Names: names, Exprs: exprs}, nil
}

func (p *parser) parseFuncDeclStmt() (Stmt, error) {
	start := p.next()
	first, err := p.expect(tokIdent, "function name")
	if err != nil {
		return nil, err
	}
	var target Expr = &IdentExpr{Line: first.line, Name: first.lit}
	fullName := first.lit
	for p.peek().kind == tokDot {
		p.next()
		field, err := p.expect(tokIdent, "field name")
		if err != nil {
			return nil, err
		}
		target = &IndexExpr{Line: field.line, Object: target, Key: &StringExpr{Line: field.line, Val: field.lit}}
		fullName += "." + field.lit
	}
	isMethod := false
	if p.peek().kind == tokColon {
		p.next()
		method, err := p.expect(tokIdent, "method name")
		if err != nil {
			return nil, err
		}
		target = &IndexExpr{Line: method.line, Object: target, Key: &StringExpr{Line: method.line, Val: method.lit}}
		fullName += ":" + method.lit
		isMethod = true
	}
	fn, err := p.parseFuncBody(fullName, start.line, isMethod)
	if err != nil {
		return nil, err
	}
	return &AssignStmt{
		Line:    start.line,
		Targets: []Expr{target},
		Exprs:   []Expr{fn},
	}, nil
}

func (p *parser) parseFuncBody(name string, line int, implicitSelf bool) (*FuncExpr, error) {
	if _, err := p.expect(tokLParen, "'('"); err != nil {
		return nil, err
	}
	var params []string
	if implicitSelf {
		params = append(params, "self")
	}
	vararg := false
	if p.peek().kind != tokRParen {
		for {
			if p.peek().kind == tokDots {
				p.next()
				vararg = true
				break
			}
			pt, err := p.expect(tokIdent, "parameter name")
			if err != nil {
				return nil, err
			}
			params = append(params, pt.lit)
			if p.peek().kind != tokComma {
				break
			}
			p.next()
		}
	}
	if _, err := p.expect(tokRParen, "')'"); err != nil {
		return nil, err
	}
	body, err := p.parseBlock(tokEnd)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokEnd, "'end'"); err != nil {
		return nil, err
	}
	return &FuncExpr{
		Line:   line,
		Name:   name,
		Params: params,
		Vararg: vararg,
		Body:   body,
	}, nil
}

func (p *parser) parseIfStmt() (Stmt, error) {
	start := p.next()
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokThen, "'then'"); err != nil {
		return nil, err
	}
	body, err := p.parseBlock(tokElseif, tokElse, tokEnd)
	if err != nil {
		return nil, err
	}
	stmt := &IfStmt{
		Line:     start.line,
		Branches: []IfBranch{{Cond: cond, Body: body}},
	}
	for p.peek().kind == tokElseif {
		p.next()
		c, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokThen, "'then'"); err != nil {
			return nil, err
		}
		b, err := p.parseBlock(tokElseif, tokElse, tokEnd)
		if err != nil {
			return nil, err
		}
		stmt.Branches = append(stmt.Branches, IfBranch{Cond: c, Body: b})
	}
	if p.peek().kind == tokElse {
		p.next()
		eb, err := p.parseBlock(tokEnd)
		if err != nil {
			return nil, err
		}
		stmt.ElseBody = eb
	}
	if _, err := p.expect(tokEnd, "'end'"); err != nil {
		return nil, err
	}
	return stmt, nil
}

func (p *parser) parseWhileStmt() (Stmt, error) {
	start := p.next()
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokDo, "'do'"); err != nil {
		return nil, err
	}
	body, err := p.parseBlock(tokEnd)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokEnd, "'end'"); err != nil {
		return nil, err
	}
	return &WhileStmt{Line: start.line, Cond: cond, Body: body}, nil
}

func (p *parser) parseRepeatStmt() (Stmt, error) {
	start := p.next()
	body, err := p.parseBlock(tokUntil)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokUntil, "'until'"); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	return &RepeatStmt{Line: start.line, Body: body, Cond: cond}, nil
}

func (p *parser) parseForStmt() (Stmt, error) {
	start := p.next()
	first, err := p.expect(tokIdent, "loop variable")
	if err != nil {
		return nil, err
	}
	if p.peek().kind == tokAssign {
		p.next()
		initExpr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokComma, "','"); err != nil {
			return nil, err
		}
		limitExpr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		var stepExpr Expr
		if p.peek().kind == tokComma {
			p.next()
			stepExpr, err = p.parseExpr()
			if err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(tokDo, "'do'"); err != nil {
			return nil, err
		}
		body, err := p.parseBlock(tokEnd)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokEnd, "'end'"); err != nil {
			return nil, err
		}
		return &ForNumStmt{
			Line:  start.line,
			Var:   first.lit,
			Start: initExpr,
			Limit: limitExpr,
			Step:  stepExpr,
			Body:  body,
		}, nil
	}

	vars := []string{first.lit}
	for p.peek().kind == tokComma {
		p.next()
		vt, err := p.expect(tokIdent, "loop variable")
		if err != nil {
			return nil, err
		}
		vars = append(vars, vt.lit)
	}
	if _, err := p.expect(tokIn, "'in'"); err != nil {
		return nil, err
	}
	exprs, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokDo, "'do'"); err != nil {
		return nil, err
	}
	body, err := p.parseBlock(tokEnd)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(tokEnd, "'end'"); err != nil {
		return nil, err
	}
	return &ForInStmt{Line: start.line, Vars: vars, Exprs: exprs, Body: body}, nil
}

func (p *parser) parseReturnStmt() (Stmt, error) {
	start := p.next()
	if isBlockStop(p.peek().kind, tokEnd, tokElse, tokElseif, tokUntil, tokSemi) {
		return &ReturnStmt{Line: start.line}, nil
	}
	exprs, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	return &ReturnStmt{Line: start.line, Exprs: exprs}, nil
}

func isAssignable(e Expr) bool {
	switch e.(type) {
	case *IdentExpr, *IndexExpr:
		return true
	default:
		return false
	}
}

func isCall(e Expr) bool {
	switch e.(type) {
	case *CallExpr, *MethodCallExpr:
		return true
	default:
		return false
	}
}

func (p *parser) parseExprOrAssignStmt() (Stmt, error) {
	line := p.peek().line
	first, err := p.parseSuffixedExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind == tokComma || p.peek().kind == tokAssign {
		if !isAssignable(first) {
			return nil, fmt.Errorf("%s:%d: invalid assignment target", p.name, line)
		}
		targets := []Expr{first}
		for p.peek().kind == tokComma {
			p.next()
			nextTarget, err := p.parseSuffixedExpr()
			if err != nil {
				return nil, err
			}
			if !isAssignable(nextTarget) {
				return nil, fmt.Errorf("%s:%d: invalid assignment target", p.name, nextTarget.exprLine())
			}
			targets = append(targets, nextTarget)
		}
		if _, err := p.expect(tokAssign, "'='"); err != nil {
			return nil, err
		}
		exprs, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		return &AssignStmt{Line: line, Targets: targets, Exprs: exprs}, nil
	}
	if !isCall(first) {
		return nil, fmt.Errorf("%s:%d: expected function call or assignment", p.name, line)
	}
	return &CallStmt{Line: line, Call: first}, nil
}

func (p *parser) parseExprList() ([]Expr, error) {
	first, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	list := []Expr{first}
	for p.peek().kind == tokComma {
		p.next()
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, nil
}

func (p *parser) parseExpr() (Expr, error) {
	return p.parseSubExpr(0)
}

func binPrec(k tokenKind) (left, right int) {
	switch k {
	case tokOr:
		return 1, 1
	case tokAnd:
		return 2, 2
	case tokLt, tokGt, tokLe, tokGe, tokNeq, tokEq:
		return 3, 3
	case tokConcat:
		return 5, 4
	case tokPlus, tokMinus:
		return 6, 6
	case tokStar, tokSlash, tokIntDiv, tokPercent:
		return 7, 7
	case tokCaret:
		return 10, 9
	default:
		return 0, 0
	}
}

func (p *parser) parseSubExpr(minPrec int) (Expr, error) {
	var left Expr
	var err error
	t := p.peek()
	if t.kind == tokMinus || t.kind == tokNot || t.kind == tokHash {
		p.next()
		operand, err := p.parseSubExpr(8)
		if err != nil {
			return nil, err
		}
		left = &UnaryExpr{Line: t.line, Op: t.kind, X: operand}
	} else {
		left, err = p.parseSimpleExpr()
		if err != nil {
			return nil, err
		}
	}

	for {
		op := p.peek()
		lPrec, rPrec := binPrec(op.kind)
		if lPrec == 0 || lPrec <= minPrec {
			break
		}
		p.next()
		right, err := p.parseSubExpr(rPrec)
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Line: op.line, Op: op.kind, Left: left, Right: right}
	}
	return left, nil
}

func (p *parser) parseSimpleExpr() (Expr, error) {
	t := p.peek()
	switch t.kind {
	case tokNil:
		p.next()
		return &NilExpr{Line: t.line}, nil
	case tokTrue:
		p.next()
		return &BoolExpr{Line: t.line, Val: true}, nil
	case tokFalse:
		p.next()
		return &BoolExpr{Line: t.line, Val: false}, nil
	case tokNumber:
		p.next()
		return &NumberExpr{Line: t.line, Val: t.num}, nil
	case tokString:
		p.next()
		return &StringExpr{Line: t.line, Val: t.lit}, nil
	case tokDots:
		p.next()
		return &VarargExpr{Line: t.line}, nil
	case tokLBrace:
		return p.parseTableExpr()
	case tokFunction:
		p.next()
		return p.parseFuncBody("<anonymous>", t.line, false)
	default:
		return p.parseSuffixedExpr()
	}
}

func (p *parser) parseSuffixedExpr() (Expr, error) {
	t := p.peek()
	var expr Expr
	switch t.kind {
	case tokIdent:
		p.next()
		expr = &IdentExpr{Line: t.line, Name: t.lit}
	case tokLParen:
		p.next()
		inner, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen, "')'"); err != nil {
			return nil, err
		}
		expr = inner
	default:
		return nil, fmt.Errorf("%s:%d: unexpected token %q in expression", p.name, t.line, t.lit)
	}

	for {
		nt := p.peek()
		switch nt.kind {
		case tokDot:
			p.next()
			field, err := p.expect(tokIdent, "field name")
			if err != nil {
				return nil, err
			}
			expr = &IndexExpr{Line: field.line, Object: expr, Key: &StringExpr{Line: field.line, Val: field.lit}}
		case tokLBracket:
			p.next()
			key, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(tokRBracket, "']'"); err != nil {
				return nil, err
			}
			expr = &IndexExpr{Line: nt.line, Object: expr, Key: key}
		case tokColon:
			p.next()
			method, err := p.expect(tokIdent, "method name")
			if err != nil {
				return nil, err
			}
			args, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			expr = &MethodCallExpr{Line: method.line, Object: expr, Method: method.lit, Args: args}
		case tokLParen, tokString, tokLBrace:
			args, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			expr = &CallExpr{Line: nt.line, Fn: expr, Args: args}
		default:
			return expr, nil
		}
	}
}

func (p *parser) parseCallArgs() ([]Expr, error) {
	t := p.peek()
	switch t.kind {
	case tokLParen:
		p.next()
		var args []Expr
		if p.peek().kind != tokRParen {
			var err error
			args, err = p.parseExprList()
			if err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(tokRParen, "')'"); err != nil {
			return nil, err
		}
		return args, nil
	case tokString:
		p.next()
		return []Expr{&StringExpr{Line: t.line, Val: t.lit}}, nil
	case tokLBrace:
		tbl, err := p.parseTableExpr()
		if err != nil {
			return nil, err
		}
		return []Expr{tbl}, nil
	default:
		return nil, fmt.Errorf("%s:%d: expected function arguments, got %q", p.name, t.line, t.lit)
	}
}

func (p *parser) parseTableExpr() (Expr, error) {
	start := p.next()
	var fields []TableField
	for p.peek().kind != tokRBrace && p.peek().kind != tokEOF {
		if p.peek().kind == tokLBracket {
			p.next()
			k, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(tokRBracket, "']'"); err != nil {
				return nil, err
			}
			if _, err := p.expect(tokAssign, "'='"); err != nil {
				return nil, err
			}
			v, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			fields = append(fields, TableField{Key: k, Val: v})
		} else if p.peek().kind == tokIdent && p.peekAt(1).kind == tokAssign {
			kTok := p.next()
			p.next()
			v, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			fields = append(fields, TableField{Key: &StringExpr{Line: kTok.line, Val: kTok.lit}, Val: v})
		} else {
			v, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			fields = append(fields, TableField{Val: v})
		}
		if p.peek().kind == tokComma || p.peek().kind == tokSemi {
			p.next()
		} else {
			break
		}
	}
	if _, err := p.expect(tokRBrace, "'}'"); err != nil {
		return nil, err
	}
	return &TableExpr{Line: start.line, Fields: fields}, nil
}
