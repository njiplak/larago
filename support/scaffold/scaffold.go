// Package scaffold writes a new CRUD module the way the built-in ones are written: a model and its
// migration and factory, a repository on services.Services, resource handlers behind the module's
// permissions, list and form pages, a sidebar link, and a feature test.
package scaffold

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"
	"time"

	"go.laravel.com/str"
)

//go:embed stubs
var stubs embed.FS

var (
	namePattern  = regexp.MustCompile(`^[A-Za-z]+(?:[_-]?[A-Za-z]+)*$`)
	fieldPattern = regexp.MustCompile(`^([a-z][a-z0-9_]*):(string|text|integer|boolean)(\?)?$`)
	reserved     = []string{"id", "created_at", "updated_at", "deleted_at"}
)

// Module is the module to write, named every way its files need.
type Module struct {
	Type        string // BlogPost
	Plural      string // BlogPosts
	Var         string // blogPost
	PluralVar   string // blogPosts
	Snake       string // blog_post: the permission prefix, morph name, route parameter, and file names
	Table       string // blog_posts
	Path        string // blog-posts: the URL and the pages' directory
	Package     string // blogposts
	Title       string // Blog posts
	Noun        string // blog post
	PluralNoun  string // blog posts
	Fields      []Field
	SoftDeletes bool

	Migration string // 2026_12_06_120000_create_blog_posts_table, set when generating
}

// Result lists the files a generation wrote, relative to the base path.
type Result struct {
	Created []string
	Edited  []string
}

// New reads a module's name, such as "product" or "BlogPost", and its fields, such as
// "title:string,body:text?,views:integer,published:boolean", where a trailing ? makes a field nullable.
// Without fields, the module gets a single name:string.
func New(name, fields string, softDeletes bool) (Module, error) {
	name = strings.TrimSpace(name)
	if !namePattern.MatchString(name) {
		return Module{}, fmt.Errorf("the module name `%s` needs letters only, optionally split by _ or -, such as blog_post", name)
	}

	typ := str.Studly(str.Singular(str.Snake(str.Studly(name))))
	snake := str.Snake(typ)
	plural := str.Studly(str.Plural(snake))
	if plural == typ {
		return Module{}, fmt.Errorf("the module name `%s` has the same singular and plural, which its routes and pages can't tell apart", name)
	}

	m := Module{
		Type:        typ,
		Plural:      plural,
		Var:         str.Camel(typ),
		PluralVar:   str.Camel(plural),
		Snake:       snake,
		Table:       str.Snake(plural),
		Path:        str.Kebab(plural),
		Package:     strings.ToLower(plural),
		Title:       sentence(str.Snake(plural)),
		Noun:        strings.ReplaceAll(snake, "_", " "),
		PluralNoun:  strings.ReplaceAll(str.Snake(plural), "_", " "),
		SoftDeletes: softDeletes,
	}

	if strings.TrimSpace(fields) == "" {
		fields = "name:string"
	}
	for spec := range strings.SplitSeq(fields, ",") {
		field, err := parseField(strings.TrimSpace(spec))
		if err != nil {
			return Module{}, err
		}
		if slices.ContainsFunc(m.Fields, func(f Field) bool { return f.Column == field.Column }) {
			return Module{}, fmt.Errorf("the field `%s` is listed twice", field.Column)
		}

		m.Fields = append(m.Fields, field)
	}

	return m, nil
}

// Generate writes the module's files under base and registers it in the app's lists. It checks every
// file first, so it writes nothing when any of the new files exists or a list can't be edited.
func (m Module) Generate(base string, now time.Time) (Result, error) {
	m.Migration = now.Format("2006_01_02_150405") + "_create_" + m.Table + "_table"

	created, err := m.files()
	if err != nil {
		return Result{}, err
	}
	for path := range created {
		if _, err := os.Stat(filepath.Join(base, path)); err == nil {
			return Result{}, fmt.Errorf("`%s` already exists", path)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return Result{}, err
		}
	}

	edited, err := m.edits(base)
	if err != nil {
		return Result{}, err
	}

	var result Result
	for _, path := range sortedKeys(created) {
		target := filepath.Join(base, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return result, err
		}
		if err := os.WriteFile(target, created[path], 0o644); err != nil {
			return result, err
		}
		result.Created = append(result.Created, path)
	}
	for _, path := range sortedKeys(edited) {
		if err := os.WriteFile(filepath.Join(base, path), edited[path], 0o644); err != nil {
			return result, err
		}
		result.Edited = append(result.Edited, path)
	}

	return result, nil
}

func (m Module) files() (map[string][]byte, error) {
	files := map[string]string{
		"models/" + m.Snake + ".go":                                       "model.go.tmpl",
		"database/migrations/" + m.Migration + ".go":                      "migration.go.tmpl",
		"database/factories/" + m.Snake + ".go":                           "factory.go.tmpl",
		"repositories/" + m.Table + ".go":                                 "repository.go.tmpl",
		"handlers/" + m.Package + "/" + m.Package + ".go":                 "handler.go.tmpl",
		"handlers/" + m.BulkPackage() + "/" + m.BulkPackage() + ".go":     "bulk.go.tmpl",
		"handlers/" + m.ExportPackage() + "/" + m.ExportPackage() + ".go": "export.go.tmpl",
		"resources/js/pages/" + m.Path + "/Index.tsx":                     "index.tsx.tmpl",
		"resources/js/pages/" + m.Path + "/Form.tsx":                      "form.tsx.tmpl",
		"tests/feature/" + m.Table + "_test.go":                           "test.go.tmpl",
	}
	if m.SoftDeletes {
		files["handlers/"+m.RestorePackage()+"/"+m.RestorePackage()+".go"] = "restore.go.tmpl"
	}

	rendered := map[string][]byte{}
	for path, stub := range files {
		source, err := m.render(stub)
		if err != nil {
			return nil, err
		}

		rendered[path] = source
	}

	return rendered, nil
}

