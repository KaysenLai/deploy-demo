// Static listener checks cannot prove the safety of arbitrary dynamic dispatch.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type listedPackage struct {
	ImportPath string
	Export     string
	GoFiles    []string
	Dir        string
}

type dependency struct {
	ImportPath string   `json:"import_path"`
	Files      []string `json:"files"`
}

type result struct {
	Source       string       `json:"source"`
	Package      string       `json:"package"`
	ImportPath   string       `json:"import_path"`
	Handler      string       `json:"handler"`
	Dependencies []dependency `json:"dependencies"`
}

type scanResult struct {
	Source     string   `json:"source"`
	Package    string   `json:"package"`
	Candidates []string `json:"candidates"`
}

type sourcePackage struct {
	path  string
	files []*ast.File
	names []string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	rootFlag := flag.String("root", "", "staged module root")
	sourceFlag := flag.String("source", "", "entry Go file within root")
	exportsFlag := flag.String("exports", "", "go list -deps -export -json output")
	targetOS := flag.String("target-os", "linux", "target GOOS")
	targetArch := flag.String("target-arch", "amd64", "target GOARCH")
	buildTags := flag.String("build-tags", "", "source selection build tags")
	scanOnly := flag.Bool("scan-only", false, "AST-only exported function enumeration (no type validation)")
	flag.Parse()
	if flag.NArg() != 0 || *rootFlag == "" || *sourceFlag == "" {
		return fmt.Errorf("usage: go-inspect --root /staged/module --source api/index.go --exports /abs/deps.json [--target-os linux] [--target-arch amd64]; use --scan-only for AST-only inspection")
	}
	if !*scanOnly && *exportsFlag == "" {
		return fmt.Errorf("--exports is required for type validation; use --scan-only for AST-only inspection")
	}
	rootAbs, err := filepath.Abs(*rootFlag)
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return err
	}
	stat, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !stat.IsDir() {
		return fmt.Errorf("root is not a directory: %s", root)
	}
	// Preserve root-relative names even when the supplied root is a symlink.
	sourceRel := *sourceFlag
	if filepath.IsAbs(sourceRel) {
		sourceRel, err = filepath.Rel(rootAbs, sourceRel)
		if err != nil {
			return err
		}
	}
	source, err := checkedPath(root, filepath.Join(root, sourceRel))
	if err != nil {
		return err
	}
	if filepath.Ext(source) != ".go" || strings.HasSuffix(source, "_test.go") {
		return fmt.Errorf("%s: source must be a non-test Go file", source)
	}
	rel, _ := filepath.Rel(root, source)
	rel = filepath.ToSlash(rel)
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.Compiler = *targetOS, *targetArch, "gc"
	ctx.BuildTags = strings.FieldsFunc(*buildTags, func(r rune) bool { return r == ',' || r == ' ' })
	sizes := types.SizesFor("gc", *targetArch)
	if sizes == nil {
		return fmt.Errorf("unsupported target architecture: %s", *targetArch)
	}
	entryDir, err := filepath.EvalSymlinks(filepath.Dir(source))
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	entry, err := readPackage(root, filepath.Dir(source), nil, &ctx, fset)
	if err != nil {
		return err
	}
	var sourceAST *ast.File
	for i, name := range entry.names {
		if name == source {
			sourceAST = entry.files[i]
			break
		}
	}
	if sourceAST == nil {
		return fmt.Errorf("%s: source is not selected for %s/%s (build constraints)", source, ctx.GOOS, ctx.GOARCH)
	}
	if *scanOnly {
		names := []string{}
		for _, decl := range sourceAST.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
				names = append(names, fn.Name.Name)
			}
		}
		sort.Strings(names)
		return json.NewEncoder(os.Stdout).Encode(scanResult{rel, sourceAST.Name.Name, names})
	}

	listed, exportMap, err := readExports(*exportsFlag)
	if err != nil {
		return err
	}
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		export, ok := exportMap[path]
		if !ok {
			return nil, fmt.Errorf("missing compiled export data for %q in %s", path, *exportsFlag)
		}
		return os.Open(export)
	})
	// Only go list-selected dependencies physically inside root are scanned.
	locals := []sourcePackage{}
	for _, p := range listed {
		if p.Dir == "" {
			continue
		}
		dir, err := filepath.Abs(p.Dir)
		if err != nil {
			return err
		}
		realDir, err := filepath.EvalSymlinks(dir)
		if err != nil {
			if within(root, dir) {
				return err
			}
			continue
		}
		if !within(root, realDir) {
			if within(root, dir) {
				return fmt.Errorf("dependency directory escapes root: %s", dir)
			}
			continue
		}
		if realDir == entryDir {
			if entry.path != "" {
				return fmt.Errorf("%s: multiple go list packages match the entry directory", source)
			}
			entry.path = p.ImportPath
			continue
		}
		local, err := readPackage(root, realDir, p.GoFiles, &ctx, fset)
		if err != nil {
			return err
		}
		local.path = p.ImportPath
		locals = append(locals, local)
	}
	if entry.path == "" {
		return fmt.Errorf("%s: entry package is missing from go list output", source)
	}
	conf := types.Config{Importer: imp, Sizes: sizes}
	entryInfo, err := checkPackage(entry, &conf, fset)
	if err != nil {
		return err // Keep go/types diagnostics unchanged, including their source position.
	}
	locals = append(locals, entry)
	sort.Slice(locals, func(i, j int) bool { return locals[i].path < locals[j].path })
	dependencies := make([]dependency, 0, len(locals))
	for _, local := range locals {
		info := entryInfo
		if local.path != entry.path {
			// Receiver selections require each dependency's own type information.
			info, err = checkPackage(local, &conf, fset)
			if err != nil {
				return err
			}
		}
		if err := rejectListeners(info, fset); err != nil {
			return err
		}
		files := make([]string, 0, len(local.names))
		for _, name := range local.names {
			relative, _ := filepath.Rel(root, name)
			files = append(files, filepath.ToSlash(relative))
		}
		dependencies = append(dependencies, dependency{local.path, files})
	}
	handler, err := selectHandler(source, sourceAST, entryInfo, imp)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result{rel, sourceAST.Name.Name, entry.path, handler, dependencies})
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func checkedPath(root, path string) (string, error) {
	path = filepath.Clean(path)
	if !within(root, path) {
		return "", fmt.Errorf("path escapes root: %s", path)
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if !within(root, real) {
		return "", fmt.Errorf("path escapes root through a symlink: %s", path)
	}
	return path, nil
}

// A nil selection enumerates the isolated package; dependencies use go list selections.
func readPackage(root, dir string, selection []string, ctx *build.Context, fset *token.FileSet) (sourcePackage, error) {
	pkg := sourcePackage{}
	if selection == nil {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return pkg, err
		}
		selection = []string{}
		for _, entry := range entries {
			if !entry.IsDir() {
				selection = append(selection, entry.Name())
			}
		}
	}
	selection = append([]string{}, selection...)
	sort.Strings(selection)
	for _, name := range selection {
		if filepath.Ext(name) != ".go" || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := name
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		path, err := checkedPath(root, path)
		if err != nil {
			return pkg, err
		}
		if filepath.Dir(path) != dir {
			return pkg, fmt.Errorf("Go file is outside its package directory: %s", path)
		}
		match, err := ctx.MatchFile(dir, filepath.Base(path))
		if err != nil {
			return pkg, fmt.Errorf("%s: %w", path, err)
		}
		if !match {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.AllErrors)
		if err != nil {
			return pkg, err
		}
		if file.Name.Name == "main" {
			return pkg, fmt.Errorf("%s: package main is forbidden in business source", fset.Position(file.Name.Pos()))
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "main" {
				return pkg, fmt.Errorf("%s: func main is forbidden in business source", fset.Position(fn.Name.Pos()))
			}
		}
		pkg.files = append(pkg.files, file)
		pkg.names = append(pkg.names, path)
	}
	if len(pkg.files) == 0 {
		return pkg, fmt.Errorf("%s: no active Go files for %s/%s", dir, ctx.GOOS, ctx.GOARCH)
	}
	return pkg, nil
}

