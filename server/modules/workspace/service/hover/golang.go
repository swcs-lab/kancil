package hover

import (
	"context"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"sync"

	"kancil/server/modules/workspace/model"
	"kancil/server/modules/workspace/service/langutil"
)

func init() {
	Register([]string{".go"}, hoverGo)
}

var goDocCache = struct {
	mu   sync.Mutex
	docs map[string]*doc.Package
}{
	docs: make(map[string]*doc.Package),
}

func loadGoDocPackage(pkgPath, srcDir string) *doc.Package {
	goDocCache.mu.Lock()
	defer goDocCache.mu.Unlock()

	if cached, ok := goDocCache.docs[pkgPath]; ok {
		return cached
	}

	bp, err := build.Default.Import(pkgPath, srcDir, build.ImportComment)
	if err != nil || bp == nil || bp.Dir == "" {
		return nil
	}
	fset := token.NewFileSet()
	var parsedFiles []*ast.File
	for _, fname := range bp.GoFiles {
		f, parseErr := parser.ParseFile(fset, filepath.Join(bp.Dir, fname), nil, parser.ParseComments)
		if parseErr == nil && f != nil {
			parsedFiles = append(parsedFiles, f)
		}
	}
	if len(parsedFiles) == 0 {
		return nil
	}
	dpkg, docErr := doc.NewFromFiles(fset, parsedFiles, pkgPath)
	if docErr != nil || dpkg == nil {
		return nil
	}
	goDocCache.docs[pkgPath] = dpkg
	return dpkg
}

func lookupGoStdlibDoc(pkgPath, srcDir, symName string) string {
	dpkg := loadGoDocPackage(pkgPath, srcDir)
	if dpkg == nil {
		return ""
	}
	if symName == "" {
		return strings.TrimSpace(dpkg.Doc)
	}
	for _, f := range dpkg.Funcs {
		if f.Name == symName {
			return strings.TrimSpace(f.Doc)
		}
	}
	for _, t := range dpkg.Types {
		if t.Name == symName {
			return strings.TrimSpace(t.Doc)
		}
		for _, f := range t.Funcs {
			if f.Name == symName {
				return strings.TrimSpace(f.Doc)
			}
		}
		for _, m := range t.Methods {
			if m.Name == symName {
				return strings.TrimSpace(m.Doc)
			}
		}
	}
	for _, c := range dpkg.Consts {
		for _, name := range c.Names {
			if name == symName {
				return strings.TrimSpace(c.Doc)
			}
		}
	}
	for _, v := range dpkg.Vars {
		for _, name := range v.Names {
			if name == symName {
				return strings.TrimSpace(v.Doc)
			}
		}
	}
	return ""
}

func lookupLocalASTDoc(files []*ast.File, objPos token.Pos, objName string) string {
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name != nil && (d.Name.Pos() == objPos || d.Name.Name == objName) {
					return strings.TrimSpace(d.Doc.Text())
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						if sp.Name != nil && (sp.Name.Pos() == objPos || sp.Name.Name == objName) {
							if txt := strings.TrimSpace(sp.Doc.Text()); txt != "" {
								return txt
							}
							return strings.TrimSpace(d.Doc.Text())
						}
					case *ast.ValueSpec:
						for _, id := range sp.Names {
							if id.Pos() == objPos || id.Name == objName {
								if txt := strings.TrimSpace(sp.Doc.Text()); txt != "" {
									return txt
								}
								return strings.TrimSpace(d.Doc.Text())
							}
						}
					}
				}
			}
		}
	}
	return ""
}

func formatGoObjectHover(obj types.Object) (kind, sig, srcPkg string) {
	pkg := obj.Pkg()
	rel := types.RelativeTo(pkg)
	switch o := obj.(type) {
	case *types.PkgName:
		imp := o.Imported()
		return "package", fmt.Sprintf("package %s (%q)", imp.Name(), imp.Path()), imp.Path()
	case *types.Func:
		ts := strings.TrimPrefix(types.TypeString(o.Type(), rel), "func")
		sig = fmt.Sprintf("func %s%s", o.Name(), ts)
		kind = "function"
		if sg, ok := o.Type().(*types.Signature); ok && sg.Recv() != nil {
			kind = "method"
		}
	case *types.TypeName:
		sig = fmt.Sprintf("type %s %s", o.Name(), types.TypeString(o.Type().Underlying(), rel))
		kind = "type"
	case *types.Const:
		sig = fmt.Sprintf("const %s %s = %s", o.Name(), types.TypeString(o.Type(), rel), o.Val().ExactString())
		kind = "constant"
	case *types.Var:
		kind = "variable"
		if o.IsField() {
			kind = "field"
		}
		sig = fmt.Sprintf("var %s %s", o.Name(), types.TypeString(o.Type(), rel))
	case *types.Builtin:
		kind = "function"
		sig = fmt.Sprintf("builtin %s", o.Name())
	default:
		kind = "symbol"
		if obj.Type() != nil {
			sig = fmt.Sprintf("%s %s", obj.Name(), types.TypeString(obj.Type(), rel))
		} else {
			sig = obj.Name()
		}
	}
	if pkg != nil {
		srcPkg = pkg.Path()
	}
	return kind, sig, srcPkg
}

func hoverGo(_ context.Context, req Request) (model.HoverInfoDTO, bool) {
	fset, activeFile, files, _ := langutil.ParseGoBufferAndSiblings(req.ActivePath, req.Content, parser.ParseComments|parser.AllErrors)
	if activeFile == nil || activeFile.Name == nil || len(files) == 0 {
		return model.HoverInfoDTO{}, false
	}

	info := &types.Info{
		Uses: make(map[*ast.Ident]types.Object),
		Defs: make(map[*ast.Ident]types.Object),
	}
	conf := types.Config{
		Importer: langutil.StdGoImporter,
		Error:    func(error) {},
	}
	_, _ = conf.Check(activeFile.Name.Name, fset, files, info)

	matchIdent := func(identMap map[*ast.Ident]types.Object) types.Object {
		for id, obj := range identMap {
			if obj == nil || id.Name != req.Symbol {
				continue
			}
			pos := fset.Position(id.Pos())
			if pos.Filename == req.ActivePath && pos.Line == req.Line &&
				req.Column >= pos.Column && req.Column <= pos.Column+len(id.Name) {
				return obj
			}
		}
		return nil
	}

	obj := matchIdent(info.Uses)
	if obj == nil {
		obj = matchIdent(info.Defs)
	}
	if obj == nil {
		return model.HoverInfoDTO{}, false
	}

	kind, sig, srcPkg := formatGoObjectHover(obj)
	var docText string
	srcDir := filepath.Dir(req.ActivePath)

	if pn, ok := obj.(*types.PkgName); ok {
		docText = lookupGoStdlibDoc(pn.Imported().Path(), srcDir, "")
	} else if obj.Pkg() != nil && obj.Pkg().Name() != activeFile.Name.Name {
		docText = lookupGoStdlibDoc(obj.Pkg().Path(), srcDir, obj.Name())
	} else {
		docText = lookupLocalASTDoc(files, obj.Pos(), obj.Name())
		if srcPkg == "" {
			srcPkg = activeFile.Name.Name
		}
	}

	return model.HoverInfoDTO{
		Symbol:        obj.Name(),
		Signature:     sig,
		Documentation: docText,
		Kind:          kind,
		Source:        srcPkg,
	}, true
}
