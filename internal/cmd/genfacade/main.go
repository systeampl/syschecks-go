// Command genfacade renders the fluent resource facade over the oapi-codegen
// core. For every ClientWithResponses method it emits a namespaced method
// (sc.Checks.ListChecks(ctx, ...)) that forwards to the core and returns the
// decoded success payload or a *syschecks.Error. Grouping is by OpenAPI tag,
// resolved from the spec via the method/path recorded in each method's doc.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"regexp"
	"sort"
	"strings"
)

type spec struct {
	Paths map[string]map[string]struct {
		Tags        []string `json:"tags"`
		OperationID string   `json:"operationId"`
	} `json:"paths"`
}

type param struct{ name, typ string }

type method struct {
	base    string  // Go name without the WithResponse suffix
	tag     string  // resolved OpenAPI tag
	params  []param // between ctx and reqEditors
	retType string  // "*models.CheckResponse" or "json.RawMessage"
	field   string  // success response field ("JSON200"); empty => raw
	skipped bool    // hand-written elsewhere (e.g. SSE); keep the namespace, drop the method
}

// handWritten lists "METHOD path" endpoints implemented by hand instead of the
// generated buffered call. The SSE stream would hang if buffered, so Events
// gets a streaming EventStream in streaming.go.
var handWritten = map[string]bool{
	"GET /api/events": true,
}

// fullyDropped endpoints are excluded entirely (no method, no namespace). The
// root/Home probe is not a resource operation and has no place in the SDK; this
// also keeps parity with the Python SDK, which omits it.
var fullyDropped = map[string]bool{
	"GET /": true,
}

var (
	corr     = regexp.MustCompile(`Corresponds with ([A-Z]+) (\S+) `)
	success  = regexp.MustCompile(`^JSON2\d\d$`)
	exported = regexp.MustCompile(`(^|[^\w.])([A-Z][A-Za-z0-9_]*)`)
)

func qualify(t string) string {
	return exported.ReplaceAllString(t, `${1}models.${2}`)
}

func pascal(tag string) string {
	if tag == "" {
		return "Default"
	}
	var b strings.Builder
	for _, part := range strings.FieldsFunc(tag, func(r rune) bool { return r == '-' || r == '_' }) {
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: genfacade <spec.json> <models.gen.go> <outdir>")
		os.Exit(2)
	}
	specPath, srcPath, outDir := os.Args[1], os.Args[2], os.Args[3]

	// spec: "GET /api/checks/" -> tag
	raw, err := os.ReadFile(specPath)
	must(err)
	var s spec
	must(json.Unmarshal(raw, &s))
	tagOf := map[string]string{}
	for path, methods := range s.Paths {
		for m, op := range methods {
			key := strings.ToUpper(m) + " " + path
			if len(op.Tags) > 0 {
				tagOf[key] = op.Tags[0]
			} else {
				tagOf[key] = ""
			}
		}
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, srcPath, nil, parser.ParseComments)
	must(err)

	// success field per "<Base>Response" struct
	successField := map[string]struct{ field, typ string }{}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, sp := range gd.Specs {
			ts := sp.(*ast.TypeSpec)
			st, ok := ts.Type.(*ast.StructType)
			if !ok || !strings.HasSuffix(ts.Name.Name, "Response") {
				continue
			}
			best := ""
			bestTyp := ""
			for _, fld := range st.Fields.List {
				if len(fld.Names) != 1 || !success.MatchString(fld.Names[0].Name) {
					continue
				}
				name := fld.Names[0].Name
				if best == "" || name < best {
					best = name
					bestTyp = render(fset, fld.Type)
				}
			}
			if best != "" && bestTyp != "*interface{}" {
				successField[ts.Name.Name] = struct{ field, typ string }{best, bestTyp}
			}
		}
	}

	var methods []method
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Doc == nil {
			continue
		}
		if !isReceiver(fn.Recv, "ClientWithResponses") {
			continue
		}
		name := fn.Name.Name
		if !strings.HasSuffix(name, "WithResponse") || strings.HasSuffix(name, "WithBodyWithResponse") {
			continue
		}
		mm := corr.FindStringSubmatch(fn.Doc.Text())
		if mm == nil {
			continue
		}
		if fullyDropped[mm[1]+" "+mm[2]] {
			continue
		}
		base := strings.TrimSuffix(name, "WithResponse")
		respType := base + "Response"

		var ps []param
		fields := fn.Type.Params.List
		for i, fld := range fields {
			if i == 0 || i == len(fields)-1 { // ctx, reqEditors
				continue
			}
			typ := qualify(render(fset, fld.Type))
			for _, n := range fld.Names {
				ps = append(ps, param{n.Name, typ})
			}
		}

		m := method{base: base, tag: tagOf[mm[1]+" "+mm[2]], params: ps, skipped: handWritten[mm[1]+" "+mm[2]]}
		if sf, ok := successField[respType]; ok {
			m.retType = qualify(sf.typ)
			m.field = sf.field
		} else {
			m.retType = "json.RawMessage"
		}
		methods = append(methods, m)
	}

	// group by tag
	byTag := map[string][]method{}
	for _, m := range methods {
		key := pascal(m.tag)
		byTag[key] = append(byTag[key], m)
	}
	tags := make([]string, 0, len(byTag))
	for t := range byTag {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	for _, ms := range byTag {
		sort.Slice(ms, func(i, j int) bool { return ms[i].base < ms[j].base })
	}

	emitResources(outDir, tags, byTag)
	emitClient(outDir, tags)
}

