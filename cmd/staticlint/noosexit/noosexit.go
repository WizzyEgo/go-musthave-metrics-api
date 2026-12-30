package noosexit

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports direct os.Exit calls inside main of package main.
var Analyzer = &analysis.Analyzer{
	Name: "noosexit",
	Doc:  "запрещает прямой вызов os.Exit в функции main пакета main",
	Run:  run,
	Requires: []*analysis.Analyzer{
		inspect.Analyzer,
	},
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() != "main" {
		return nil, nil
	}

	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		fn := n.(*ast.FuncDecl)
		if fn.Recv != nil || fn.Name.Name != "main" || fn.Body == nil {
			return
		}

		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			if isGeneratedFile(pass, call.Pos()) {
				return true
			}
			if isOSExit(pass, call) {
				pass.Reportf(call.Pos(), "прямой вызов os.Exit в функции main пакета main запрещён")
			}
			return true
		})
	})

	return nil, nil
}

func isOSExit(pass *analysis.Pass, call *ast.CallExpr) bool {
	ident := calleeIdent(call.Fun)
	if ident == nil {
		return false
	}

	obj := pass.TypesInfo.Uses[ident]
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil {
		return false
	}
	return fn.Pkg().Path() == "os" && fn.Name() == "Exit"
}

func isGeneratedFile(pass *analysis.Pass, pos token.Pos) bool {
	tokFile := pass.Fset.File(pos)
	if tokFile == nil {
		return false
	}

	name := tokFile.Name()
	base := filepath.Base(name)
	if base == "_testmain.go" || strings.HasSuffix(filepath.ToSlash(name), "/_testmain.go") {
		return true
	}

	for _, file := range pass.Files {
		if pass.Fset.File(file.Pos()) == tokFile {
			return ast.IsGenerated(file)
		}
	}
	return false
}

func calleeIdent(fun ast.Expr) *ast.Ident {
	switch expr := fun.(type) {
	case *ast.SelectorExpr:
		return expr.Sel
	case *ast.Ident:
		return expr
	default:
		return nil
	}
}
