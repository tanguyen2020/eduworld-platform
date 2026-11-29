package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Operation-level check (F001 T055, OQ F020-2, F020-AC-19): the import rule above only knows that a module may import
// modules/<B>/api because it calls *some* operation of B. Here every modcall.Op composite literal of a non-test file is
// read with go/ast; when its Operation is a string literal — directly, or through a helper function/method returning
// modcall.Op whose Operation (and Callee/Caller) is a parameter, called with string literals — the operation must exist
// in specs/openapi/modules/<callee>.internal.v1.yaml and the calling module must be in its x-allowed-callers. The caller
// is the Caller field (literal or package constant) or, when absent, the module owning the file; a literal Caller
// different from the owning module is reported. Under cmd/ the caller is chosen at run time (the restored module of the
// reconcile peers), so only the existence of the operation is checked there. Sites whose operation is not a constant are
// counted as unresolved (runtime enforcement by pkg/modcall, CALLER_NOT_ALLOWED).

// loadOperations reads operationId → x-allowed-callers for every callee spec.
func loadOperations(dir string) (map[string]map[string][]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.internal.v1.yaml"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no internal specs in %s", dir)
	}
	ops := map[string]map[string][]string{}
	for _, f := range files {
		callee := strings.SplitN(filepath.Base(f), ".", 2)[0]
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var doc struct {
			Paths map[string]map[string]struct {
				OperationID string   `yaml:"operationId"`
				Callers     []string `yaml:"x-allowed-callers"`
			} `yaml:"paths"`
		}
		if err := yaml.Unmarshal(b, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		set := map[string][]string{}
		for _, item := range doc.Paths {
			for _, op := range item {
				if op.OperationID != "" {
					set[op.OperationID] = op.Callers
				}
			}
		}
		ops[callee] = set
	}
	return ops, nil
}

// OpStats counts the call sites seen by OperationViolations.
type OpStats struct {
	Checked, Unresolved int
	UnresolvedAt        []string // file:line of the sites whose operation or callee is not a constant
}

// opField is one of Caller, Callee, Operation of a literal: a constant value, a parameter of the enclosing function, or
// unknown.
type opField struct {
	value string
	param int // index of the parameter when ≥ 0
	known bool
}

type opLiteral struct {
	pos                       token.Position
	caller, callee, operation opField
}

// opHelper is a function or method returning modcall.Op built from its parameters.
type opHelper struct {
	recv string // receiver type name, "" for a function
	lit  opLiteral
}

type goFile struct {
	rel  string
	file *ast.File
}

// OperationViolations parses the non-test Go files under root (skipping testdata) and checks every call site.
func OperationViolations(modPath, root string, ops map[string]map[string][]string) ([]string, OpStats, error) {
	fset := token.NewFileSet()
	pkgs := map[string][]goFile{} // directory (relative) → files
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (name == "testdata" || name == "vendor" || name == "node_modules" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		pkgs[filepath.ToSlash(filepath.Dir(rel))] = append(pkgs[filepath.ToSlash(filepath.Dir(rel))], goFile{rel: rel, file: f})
		return nil
	})
	if err != nil {
		return nil, OpStats{}, err
	}
	var out []string
	var st OpStats
	dirs := make([]string, 0, len(pkgs))
	for d := range pkgs {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		v, s := checkPackage(fset, modPath, d, pkgs[d], ops)
		out = append(out, v...)
		st.Checked += s.Checked
		st.Unresolved += s.Unresolved
		st.UnresolvedAt = append(st.UnresolvedAt, s.UnresolvedAt...)
	}
	sort.Strings(out)
	return out, st, nil
}