// render fills in a stub, formatting it when it's Go source.
func (m Module) render(stub string) ([]byte, error) {
	tmpl, err := template.New(stub).Delims("<%", "%>").ParseFS(stubs, "stubs/"+stub)
	if err != nil {
		return nil, err
	}

	var source bytes.Buffer
	if err := tmpl.Execute(&source, m); err != nil {
		return nil, err
	}
	if !strings.HasSuffix(stub, ".go.tmpl") {
		return source.Bytes(), nil
	}

	formatted, err := format.Source(source.Bytes())
	if err != nil {
		return nil, fmt.Errorf("scaffold: the %s stub made Go that doesn't parse: %w", stub, err)
	}

	return formatted, nil
}

func (m Module) BulkPackage() string    { return "bulk" + strings.ToLower(m.Type) + "deletions" }
func (m Module) RestorePackage() string { return strings.ToLower(m.Type) + "restorations" }
func (m Module) ExportPackage() string  { return strings.ToLower(m.Type) + "exports" }
func (m Module) MigrationFunc() string  { return str.Camel("create_" + m.Table + "_table") }
func (m Module) NounTitle() string      { return sentence(m.Snake) }

// TitleIndex is the position of the field a row is known by in the list: the first text field, or -1.
func (m Module) TitleIndex() int {
	return slices.IndexFunc(m.Fields, func(f Field) bool { return f.Kind == "string" || f.Kind == "text" })
}

// RowLabel is a list row's checkbox label, as a TypeScript template literal over the row.
func (m Module) RowLabel() string {
	if title := m.title(); title != nil {
		return fmt.Sprintf("`Select ${%s.%s}`", m.Var, title.Column)
	}

	return fmt.Sprintf("`Select %s ${%s.id}`", m.Noun, m.Var)
}

// DeleteConfirm is a row's delete button confirm attribute.
func (m Module) DeleteConfirm() string {
	if title := m.title(); title != nil {
		return fmt.Sprintf("confirm={`Delete ${%s.%s}?`}", m.Var, title.Column)
	}

	return fmt.Sprintf("confirm=%q", "Delete this "+m.Noun+"?")
}

func (m Module) TSTypeImports() string {
	names := []string{m.Type, "ListQuery", "Paginated"}
	slices.Sort(names)

	return strings.Join(names, ", ")
}

// title is the title field when it always has a value, so labels can show it.
func (m Module) title() *Field {
	if i := m.TitleIndex(); i >= 0 && !m.Fields[i].Nullable {
		return &m.Fields[i]
	}

	return nil
}

// SearchColumns are the text columns the list's search box looks through.
func (m Module) SearchColumns() []string {
	var columns []string
	for _, field := range m.Fields {
		if field.Kind == "string" || field.Kind == "text" {
			columns = append(columns, field.Column)
		}
	}

	return columns
}

func (m Module) SortList() string {
	columns := []string{`"id"`}
	for _, field := range m.Fields {
		if field.Sortable() {
			columns = append(columns, `"`+field.Column+`"`)
		}
	}

	return strings.Join(append(columns, `"created_at"`, `"updated_at"`), ", ")
}

func (m Module) HasRules() bool {
	return slices.ContainsFunc(m.Fields, func(f Field) bool { return f.Rules() != "" })
}

// FirstRequired is the column a blank form must report as missing, or "" when every field may be blank.
func (m Module) FirstRequired() string {
	for _, field := range m.Fields {
		if field.Kind != "boolean" && !field.Nullable {
			return field.Column
		}
	}

	return ""
}

func parseField(spec string) (Field, error) {
	match := fieldPattern.FindStringSubmatch(spec)
	if match == nil {
		return Field{}, fmt.Errorf("the field `%s` needs to look like name:type, with a type of string, text, integer, or boolean and an optional ? for nullable", spec)
	}

	field := Field{Column: match[1], Name: str.Studly(match[1]), Label: sentence(match[1]), Kind: match[2], Nullable: match[3] == "?"}
	if slices.Contains(reserved, field.Column) {
		return Field{}, fmt.Errorf("the field `%s` is one every module already has", field.Column)
	}
	if field.Kind == "boolean" && field.Nullable {
		return Field{}, fmt.Errorf("the boolean field `%s` can't be nullable; an unchecked box is false", field.Column)
	}

	return field, nil
}

// sentence turns snake_case into a label with only its first letter capitalized: blog_posts is "Blog posts".
func sentence(snake string) string {
	words := strings.ReplaceAll(snake, "_", " ")

	return strings.ToUpper(words[:1]) + words[1:]
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	return keys
}
