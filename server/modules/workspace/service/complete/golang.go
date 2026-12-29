package complete

import (
	"context"
	"go/ast"
	"go/parser"
	"go/types"
	"path"
	"strings"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

func init() {
	Register([]string{".go"}, completeGo)
}

func completeGo(_ context.Context, req Request) []model.CompletionItemDTO {
	fset, activeFile, files, _ := langutil.ParseGoBufferAndSiblings(req.ActivePath, req.Content, parser.AllErrors)
	if activeFile == nil {
		return nil
	}

	importAliases := make(map[string]string)
	for _, imp := range activeFile.Imports {
		pkgPath := strings.Trim(imp.Path.Value, `"`)
		if pkgPath == "" {
			continue
		}
		alias := path.Base(pkgPath)
		if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
			alias = imp.Name.Name
		}
		importAliases[alias] = pkgPath
	}

	items := make([]model.CompletionItemDTO, 0, 32)
	if req.Qualifier != "" {
		if pkgPath, ok := importAliases[req.Qualifier]; ok {
			if pkg, err := langutil.StdGoImporter.Import(pkgPath); err == nil && pkg != nil {
				scope := pkg.Scope()
				for _, name := range scope.Names() {
					obj := scope.Lookup(name)
					if obj != nil && obj.Exported() {
						items = append(items, goObjDTO(obj))
					}
				}
				return items
			}
		}

		if activeFile.Name != nil && len(files) > 0 {
			info := &types.Info{
				Uses: make(map[*ast.Ident]types.Object),
				Defs: make(map[*ast.Ident]types.Object),
			}
			conf := types.Config{
				Importer: langutil.StdGoImporter,
				Error:    func(error) {},
			}
			_, _ = conf.Check(activeFile.Name.Name, fset, files, info)

			var matchedType types.Type
			for id, obj := range info.Uses {
				if obj != nil && id.Name == req.Qualifier {
					pos := fset.Position(id.Pos())
					if pos.Filename == req.ActivePath && pos.Line <= req.Line {
						matchedType = obj.Type()
					}
				}
			}
			if matchedType == nil {
				for id, obj := range info.Defs {
					if obj != nil && id.Name == req.Qualifier {
						matchedType = obj.Type()
					}
				}
			}
			if matchedType != nil {
				for _, t := range []types.Type{matchedType, types.NewPointer(matchedType)} {
					ms := types.NewMethodSet(t)
					for i := 0; i < ms.Len(); i++ {
						if fn := ms.At(i).Obj(); fn != nil {
							items = append(items, goObjDTO(fn))
						}
					}
				}
				base := matchedType
				if ptr, ok := base.Underlying().(*types.Pointer); ok {
					base = ptr.Elem()
				}
				if st, ok := base.Underlying().(*types.Struct); ok {
					for i := 0; i < st.NumFields(); i++ {
						fld := st.Field(i)
						items = append(items, model.CompletionItemDTO{
							Label:  fld.Name(),
							Kind:   "field",
							Detail: types.TypeString(fld.Type(), nil),
						})
					}
				}
			}
		}
		return items
	}

	for alias, pkgPath := range importAliases {
		items = append(items, model.CompletionItemDTO{Label: alias, Kind: "namespace", Detail: pkgPath})
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name != nil && d.Recv == nil {
					items = append(items, model.CompletionItemDTO{Label: d.Name.Name, Kind: "function"})
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						items = append(items, model.CompletionItemDTO{Label: sp.Name.Name, Kind: "type"})
					case *ast.ValueSpec:
						for _, id := range sp.Names {
							if id.Name != "_" {
								items = append(items, model.CompletionItemDTO{Label: id.Name, Kind: "variable"})
							}
						}
					}
				}
			}
		}
	}
	return items
}

func goObjDTO(obj types.Object) model.CompletionItemDTO {
	kind := "variable"
	switch obj.(type) {
	case *types.Func:
		kind = "function"
	case *types.TypeName:
		kind = "type"
	case *types.Const:
		kind = "constant"
	}
	detail := ""
	if obj.Type() != nil {
		detail = types.TypeString(obj.Type(), types.RelativeTo(obj.Pkg()))
	}
	return model.CompletionItemDTO{Label: obj.Name(), Kind: kind, Detail: detail}
}
