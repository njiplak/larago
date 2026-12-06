// Package csvexport streams a list's rows as a CSV download, so exporting a large table never holds the
// whole file in memory.
package csvexport

import (
	"encoding/csv"
	"io"
	"iter"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"
)

// Column is one CSV column: its header and how a row becomes its cell.
type Column[T any] struct {
	Header string
	Value  func(T) string
}

// Download streams rows as a CSV attachment named name. The rows are read as they're written, so an
// error partway through ends the download early; check the query before calling Download.
func Download[T any](name string, columns []Column[T], rows iter.Seq2[T, error]) *web.Response {
	return web.StreamDownload(name, func(w io.Writer) error {
		out := csv.NewWriter(w)

		headers := make([]string, len(columns))
		for i, column := range columns {
			headers[i] = column.Header
		}
		if err := out.Write(headers); err != nil {
			return err
		}

		for row, err := range rows {
			if err != nil {
				return err
			}

			record := make([]string, len(columns))
			for i, column := range columns {
				record[i] = cell(column.Value(row))
			}
			if err := out.Write(record); err != nil {
				return err
			}
		}

		out.Flush()

		return out.Error()
	})
}

// cell keeps a spreadsheet from running a value someone typed, like =HYPERLINK(...), as a formula. A plain
// number, even a negative one, can't be a formula, so it's left alone.
func cell(value string) string {
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return value
	}
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}

	return value
}

func Int(value int64) string {
	return strconv.FormatInt(value, 10)
}

// OptionalInt is "" for a nil number.
func OptionalInt(value *int64) string {
	if value == nil {
		return ""
	}

	return Int(*value)
}

func Bool(value bool) string {
	return strconv.FormatBool(value)
}

func Time(value time.Time) string {
	return value.Format(time.RFC3339)
}

// OptionalTime is "" for a nil time.
func OptionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}

	return Time(*value)
}

// Optional is "" for a nil string.
func Optional(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
