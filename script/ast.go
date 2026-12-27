//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package script

type Stmt interface {
	stmtLine() int
}

type Expr interface {
	exprLine() int
}

type (
	LocalStmt struct {
		Line  int
		Names []string
		Exprs []Expr
	}

	AssignStmt struct {
		Line    int
		Targets []Expr
		Exprs   []Expr
	}

	CallStmt struct {
		Line int
		Call Expr
	}

	DoStmt struct {
		Line int
		Body []Stmt
	}

	IfBranch struct {
		Cond Expr
		Body []Stmt
	}

	IfStmt struct {
		Line     int
		Branches []IfBranch
		ElseBody []Stmt
	}

	WhileStmt struct {
		Line int
		Cond Expr
		Body []Stmt
	}

	RepeatStmt struct {
		Line int
		Body []Stmt
		Cond Expr
	}

	ForNumStmt struct {
		Line  int
		Var   string
		Start Expr
		Limit Expr
		Step  Expr
		Body  []Stmt
	}

	ForInStmt struct {
		Line  int
		Vars  []string
		Exprs []Expr
		Body  []Stmt
	}

	BreakStmt struct {
		Line int
	}

	ReturnStmt struct {
		Line  int
		Exprs []Expr
	}
)

func (s *LocalStmt) stmtLine() int  { return s.Line }
func (s *AssignStmt) stmtLine() int { return s.Line }
func (s *CallStmt) stmtLine() int   { return s.Line }
func (s *DoStmt) stmtLine() int     { return s.Line }
func (s *IfStmt) stmtLine() int     { return s.Line }
func (s *WhileStmt) stmtLine() int  { return s.Line }
func (s *RepeatStmt) stmtLine() int { return s.Line }
func (s *ForNumStmt) stmtLine() int { return s.Line }
func (s *ForInStmt) stmtLine() int  { return s.Line }
func (s *BreakStmt) stmtLine() int  { return s.Line }
func (s *ReturnStmt) stmtLine() int { return s.Line }

type (
	NilExpr struct {
		Line int
	}

	BoolExpr struct {
		Line int
		Val  bool
	}

	NumberExpr struct {
		Line int
		Val  float64
	}

	StringExpr struct {
		Line int
		Val  string
	}

	VarargExpr struct {
		Line int
	}

	IdentExpr struct {
		Line int
		Name string
	}

	UnaryExpr struct {
		Line int
		Op   tokenKind
		X    Expr
	}

	BinaryExpr struct {
		Line  int
		Op    tokenKind
		Left  Expr
		Right Expr
	}

	TableField struct {
		Key Expr
		Val Expr
	}

	TableExpr struct {
		Line   int
		Fields []TableField
	}

	FuncExpr struct {
		Line   int
		Name   string
		Params []string
		Vararg bool
		Body   []Stmt
	}

	IndexExpr struct {
		Line   int
		Object Expr
		Key    Expr
	}

	CallExpr struct {
		Line int
		Fn   Expr
		Args []Expr
	}

	MethodCallExpr struct {
		Line   int
		Object Expr
		Method string
		Args   []Expr
	}
)

func (e *NilExpr) exprLine() int        { return e.Line }
func (e *BoolExpr) exprLine() int       { return e.Line }
func (e *NumberExpr) exprLine() int     { return e.Line }
func (e *StringExpr) exprLine() int     { return e.Line }
func (e *VarargExpr) exprLine() int     { return e.Line }
func (e *IdentExpr) exprLine() int      { return e.Line }
func (e *UnaryExpr) exprLine() int      { return e.Line }
func (e *BinaryExpr) exprLine() int     { return e.Line }
func (e *TableExpr) exprLine() int      { return e.Line }
func (e *FuncExpr) exprLine() int       { return e.Line }
func (e *IndexExpr) exprLine() int      { return e.Line }
func (e *CallExpr) exprLine() int       { return e.Line }
func (e *MethodCallExpr) exprLine() int { return e.Line }