func checkPackage(fset *token.FileSet, modPath, dir string, files []goFile, ops map[string]map[string][]string) ([]string, OpStats) {
	owner, _ := ownerAndLayer(dir + "/")
	if !strings.HasPrefix(dir, "modules/") {
		owner = ""
	}
	consts := packageStringConsts(files)
	var sites []opLiteral
	helpers := map[string][]opHelper{} // helper name → definitions (one per receiver type)
	type callSite struct {
		pos   token.Position
		name  string
		recv  string // receiver type resolved from the enclosing method, "" when unknown or a plain function call
		sel   bool
		args  []ast.Expr
		scope map[string]string // constants visible at the call (package + enclosing function)
	}
	var calls []callSite
	for _, gf := range files {
		alias := modcallAliases(gf.file, modPath) // empty: no Op literal, the file may still call a helper
		for _, decl := range gf.file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			params := map[string]int{}
			recvName, recvType := "", ""
			scope := consts
			if fn != nil {
				scope = withLocalConsts(consts, fn)
				i := 0
				for _, p := range fn.Type.Params.List {
					if len(p.Names) == 0 {
						i++
						continue
					}
					for _, n := range p.Names {
						params[n.Name] = i
						i++
					}
				}
				if fn.Recv != nil && len(fn.Recv.List) == 1 {
					recvType = typeName(fn.Recv.List[0].Type)
					if len(fn.Recv.List[0].Names) == 1 {
						recvName = fn.Recv.List[0].Names[0].Name
					}
				}
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CompositeLit:
					if !isSelector(x.Type, alias, "Op") {
						return true
					}
					none := opField{param: -1}
					lit := opLiteral{pos: fset.Position(x.Pos()), caller: none, callee: none, operation: none}
					for _, e := range x.Elts {
						kv, ok := e.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						key, _ := kv.Key.(*ast.Ident)
						if key == nil {
							continue
						}
						f := fieldValue(kv.Value, scope, params)
						switch key.Name {
						case "Caller":
							lit.caller = f
						case "Callee":
							lit.callee = f
						case "Operation":
							lit.operation = f
						}
					}
					if fn != nil && returnsOp(fn, alias) && (lit.operation.param >= 0 || lit.callee.param >= 0 || lit.caller.param >= 0) {
						helpers[fn.Name.Name] = append(helpers[fn.Name.Name], opHelper{recv: recvType, lit: lit})
					} else {
						sites = append(sites, lit)
					}
				case *ast.CallExpr:
					switch f := x.Fun.(type) {
					case *ast.Ident:
						calls = append(calls, callSite{pos: fset.Position(x.Pos()), name: f.Name, args: x.Args, scope: scope})
					case *ast.SelectorExpr:
						cs := callSite{pos: fset.Position(x.Pos()), name: f.Sel.Name, sel: true, args: x.Args, scope: scope}
						if id, ok := f.X.(*ast.Ident); ok && recvName != "" && id.Name == recvName {
							cs.recv = recvType
						}
						calls = append(calls, cs)
					}
				}
				return true
			})
		}
	}
	var out []string
	var st OpStats
	check := func(lit opLiteral) {
		where := fmt.Sprintf("%s:%d", relPos(dir, lit.pos), lit.pos.Line)
		if !lit.operation.known || !lit.callee.known {
			st.Unresolved++
			st.UnresolvedAt = append(st.UnresolvedAt, where)
			return
		}
		st.Checked++
		caller := owner
		if lit.caller.known {
			if owner != "" && lit.caller.value != owner {
				out = append(out, fmt.Sprintf("%s: Caller %q differs from the owning module %s", where, lit.caller.value, owner))
				return
			}
			caller = lit.caller.value
		}
		calleeOps, ok := ops[lit.callee.value]
		if !ok {
			out = append(out, fmt.Sprintf("%s: %s has no specs/openapi/modules/%s.internal.v1.yaml", where, lit.callee.value, lit.callee.value))
			return
		}
		callers, ok := calleeOps[lit.operation.value]
		if !ok {
			out = append(out, fmt.Sprintf("%s: %s is not an operation of specs/openapi/modules/%s.internal.v1.yaml", where, lit.operation.value, lit.callee.value))
			return
		}
		if caller == "" {
			return // cmd/: caller chosen at run time
		}
		for _, c := range callers {
			if c == caller {
				return
			}
		}
		out = append(out, fmt.Sprintf("%s: module %s is not in x-allowed-callers of %s.%s", where, caller, lit.callee.value, lit.operation.value))
	}
	for _, lit := range sites {
		check(lit)
	}
	for _, c := range calls {
		defs := helpers[c.name]
		if len(defs) == 0 {
			continue
		}
		var h *opHelper
		for i := range defs {
			d := &defs[i]
			switch {
			case !c.sel && d.recv == "":
				h = d
			case c.sel && c.recv != "" && d.recv == c.recv:
				h = d
			}
		}
		if h == nil && c.sel && c.recv == "" {
			if len(defs) == 1 && defs[0].recv != "" {
				h = &defs[0]
			} else if len(defs) > 1 {
				st.Unresolved++ // a method helper of several receiver types called on a value of unknown type
				st.UnresolvedAt = append(st.UnresolvedAt, fmt.Sprintf("%s:%d", relPos(dir, c.pos), c.pos.Line))
				continue
			}
		}
		if h == nil {
			continue // not a call of an Op helper (a method name of another type, or a function name shadowed by a method)
		}
		lit := h.lit
		lit.pos = c.pos
		bind := func(f opField) opField {
			if f.param < 0 {
				return f
			}
			if f.param < len(c.args) {
				return fieldValue(c.args[f.param], c.scope, nil)
			}
			return opField{param: -1}
		}
		lit.caller, lit.callee, lit.operation = bind(lit.caller), bind(lit.callee), bind(lit.operation)
		check(lit)
	}
	return out, st
}

