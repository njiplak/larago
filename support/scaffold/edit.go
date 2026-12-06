package scaffold

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// edits returns the app's lists with the module added: its migration, its repository on
// services.Services, its entry in modules.All, its routes, and its TypeScript type.
func (m Module) edits(base string) (map[string][]byte, error) {
	routes, err := m.render("routes.tmpl")
	if err != nil {
		return nil, err
	}
	typeSource, err := m.render("type.ts.tmpl")
	if err != nil {
		return nil, err
	}

	imports := []string{"app/handlers/" + m.Package, "app/handlers/" + m.BulkPackage(), "app/handlers/" + m.ExportPackage()}
	if m.SoftDeletes {
		imports = append(imports, "app/handlers/"+m.RestorePackage())
	}

	steps := map[string][]func([]byte) ([]byte, error){
		"database/migrations/migrations.go": {
			func(src []byte) ([]byte, error) {
				return appendToList(src, "All", fmt.Sprintf("{Name: %q, Run: %s},", m.Migration, m.MigrationFunc()))
			},
		},
		"services/services.go": {
			func(src []byte) ([]byte, error) {
				return addField(src, "Services", m.Plural, "repositories."+m.Type+"Repository")
			},
			func(src []byte) ([]byte, error) {
				return appendToReturn(src, "New", m.Plural+": repositories.New"+m.Plural+"(),")
			},
		},
		"modules/modules.go": {
			func(src []byte) ([]byte, error) {
				return addModuleVar(src, m.Plural, fmt.Sprintf(
					`%s = Module{Name: %q, Actions: CRUD, Nav: Nav{Title: %q, Href: %q, Icon: "box", Group: Main}}`,
					m.Plural, m.Snake, m.Title, "/"+m.Path,
				))
			},
			func(src []byte) ([]byte, error) {
				return appendToList(src, "All", m.Plural+",")
			},
		},
		"routes/web.go": {
			func(src []byte) ([]byte, error) {
				return addImports(src, imports...)
			},
			func(src []byte) ([]byte, error) {
				return insertBeforeFallback(src, "Web", string(routes))
			},
		},
		"resources/js/types/index.d.ts": {
			func(src []byte) ([]byte, error) {
				return addTSType(src, m.Type, typeSource)
			},
		},
	}

	edited := map[string][]byte{}
	for path, apply := range steps {
		src, err := os.ReadFile(filepath.Join(base, path))
		if err != nil {
			return nil, err
		}

		for _, step := range apply {
			if src, err = step(src); err != nil {
				return nil, fmt.Errorf("`%s` can't be edited: %w", path, err)
			}
		}

		edited[path] = src
	}

	return edited, nil
}

// appendToList adds entry to the end of the composite literal assigned to the package-level variable name.
func appendToList(src []byte, name, entry string) ([]byte, error) {
	fset, file, err := parseGo(src)
	if err != nil {
		return nil, err
	}

	for _, spec := range valueSpecs(file, token.VAR) {
		for i, ident := range spec.Names {
			if ident.Name != name || i >= len(spec.Values) {
				continue
			}
			if list, ok := spec.Values[i].(*ast.CompositeLit); ok {
				return insertEntry(src, fset.Position(list.Rbrace).Offset, entry)
			}
		}
	}

	return nil, fmt.Errorf("it has no %s list", name)
}

// addField adds a field to the struct type typeName.
func addField(src []byte, typeName, field, fieldType string) ([]byte, error) {
	fset, file, err := parseGo(src)
	if err != nil {
		return nil, err
	}

	var fields *ast.FieldList
	ast.Inspect(file, func(node ast.Node) bool {
		if spec, ok := node.(*ast.TypeSpec); ok && spec.Name.Name == typeName {
			if structType, ok := spec.Type.(*ast.StructType); ok {
				fields = structType.Fields
			}
		}

		return fields == nil
	})
	if fields == nil {
		return nil, fmt.Errorf("it has no %s struct", typeName)
	}
	for _, existing := range fields.List {
		if slices.ContainsFunc(existing.Names, func(ident *ast.Ident) bool { return ident.Name == field }) {
			return nil, fmt.Errorf("%s already has a %s field", typeName, field)
		}
	}

	return insertLine(src, fset.Position(fields.Closing).Offset, field+" "+fieldType)
}

// appendToReturn adds entry to the composite literal the function funcName returns.
func appendToReturn(src []byte, funcName, entry string) ([]byte, error) {
	fset, file, err := parseGo(src)
	if err != nil {
		return nil, err
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != funcName || fn.Body == nil {
			continue
		}

		for _, stmt := range fn.Body.List {
			ret, ok := stmt.(*ast.ReturnStmt)
			if !ok || len(ret.Results) == 0 {
				continue
			}
			if list, ok := ret.Results[0].(*ast.CompositeLit); ok {
				return insertEntry(src, fset.Position(list.Rbrace).Offset, entry)
			}
		}
	}

	return nil, fmt.Errorf("its %s function doesn't return a composite literal", funcName)
}

