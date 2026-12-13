package htmltable

import (
	"bytes"
	"context"
	"encoding/json"
	"html/template"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/domonda/go-retable"
)

func ExampleWriter() {
	type Row struct {
		Status        json.RawMessage `db:"-"              col:"Status"`
		CompanyName   string          `db:"company_name"   col:"Company"`
		InternalNames []string        `db:"internal_names" col:"-"`
		CompanyID     uint64          `db:"company_id"     col:"Company ID"`
	}
	table := []Row{
		{Status: nil, CompanyName: "Company 1", InternalNames: []string{"Company 1a"}, CompanyID: 1},
		{Status: json.RawMessage(`{"ok":true}`), CompanyName: "Company 2", InternalNames: nil, CompanyID: 2},
	}

	err := NewWriter[[]Row]().
		WithHeaderRow(true).
		WithTypeFormatter(reflect.TypeFor[json.RawMessage](), JSONCellFormatter("")).
		Write(context.Background(), os.Stdout, table, "Table Title")
	if err != nil {
		panic(err)
	}

	// Output:
	// <table>
	//   <caption>Table Title</caption>
	//   <tr><th>Status</th><th>Company</th><th>Company ID</th></tr>
	//   <tr><td></td><td>Company 1</td><td>1</td></tr>
	//   <tr><td><pre>{"ok":true}</pre></td><td>Company 2</td><td>2</td></tr>
	// </table>
}

// TestWriter_WithTemplate checks that the configured templates actually reach the
// output. WithTemplate cloned the writer, assigned all three templates to the clone
// and then returned the receiver, so every custom template was silently discarded
// and the writer kept rendering the default table.
func TestWriter_WithTemplate(t *testing.T) {
	type Row struct {
		Name string
	}
	table := []Row{{Name: "a"}, {Name: "b"}}

	header := template.Must(template.New("header").Parse("<ul>\n"))
	row := template.Must(template.New("row").Parse(
		"{{range $cell := .RawCells}}  <li>{{$cell}}</li>\n{{end}}",
	))
	footer := template.Must(template.New("footer").Parse("</ul>"))

	var buf bytes.Buffer
	err := NewWriter[[]Row]().
		WithTemplate(header, row, footer).
		Write(context.Background(), &buf, table)
	require.NoError(t, err)
	require.Equal(t, "<ul>\n  <li>a</li>\n  <li>b</li>\n</ul>", buf.String())
}

// TestWriter_WithTemplateLeavesReceiverUnchanged checks the immutability contract the
// other With methods follow: the configured writer is a new value and the one it was
// derived from still renders what it did before. That contract is the reason
// WithTemplate clones at all, and returning the receiver broke both halves of it.
func TestWriter_WithTemplateLeavesReceiverUnchanged(t *testing.T) {
	type Row struct {
		Name string
	}
	table := []Row{{Name: "a"}}

	original := NewWriter[[]Row]()
	configured := original.WithTemplate(
		template.Must(template.New("header").Parse("<ul>\n")),
		template.Must(template.New("row").Parse("{{range $cell := .RawCells}}  <li>{{$cell}}</li>\n{{end}}")),
		template.Must(template.New("footer").Parse("</ul>")),
	)
	require.NotSame(t, original, configured)

	var originalBuf, configuredBuf bytes.Buffer
	require.NoError(t, original.Write(context.Background(), &originalBuf, table))
	require.NoError(t, configured.Write(context.Background(), &configuredBuf, table))

	require.Equal(t, "<table>\n  <tr><td>a</td></tr>\n</table>", originalBuf.String())
	require.Equal(t, "<ul>\n  <li>a</li>\n</ul>", configuredBuf.String())
}

