package checks

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	config "github.com/tommy-muehle/go-mnd/v2/config"
)

const ConditionCheck = "condition"

type ConditionAnalyzer struct {
	pass   *analysis.Pass
	config *config.Config
}

func NewConditionAnalyzer(pass *analysis.Pass, config *config.Config) *ConditionAnalyzer {
	return &ConditionAnalyzer{
		pass:   pass,
		config: config,
	}
}

func (a *ConditionAnalyzer) NodeFilter() []ast.Node {
	return []ast.Node{
		(*ast.IfStmt)(nil),
	}
}

func (a *ConditionAnalyzer) Check(n ast.Node) {
	stmt := n.(*ast.IfStmt)
	if init, ok := stmt.Init.(*ast.AssignStmt); ok {
		for _, rhs := range init.Rhs {
			a.checkLiteral(rhs)
		}
	}

	if expr, ok := stmt.Cond.(*ast.BinaryExpr); ok {
		a.checkLiteral(expr.X)
		a.checkLiteral(expr.Y)
	}
}

func (a *ConditionAnalyzer) checkLiteral(expr ast.Expr) {
	if lit, ok := expr.(*ast.BasicLit); ok && a.isMagicNumber(lit) {
		a.pass.Reportf(lit.Pos(), reportMsg, lit.Value, ConditionCheck)
	}
}

func (a *ConditionAnalyzer) isMagicNumber(l *ast.BasicLit) bool {
	return (l.Kind == token.FLOAT || l.Kind == token.INT) && !a.config.IsIgnoredNumber(l.Value)
}