// addModuleVar adds decl to the var block that declares the modules.
func addModuleVar(src []byte, name, decl string) ([]byte, error) {
	fset, file, err := parseGo(src)
	if err != nil {
		return nil, err
	}

	for _, d := range file.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR || !gen.Lparen.IsValid() || !declaresModules(gen) {
			continue
		}
		for _, spec := range gen.Specs {
			if slices.ContainsFunc(spec.(*ast.ValueSpec).Names, func(ident *ast.Ident) bool { return ident.Name == name }) {
				return nil, fmt.Errorf("it already declares %s", name)
			}
		}

		return insertLine(src, fset.Position(gen.Rparen).Offset, decl)
	}

	return nil, fmt.Errorf("it has no var block of Module values")
}

func declaresModules(gen *ast.GenDecl) bool {
	return slices.ContainsFunc(gen.Specs, func(spec ast.Spec) bool {
		value := spec.(*ast.ValueSpec)
		if len(value.Values) == 0 {
			return false
		}
		list, ok := value.Values[0].(*ast.CompositeLit)
		if !ok {
			return false
		}
		typ, ok := list.Type.(*ast.Ident)

		return ok && typ.Name == "Module"
	})
}

// addImports adds paths to the file's import block, which gofmt then sorts into place.
func addImports(src []byte, paths ...string) ([]byte, error) {
	fset, file, err := parseGo(src)
	if err != nil {
		return nil, err
	}

	for _, d := range file.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.IMPORT || !gen.Lparen.IsValid() {
			continue
		}

		var lines []string
		for _, path := range paths {
			if !imports(file, path) {
				lines = append(lines, fmt.Sprintf("%q", path))
			}
		}

		return insertLine(src, fset.Position(gen.Rparen).Offset, strings.Join(lines, "\n"))
	}

	return nil, fmt.Errorf("it has no import block")
}

func imports(file *ast.File, path string) bool {
	return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool { return spec.Path.Value == fmt.Sprintf("%q", path) })
}

// insertBeforeFallback puts block in the function funcName, just before its route.Fallback call, or at
// its end when it has none.
func insertBeforeFallback(src []byte, funcName, block string) ([]byte, error) {
	fset, file, err := parseGo(src)
	if err != nil {
		return nil, err
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != funcName || fn.Body == nil {
			continue
		}

		at := fset.Position(fn.Body.Rbrace).Offset
		for _, stmt := range fn.Body.List {
			if isFallback(stmt) {
				at = fset.Position(stmt.Pos()).Offset
				at = bytes.LastIndexByte(src[:at], '\n') + 1

				break
			}
		}

		return format.Source(slices.Concat(src[:at], []byte(strings.TrimRight(block, "\n")+"\n\n"), src[at:]))
	}

	return nil, fmt.Errorf("it has no %s function", funcName)
}

func isFallback(stmt ast.Stmt) bool {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expr.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)

	return ok && selector.Sel.Name == "Fallback"
}

// addTSType puts a module's interface before the Inertia declarations at the end of the types file.
func addTSType(src []byte, typeName string, source []byte) ([]byte, error) {
	if bytes.Contains(src, []byte("export interface "+typeName+" ")) {
		return nil, fmt.Errorf("it already declares %s", typeName)
	}

	at := bytes.Index(src, []byte("declare module '@inertiajs/core'"))
	if at < 0 {
		return append(append(src, '\n'), source...), nil
	}

	return slices.Concat(src[:at], source, []byte("\n"), src[at:]), nil
}

func parseGo(src []byte) (*token.FileSet, *ast.File, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments)

	return fset, file, err
}

func valueSpecs(file *ast.File, tok token.Token) []*ast.ValueSpec {
	var specs []*ast.ValueSpec
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == tok {
			for _, spec := range gen.Specs {
				specs = append(specs, spec.(*ast.ValueSpec))
			}
		}
	}

	return specs
}

// insertEntry adds an element before a list's closing brace at offset at, adding the comma the element
// before it lacks when the list is written on one line.
func insertEntry(src []byte, at int, entry string) ([]byte, error) {
	before := bytes.TrimRight(src[:at], " \t\n")
	if last := before[len(before)-1]; last != ',' && last != '{' && last != '(' {
		entry = ",\n" + entry
	}

	return insertLine(src, at, entry)
}

// insertLine puts text on its own line before offset at, then formats the result.
func insertLine(src []byte, at int, text string) ([]byte, error) {
	if text == "" {
		return src, nil
	}
	if lineStart := bytes.LastIndexByte(src[:at], '\n') + 1; len(bytes.TrimSpace(src[lineStart:at])) == 0 {
		at = lineStart
	} else {
		text = "\n" + text
	}

	return format.Source(slices.Concat(src[:at], []byte(text+"\n"), src[at:]))
}
