//go:build ignore

// Run from the module root. Print the public surface selected by this Go
// toolchain, using compiler export data so comments and bodies are ignored.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func main() {
	cmd := exec.Command("go", "list", "-buildvcs=false", "-deps", "-export", "-json=ImportPath,Export,DepOnly", "./...")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	files := map[string]string{}
	var paths []string
	dec := json.NewDecoder(bytes.NewReader(data))
	for dec.More() {
		var p struct {
			ImportPath, Export string
			DepOnly            bool
		}
		if err := dec.Decode(&p); err != nil {
			log.Fatal(err)
		}
		files[p.ImportPath] = p.Export
		if !p.DepOnly && p.Export != "" && !strings.Contains(p.ImportPath, "/internal/") {
			paths = append(paths, p.ImportPath)
		}
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) { return os.Open(files[path]) })
	slices.Sort(paths)
	for _, path := range paths {
		pkg, err := imp.Import(path)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("package", path)
		for _, name := range pkg.Scope().Names() {
			obj := pkg.Scope().Lookup(name)
			if !obj.Exported() {
				continue
			}
			report(obj)
		}
	}
}

func report(obj types.Object) {
	line := types.ObjectString(obj, nil)
	switch o := obj.(type) {
	case *types.Const:
		fmt.Println(line, "=", o.Val().ExactString())
	case *types.TypeName:
		if o.IsAlias() {
			fmt.Println(line)
			return
		}
		t := o.Type().(*types.Named)
		if st, ok := t.Underlying().(*types.Struct); ok {
			fmt.Println("type", t, "struct", "comparable", types.Comparable(t))
			for i := 0; i < st.NumFields(); i++ {
				f := st.Field(i)
				if f.Exported() {
					fmt.Printf("field %s.%s %s embedded=%t %q\n", t, f.Name(), f.Type(), f.Embedded(), st.Tag(i))
				}
			}
		} else {
			fmt.Println(line)
		}
		var methods []string
		for i := 0; i < t.NumMethods(); i++ {
			if m := t.Method(i); m.Exported() {
				methods = append(methods, funcString(m))
			}
		}
		slices.Sort(methods)
		for _, m := range methods {
			fmt.Println(m)
		}
	case *types.Func:
		fmt.Println(funcString(o))
	default:
		fmt.Println(line)
	}
}

// funcString omits parameter and result names, which callers cannot depend on.
func funcString(f *types.Func) string {
	sig := f.Signature()
	if sig.TypeParams().Len() > 0 || sig.RecvTypeParams().Len() > 0 {
		return types.ObjectString(f, nil)
	}
	unnamed := types.NewSignatureType(sig.Recv(), nil, nil, dropNames(sig.Params()), dropNames(sig.Results()), sig.Variadic())
	return types.ObjectString(types.NewFunc(f.Pos(), f.Pkg(), f.Name(), unnamed), nil)
}

func dropNames(vars *types.Tuple) *types.Tuple {
	var out []*types.Var
	for i := 0; i < vars.Len(); i++ {
		out = append(out, types.NewVar(token.NoPos, nil, "", vars.At(i).Type()))
	}
	return types.NewTuple(out...)
}
