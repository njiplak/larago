package scaffold

import (
	"fmt"
	"strings"
)

// Field is one of a module's columns, of kind string, text, integer, or boolean.
type Field struct {
	Column   string // published_at
	Name     string // PublishedAt
	Label    string // Published at
	Kind     string
	Nullable bool
}

func (f Field) GoType() string {
	types := map[string]string{"string": "string", "text": "string", "integer": "int64", "boolean": "bool"}
	if f.Nullable {
		return "*" + types[f.Kind]
	}

	return types[f.Kind]
}

func (f Field) ColumnCall() string {
	calls := map[string]string{
		"string":  `table.String(%q)`,
		"text":    `table.Text(%q)`,
		"integer": `table.BigInteger(%q)`,
		"boolean": `table.Boolean(%q).Default(false)`,
	}
	call := fmt.Sprintf(calls[f.Kind], f.Column)
	if f.Nullable {
		call += ".Nullable()"
	}

	return call
}

// Rules are the field's validation rules. Required lets 0 and false through, so it only rejects a
// field the form left out or blank.
func (f Field) Rules() string {
	var rules []string
	if !f.Nullable && f.Kind != "boolean" {
		rules = append(rules, "rule.Required")
	}
	if f.Kind == "string" {
		rules = append(rules, "rule.Max(255)")
	}

	return strings.Join(rules, ", ")
}

func (f Field) Sortable() bool {
	return f.Kind != "text"
}

func (f Field) TSType() string {
	types := map[string]string{"string": "string", "text": "string", "integer": "number", "boolean": "boolean"}
	if f.Nullable {
		return types[f.Kind] + " | null"
	}

	return types[f.Kind]
}

func (f Field) Zod() string {
	missing := "Enter a " + strings.ToLower(f.Label) + "."
	switch {
	case f.Kind == "boolean":
		return "z.boolean()"
	case f.Kind == "integer" && f.Nullable:
		return "z.number().nullable()"
	case f.Kind == "integer":
		return "z.number({ error: 'Enter a number.' })"
	case f.Kind == "string" && f.Nullable:
		return "z.string().max(255)"
	case f.Kind == "string":
		return fmt.Sprintf("z.string().trim().min(1, '%s').max(255)", missing)
	case f.Nullable:
		return "z.string()"
	default:
		return fmt.Sprintf("z.string().trim().min(1, '%s')", missing)
	}
}

// Default is the form's starting value: the record's, or an empty one on the create form.
func (f Field) Default(record string) string {
	value := record + "?." + f.Column
	switch f.Kind {
	case "integer":
		return value + " ?? (null as number | null)"
	case "boolean":
		return value + " ?? false"
	default:
		return value + " ?? ''"
	}
}

func (f Field) Input() string {
	components := map[string]string{"string": "TextField", "text": "TextField", "integer": "NumberField", "boolean": "CheckboxField"}

	return fmt.Sprintf("<field.%s label=%q />", components[f.Kind], f.Label)
}

// Cell renders the field in a list row named row.
func (f Field) Cell(row string) string {
	value := row + "." + f.Column
	switch {
	case f.Kind == "boolean":
		return fmt.Sprintf("(%s ? 'Yes' : 'No')", value)
	case f.Nullable:
		return value + " ?? '—'"
	default:
		return value
	}
}

// CSVValue is the field of the record named record as an exported cell.
func (f Field) CSVValue(record string) string {
	value := record + "." + f.Name
	switch {
	case f.Kind == "boolean":
		return "csvexport.Bool(" + value + ")"
	case f.Kind == "integer" && f.Nullable:
		return "csvexport.OptionalInt(" + value + ")"
	case f.Kind == "integer":
		return "csvexport.Int(" + value + ")"
	case f.Nullable:
		return "csvexport.Optional(" + value + ")"
	default:
		return value
	}
}

func (f Field) FakeValue() string {
	values := map[string]string{
		"string":  "fake.Words(3)",
		"text":    "fake.Paragraph()",
		"integer": "int64(fake.Number(1, 1000))",
		"boolean": "fake.Boolean(50)",
	}

	return values[f.Kind]
}

// SampleInput is the value the feature test submits in the form.
func (f Field) SampleInput() string {
	switch f.Kind {
	case "integer":
		return `"42"`
	case "boolean":
		return `"1"`
	default:
		return fmt.Sprintf("%q", "Sample "+strings.ToLower(f.Label))
	}
}

// SampleStored is SampleInput as the database holds it.
func (f Field) SampleStored() string {
	switch f.Kind {
	case "integer":
		return "42"
	case "boolean":
		return "true"
	default:
		return f.SampleInput()
	}
}