func readExports(path string) ([]listedPackage, map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	packages := []listedPackage{}
	exports := map[string]string{}
	seen := map[string]bool{}
	for {
		var pkg listedPackage
		if err := decoder.Decode(&pkg); err != nil {
			if err == io.EOF {
				break
			}
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		if pkg.ImportPath == "" || seen[pkg.ImportPath] {
			return nil, nil, fmt.Errorf("%s: missing or duplicate ImportPath %q", path, pkg.ImportPath)
		}
		seen[pkg.ImportPath] = true
		if pkg.Export != "" {
			exports[pkg.ImportPath] = pkg.Export
		}
		// Distinguish an empty go list selection from directory enumeration.
		if pkg.GoFiles == nil {
			pkg.GoFiles = []string{}
		}
		packages = append(packages, pkg)
	}
	return packages, exports, nil
}

func checkPackage(pkg sourcePackage, conf *types.Config, fset *token.FileSet) (*types.Info, error) {
	info := &types.Info{
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	_, err := conf.Check(pkg.path, fset, pkg.files, info)
	return info, err
}

func selectHandler(source string, file *ast.File, info *types.Info, imp types.Importer) (string, error) {
	httpPkg, err := imp.Import("net/http")
	if err != nil {
		return "", fmt.Errorf("%s: cannot validate handler against net/http: %w", source, err)
	}
	writer := httpPkg.Scope().Lookup("ResponseWriter")
	request := httpPkg.Scope().Lookup("Request")
	if writer == nil || request == nil {
		return "", fmt.Errorf("%s: net/http export data lacks ResponseWriter or Request", source)
	}
	requestPointer := types.NewPointer(request.Type())
	candidates := []string{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !fn.Name.IsExported() {
			continue
		}
		obj, ok := info.Defs[fn.Name].(*types.Func)
		if !ok {
			continue
		}
		sig := obj.Type().(*types.Signature)
		if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 0 {
			continue
		}
		if types.Identical(sig.Params().At(0).Type(), writer.Type()) && types.Identical(sig.Params().At(1).Type(), requestPointer) {
			candidates = append(candidates, fn.Name.Name)
		}
	}
	for _, name := range candidates {
		if name == "Handler" {
			return name, nil
		}
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	if len(candidates) == 0 {
		return "", fmt.Errorf("%s: no exported non-generic handler with signature func(http.ResponseWriter, *http.Request) and no results", source)
	}
	sort.Strings(candidates)
	return "", fmt.Errorf("%s: ambiguous handlers: %s; define a valid Handler or leave one candidate", source, strings.Join(candidates, ", "))
}

func rejectListeners(info *types.Info, fset *token.FileSet) error {
	// Reject known listener references even when saved for a later call.
	var first token.Pos
	var objectName string
	visit := func(pos token.Pos, obj types.Object) {
		name := listenerName(obj)
		if name != "" && (first == token.NoPos || pos < first) {
			first, objectName = pos, name
		}
	}
	for ident, obj := range info.Uses {
		visit(ident.Pos(), obj)
	}
	for expr, selection := range info.Selections {
		visit(expr.Sel.Pos(), selection.Obj())
	}
	if first != token.NoPos {
		return fmt.Errorf("%s: business listening is forbidden: reference to %s", fset.Position(first), objectName)
	}
	return nil
}

func listenerName(obj types.Object) string {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil {
		return ""
	}
	path, name := fn.Pkg().Path(), fn.Name()
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil {
		if path == "net" {
			switch name {
			case "Listen", "ListenPacket", "ListenTCP", "ListenUDP", "ListenUnix", "ListenUnixgram", "FileListener", "FilePacketConn":
				return path + "." + name
			}
		}
		if path == "net/http" && httpListener(name) {
			return path + "." + name
		}
		return ""
	}
	receiver := types.Unalias(sig.Recv().Type())
	if pointer, ok := receiver.(*types.Pointer); ok {
		receiver = types.Unalias(pointer.Elem())
	}
	if named, ok := receiver.(*types.Named); ok && named.Obj().Pkg() != nil {
		receiverPath, receiverName := named.Obj().Pkg().Path(), named.Obj().Name()
		if path == "net/http" && receiverPath == path && receiverName == "Server" && httpListener(name) {
			return "net/http.Server." + name
		}
		if path == "net" && receiverPath == path && receiverName == "ListenConfig" && (name == "Listen" || name == "ListenPacket") {
			return "net.ListenConfig." + name
		}
	}
	return ""
}

func httpListener(name string) bool {
	return name == "ListenAndServe" || name == "ListenAndServeTLS" || name == "Serve" || name == "ServeTLS"
}