func emitResources(outDir string, tags []string, byTag map[string][]method) {
	var b bytes.Buffer
	b.WriteString("// Code generated by genfacade; DO NOT EDIT.\n\n")
	b.WriteString("package syschecks\n\n")
	b.WriteString("import (\n\t\"context\"\n\t\"encoding/json\"\n\n\t\"github.com/systeampl/syschecks-go/models\"\n)\n\n")
	b.WriteString("var _ = json.RawMessage(nil)\n\n")
	for _, tag := range tags {
		b.WriteString(fmt.Sprintf("// %s groups the %s endpoints.\n", tag, tag))
		b.WriteString(fmt.Sprintf("type %s struct{ c *models.ClientWithResponses }\n\n", tag))
		for _, m := range byTag[tag] {
			if m.skipped {
				continue
			}
			writeMethod(&b, tag, m)
		}
	}
	writeGo(outDir+"/resources_gen.go", b.Bytes())
}

func writeMethod(b *bytes.Buffer, recv string, m method) {
	sig := []string{"ctx context.Context"}
	call := []string{"ctx"}
	for _, p := range m.params {
		sig = append(sig, p.name+" "+p.typ)
		call = append(call, p.name)
	}
	fmt.Fprintf(b, "func (r *%s) %s(%s) (%s, error) {\n", recv, m.base, strings.Join(sig, ", "), m.retType)
	fmt.Fprintf(b, "\tresp, err := r.c.%sWithResponse(%s)\n", m.base, strings.Join(call, ", "))
	b.WriteString("\tif err != nil {\n\t\treturn nil, err\n\t}\n")
	if m.field != "" {
		fmt.Fprintf(b, "\tif resp.%s != nil {\n\t\treturn resp.%s, nil\n\t}\n", m.field, m.field)
	} else {
		b.WriteString("\tif resp.StatusCode() >= 200 && resp.StatusCode() < 300 {\n\t\treturn json.RawMessage(resp.Body), nil\n\t}\n")
	}
	b.WriteString("\treturn nil, newError(resp.StatusCode(), resp.Body, resp.HTTPResponse)\n}\n\n")
}

func emitClient(outDir string, tags []string) {
	var b bytes.Buffer
	b.WriteString("// Code generated by genfacade; DO NOT EDIT.\n\n")
	b.WriteString("package syschecks\n\n")
	b.WriteString("import \"github.com/systeampl/syschecks-go/models\"\n\n")
	b.WriteString("// resourceSet is embedded in Client to expose every resource namespace.\n")
	b.WriteString("type resourceSet struct {\n")
	for _, t := range tags {
		fmt.Fprintf(&b, "\t%s *%s\n", t, t)
	}
	b.WriteString("}\n\n")
	b.WriteString("func newResourceSet(c *models.ClientWithResponses) resourceSet {\n\treturn resourceSet{\n")
	for _, t := range tags {
		fmt.Fprintf(&b, "\t\t%s: &%s{c: c},\n", t, t)
	}
	b.WriteString("\t}\n}\n")
	writeGo(outDir+"/client_gen.go", b.Bytes())
}

func writeGo(path string, src []byte) {
	formatted, err := format.Source(src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: %s not gofmt-able (%v), writing raw\n", path, err)
		formatted = src
	}
	must(os.WriteFile(path, formatted, 0o644))
}

func isReceiver(recv *ast.FieldList, typeName string) bool {
	if len(recv.List) != 1 {
		return false
	}
	star, ok := recv.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	id, ok := star.X.(*ast.Ident)
	return ok && id.Name == typeName
}

func render(fset *token.FileSet, e ast.Expr) string {
	var b bytes.Buffer
	printer.Fprint(&b, fset, e)
	return b.String()
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