// TestWriter_WithTemplateNilKeepsCurrent pins the nil contract. Before WithTemplate
// returned its clone, passing nil was harmless because the clone was discarded, so a
// caller could write WithTemplate(nil, rowTmpl, nil) to replace one template and get
// away with it. Storing the nils would turn that into a nil dereference inside
// Execute, after the rows had already been written to the caller's writer.
//
// Nil keeps the current template rather than resetting it to the package default,
// because HeaderTemplate, RowTemplate and FooterTemplate are exported: resetting is
// expressible by passing them, while keeping would not be expressible at all.
func TestWriter_WithTemplateNilKeepsCurrent(t *testing.T) {
	type Row struct {
		Name string
	}
	table := []Row{{Name: "a"}}
	rowTmpl := template.Must(template.New("row").Parse(
		"{{range $cell := .RawCells}}  <li>{{$cell}}</li>\n{{end}}",
	))

	t.Run("all nil renders the defaults", func(t *testing.T) {
		var buf bytes.Buffer
		err := NewWriter[[]Row]().
			WithTemplate(nil, nil, nil).
			Write(context.Background(), &buf, table)
		require.NoError(t, err)
		require.Equal(t, "<table>\n  <tr><td>a</td></tr>\n</table>", buf.String())
	})

	t.Run("row only keeps the default header and footer", func(t *testing.T) {
		var buf bytes.Buffer
		err := NewWriter[[]Row]().
			WithTemplate(nil, rowTmpl, nil).
			Write(context.Background(), &buf, table)
		require.NoError(t, err)
		require.Equal(t, "<table>\n  <li>a</li>\n</table>", buf.String())
	})

	t.Run("nil does not undo an earlier call", func(t *testing.T) {
		var buf bytes.Buffer
		err := NewWriter[[]Row]().
			WithTemplate(nil, rowTmpl, nil).
			WithTemplate(nil, nil, nil).
			Write(context.Background(), &buf, table)
		require.NoError(t, err)
		require.Equal(t, "<table>\n  <li>a</li>\n</table>", buf.String())
	})

	t.Run("the package default is still reachable explicitly", func(t *testing.T) {
		var buf bytes.Buffer
		err := NewWriter[[]Row]().
			WithTemplate(nil, rowTmpl, nil).
			WithTemplate(nil, RowTemplate, nil).
			Write(context.Background(), &buf, table)
		require.NoError(t, err)
		require.Equal(t, "<table>\n  <tr><td>a</td></tr>\n</table>", buf.String())
	})
}

// TestWriter_WithTemplateExecuteError pins what a caller gets when a custom template
// fails at execution, which is reachable for the first time now that the templates are
// applied. The error is returned, but the header is already on the writer, so the
// caller holds a truncated fragment and must not use it.
func TestWriter_WithTemplateExecuteError(t *testing.T) {
	type Row struct {
		Name string
	}
	broken := template.Must(template.New("row").Parse("{{.NoSuchField}}"))

	var buf bytes.Buffer
	err := NewWriter[[]Row]().
		WithTemplate(nil, broken, nil).
		Write(context.Background(), &buf, []Row{{Name: "a"}})
	require.Error(t, err)
	require.Contains(t, err.Error(), "NoSuchField")
	require.Equal(t, "<table>\n", buf.String(), "no row content and no closing tag may reach the caller")
}

// TestWriter_PointerToNullValue pins the html side of the IsNullLike change:
// a non-nil pointer to a null-like value is rendered as the nil value
// instead of the printed pointed-to value.
func TestWriter_PointerToNullValue(t *testing.T) {
	type row struct{ Time *time.Time }
	var zeroTime time.Time
	var dest bytes.Buffer
	err := NewWriter[[]row]().
		WithNilValue("<i>null</i>").
		Write(context.Background(), &dest, []row{{Time: &zeroTime}})
	require.NoError(t, err)
	require.Contains(t, dest.String(), "<td><i>null</i></td>")
	require.NotContains(t, dest.String(), "0001-01-01")
}

// TestWriter_NilColumnFormatterFuncRemoves: WithColumnFormatterFunc(i, nil)
// removes the column formatter as documented, instead of storing a nil func
// that panicked on the first cell.
func TestWriter_NilColumnFormatterFuncRemoves(t *testing.T) {
	view := &retable.AnyValuesView{Cols: []string{"A"}, Rows: [][]any{{42}}}
	writer := NewWriter[any]().
		WithColumnFormatterFunc(0, func(context.Context, retable.View, int, int) (string, bool, error) {
			return "FORMATTED", false, nil
		}).
		WithColumnFormatterFunc(0, nil)
	var dest bytes.Buffer
	require.NotPanics(t, func() {
		require.NoError(t, writer.WriteView(context.Background(), &dest, view))
	})
	require.Contains(t, dest.String(), "<td>42</td>")
	require.NotContains(t, dest.String(), "FORMATTED")
}