// relPos is the file of pos relative to the walk root (dir is the package directory relative to it).
func relPos(dir string, pos token.Position) string {
	return dir + "/" + filepath.Base(pos.Filename)
}

// modcallAliases are the names under which f imports pkg/modcall (a file may import it twice).
func modcallAliases(f *ast.File, modPath string) map[string]bool {
	out := map[string]bool{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != modPath+"/pkg/modcall" {
			continue
		}
		if imp.Name != nil {
			out[imp.Name.Name] = true
		} else {
			out["modcall"] = true
		}
	}
	return out
}

// isSelector reports whether e is (a pointer to) <alias>.<name> for one of the aliases.
func isSelector(e ast.Expr, alias map[string]bool, name string) bool {
	if u, ok := e.(*ast.StarExpr); ok {
		e = u.X
	}
	s, ok := e.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != name {
		return false
	}
	id, ok := s.X.(*ast.Ident)
	return ok && alias[id.Name]
}

func returnsOp(fn *ast.FuncDecl, alias map[string]bool) bool {
	r := fn.Type.Results
	return r != nil && len(r.List) == 1 && isSelector(r.List[0].Type, alias, "Op")
}

func typeName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return typeName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return typeName(t.X)
	}
	return ""
}

func fieldValue(e ast.Expr, consts map[string]string, params map[string]int) opField {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			if s, err := strconv.Unquote(x.Value); err == nil {
				return opField{value: s, param: -1, known: true}
			}
		}
	case *ast.Ident:
		if i, ok := params[x.Name]; ok {
			return opField{param: i}
		}
		if s, ok := consts[x.Name]; ok {
			return opField{value: s, param: -1, known: true}
		}
	}
	return opField{param: -1}
}

// packageStringConsts are the package-level `const name = "literal"` of the package.
func packageStringConsts(files []goFile) map[string]string {
	out := map[string]string{}
	for _, gf := range files {
		for _, decl := range gf.file.Decls {
			if g, ok := decl.(*ast.GenDecl); ok {
				addStringConsts(out, g)
			}
		}
	}
	return out
}

// withLocalConsts adds the string constants declared in the body of fn to the package constants (a copy when any).
func withLocalConsts(pkg map[string]string, fn *ast.FuncDecl) map[string]string {
	if fn.Body == nil {
		return pkg
	}
	local := map[string]string{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if ds, ok := n.(*ast.DeclStmt); ok {
			if g, ok := ds.Decl.(*ast.GenDecl); ok {
				addStringConsts(local, g)
			}
		}
		return true
	})
	if len(local) == 0 {
		return pkg
	}
	for k, v := range pkg {
		if _, shadowed := local[k]; !shadowed {
			local[k] = v
		}
	}
	return local
}

// addStringConsts records `const name = "literal"` of a const declaration.
func addStringConsts(into map[string]string, g *ast.GenDecl) {
	if g.Tok != token.CONST {
		return
	}
	for _, s := range g.Specs {
		vs, ok := s.(*ast.ValueSpec)
		if !ok || len(vs.Names) != len(vs.Values) {
			continue
		}
		for i, n := range vs.Names {
			if bl, ok := vs.Values[i].(*ast.BasicLit); ok && bl.Kind == token.STRING {
				if v, err := strconv.Unquote(bl.Value); err == nil {
					into[n.Name] = v
				}
			}
		}
	}
}
