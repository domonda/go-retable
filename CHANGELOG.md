# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [1.0.0-beta.4] - 2026-11-24

Adds what importing tables typed by people needs. Column titles can match
loosely, the closest of several matching columns wins, the title row is found
in CSV and spreadsheet rows alike, CSV files can start with the UTF-8 byte
order mark that Excel needs, `exceltable` returns panics as `PanicError` too,
and sheet names can be made unique. The new options are off by default. Three
behaviours of 1.0.0-beta.3 change, see Changed. The root module and
`exceltable` are tagged in lockstep.

### Added

- `StructFieldNaming.TitleMatcher` matches view column titles to struct field
  titles with a function instead of exact equality, and `TrimEqualFold` is the
  function for titles typed by people, which trims surrounding whitespace and
  ignores case. `ColumnStructFieldValue`, `ViewToStructSlice` including its
  `requiredCols`, and the `csvtable` `Read*ToStructSlice` functions use it
  through the new `StructFieldNaming.ColumnTitlesMatch`. A nil `TitleMatcher` keeps
  the exact matching, so existing namings are unchanged. `WithTitleMatcher` sets
  it on a copy, on `StructFieldNaming` and on `StructRowsViewer`.
- `TrimEqual` is the `TitleMatcher` between exact matching and `TrimEqualFold`:
  surrounding whitespace trimmed, case sensitive.
- When several columns of a table match the title of one struct field,
  `ViewToStructSlice` and `FindTitleRow` take the closest match whatever the
  column order: a title equal to the field title, before one equal without
  surrounding whitespace, before one that also differs in case, before one only
  `TitleMatcher` accepts. Of equally close columns the last one wins, or the
  first one with `StructFieldNaming.PreferFirstColumn`, set with
  `WithPreferFirstColumn`. `StructFieldNaming.DisallowAmbiguousTitles`, set
  with `WithDisallowAmbiguousTitles`, makes all of it an error wrapping
  `ErrAmbiguousColumnTitle` instead, also when one column matches several
  fields.
- `StructFieldNaming.FindTitleRow` finds the column titles row in raw rows as
  the first row containing every column title of a struct, in any order and
  with any number of cells, and returns the cell index of each title.
  `DetectTableBounds` instead takes the best match among the rows of
  the majority column count.
- `StructFieldNaming.DetectTableBounds` and the type `TableBounds` bring the
  table detection of `csvtable` to the root package, so that the rows of a
  spreadsheet or any other format find their table like CSV rows do. It
  compares the expected titles the way the naming does, with its
  `TitleMatcher`. `csvtable.TableBounds` is now an alias of the root type and
  `csvtable.DetectTableBounds` calls the method of a naming with
  `TrimEqualFold`, so both work as before.
- `PanicError` is the error for a recovered panic, with the package that
  recovered it, the panic value, which it wraps if it is an error, and the
  stack trace in its `Stack` field. `NewPanicError` creates one in a deferred
  function.
- `StructFieldNaming.CheckUniqueColumns` reports two fields whose column titles
  match each other with `ErrDuplicateColumnTitle`. `FindTitleRow` runs it, and
  `ViewToStructSlice` does for a naming with a `TitleMatcher`, where such a pair
  would fill the first field from the column of the second without an error.
- `csvtable.Writer.WithUTF8BOM` starts the output of `Write`,
  `WriteWithViewer` and `WriteView`, padded or not, with the UTF-8 byte order
  mark `"\xEF\xBB\xBF"`, so that Excel opens the file as UTF-8. The mark is
  written together with the first row, so an error or a panic before it
  leaves the destination untouched, as without the mark. With an
  encoder set by `WithEncoder` writing returns `ErrUTF8BOMWithEncoder` instead,
  because the mark would misdeclare the encoded output. `csvtable` removes the
  mark when reading; `encoding/csv` does not.
- `exceltable.Workbook.UniqueSheetName` returns a sheet name that does not
  collide with the sheets of the workbook, for names from data like cost
  center numbers: the sanitized name, or the trimmed name followed by " (2)",
  " (3)" and so on, cut to whole runes so that the number always fits into
  Excel's 31 UTF-16 code units. `WriteSheet` and `WriteViewSheet` keep
  returning `ErrDuplicateSheetName` for a colliding name. The name is not
  reserved, so write each sheet before asking for the next name.

### Changed

- Recovered panics are returned as `*PanicError`, and their message no longer
  ends with the stack trace: `csvtable: panic: <value>` from the `csvtable`
  parse and read functions and `retable: panic: <value>` from `SmartAssign`,
  where the stack trace followed on the next lines. Get the stack trace from
  the `Stack` field with `errors.As` to log it. The message can now be shown
  to a user, and an error that wraps it stays on one line.
- The `csvtable` `Read*ToStructSlice` functions locate the column titles row
  with the title matching of the passed naming, like they assign the columns
  afterwards, instead of always comparing trimmed and without case. A title
  that only the naming's `TitleMatcher` accepts now finds the row, and an
  exact naming no longer takes a header line as titles that matches only
  without case. Every file that was read without error is read the same.
- `ViewToStructSlice`, and with it the `csvtable` `Read*ToStructSlice`
  functions, reads a table with several columns of the same name differently.
  It assigned every one of them in turn, so the last column won even with an
  empty cell. Now the field is assigned once per row from the last of these
  columns whose cell has content, and from the last column only if none has.
  A cell is without content if it is null-like or a string of only whitespace;
  a panic of its `IsNull`, `IsZero` or `Value` method is returned as
  `*PanicError`.
  Only the assigned cell is converted and validated, so an invalid value in a
  column that loses no longer fails the import. Tables without such columns
  are read as before.
- `ViewToStructSlice` finds the struct field of every column once instead of
  for every cell, which makes it about four times faster for a table of 1,000
  rows and 20 columns.

### Fixed

- An embedded type that is not a struct, like a named string type or an
  interface, is no column. Reading with `StructFieldNaming.Columns`,
  `ColumnStructFieldValue` and `ViewToStructSlice` skips it instead of
  panicking with "expected struct or pointer to struct", and writing with
  `StructRowsViewer` and the `StructFieldTypes`, `StructFieldReflectValues`
  and `StructFieldAnyValues` functions it uses skips it instead of panicking
  with "Fields of non-struct type".
- `ViewToStructSlice` allocates the nil pointer of an embedded struct, like
  `*Address`, when it assigns one of its fields, instead of panicking with
  "indirection through nil pointer to embedded struct". The pointer of an
  unexported embedded struct type can't be set and is an error.
  `ColumnStructFieldValue` returns an invalid `reflect.Value` for a field of a
  nil embedded struct pointer instead of panicking.
- `exceltable`: a panic while writing a sheet, for example of a
  `CellFormatter` or the `Viewer`, is returned as error by `Write`,
  `WriteView`, `WriteSheet` and `WriteViewSheet` as a `retable.PanicError`
  with the message `exceltable: panic: ` and the panic value, like by the
  `csvtable` parse functions. A panic after the sheet was added
  fails the `Workbook` like an error, so that `WriteTo` never writes the
  incomplete sheet; a panic before leaves it usable.
- `CallValidateMethod` puts the value into the error for a `Valid() bool`
  method that returns false, as in `value 0 of type main.Age is not valid`.
  The format string had the `#` flag after the argument index, so the message
  read `value {%!#(int=0)}v of type main.Age is not valid`.

### CI

- The `Go` workflow tests with `-race` and lints every module of `go.work`
  with golangci-lint and its default linters, configured in `.golangci.yml`.
  `./test-workspace.sh` passes its arguments on to `go test`.
- gosec ran on pushes to `master` only, which does not exist, so it had never
  run. The new `Security` workflow runs gosec and govulncheck on both modules
  for pushes and pull requests to `main` and weekly.
- CodeQL uses `github/codeql-action` v4 instead of the retired v1.

## [1.0.0-beta.3] - 2026-11-17

Makes `csvtable` safe to replace `github.com/domonda/go-structtable/csv`
with for customer uploads: its parse and read functions return panics as
errors again, and the parser fixes `go-structtable` made after porting it are
ported back. The root module and `exceltable` are tagged in lockstep, as
`v1.0.0-beta.3` and `exceltable/v1.0.0-beta.3`:

```sh
go get github.com/domonda/go-retable@v1.0.0-beta.3 github.com/domonda/go-retable/exceltable@v1.0.0-beta.3
```

### Fixed

- `csvtable`: the parse and read entry points (`ParseDetectFormat`,
  `ParseWithFormat`, `ReadStringsToStructSlice` and the four
  `Read*ToStructSlice` variants) never panic, they return a panic as an error
  with the prefix `csvtable: panic`, wrapping an error value with `%w`, followed
  by the stack trace of the panic like `go-errs.AsErrorWithDebugStack`. This
  restores the guard of the `go-structtable/csv` functions they replaced, so
  callers parsing uploaded files no longer have to add their own. A panic of a
  caller-supplied reader or validate func is returned the same way.
- `SmartAssign` keeps the panic it recovers: the error now has the prefix
  `retable: panic`, wraps an error panic value with `%w` and carries the stack
  trace, instead of only the `%+v` text of the value. This covers a panicking
  `Scanner`, `Parser` or `Formatter` passed to it, including through the
  `csvtable` `Read*ToStructSlice` functions and `ViewToStructSlice`.
- `csvtable`: three parsing bugs that `go-structtable` v0.1.0 fixed after
  porting this parser, so that replacing `go-structtable/csv` with `csvtable`
  no longer reintroduces them:
  - Separator detection leaves out the records a candidate does not separate
    when it scores that candidate, so the single column header and trailer
    lines of a table no longer outvote it. A bank statement with more
    preamble and trailer lines than data rows was detected as comma separated
    and split on the decimal commas of its amounts instead of on its
    semicolons. A candidate scored that way has to separate at least two
    records and a fifth of all records, so a `;`, tab or `|` inside one value
    of a single column file does not become the separator and cut that value.
    A title line above a single separated line has the same shape and is no
    longer split either: `Kontoauszug\nDatum;Text;Betrag\n` keeps `,`.
  - A second value with newlines in the same row no longer gains one extra
    newline per line the first value spans: `A;"x\ny";"p\nq"` parsed the
    last value as `"p\n\nq"`.
  - Parsing no longer takes time quadratic in the size of the file when many
    values open a quote that is never closed, whether on separate lines or
    in one long row like a file with bare carriage return line endings.
    16,000 lines like `"x;y` took 3.7 s and now take 4 ms. The fields of a
    row are also joined forward instead of being compacted in place, which
    was quadratic for rows whose quoted values hold the separator, and a row
    no longer keeps a slot for every separator inside its quoted values.

## [1.0.0-beta.2] - 2026-11-17

Adds an `.xlsx` writer to `exceltable`, so that consumers can drop the
deprecated `github.com/domonda/go-structtable` and its `excel.Renderer`.
The root module and `exceltable` are tagged in lockstep, as
`v1.0.0-beta.2` and `exceltable/v1.0.0-beta.2`. `exceltable` beta.2 uses
root API added in beta.2 (`ReflectTypeDispatcher`), so upgrade both
together:

```sh
go get github.com/domonda/go-retable@v1.0.0-beta.2 github.com/domonda/go-retable/exceltable@v1.0.0-beta.2
```

### Added

- `exceltable.Writer[T]`, `exceltable.Workbook` and `exceltable.Cell`: write
  tables as sheets with typed cells, so numbers stay numbers and dates stay
  Excel dates. The writer has the builder shape of `csvtable.Writer` and
  `htmltable.Writer`: column, type, interface and kind formatters, header row
  and header font, time format (`dd.mm.yyyy hh:mm:ss`), duration format
  (`[h]:mm:ss`) and nil value. Formatters implement `exceltable.CellFormatter`
  and return a `Cell` (`StringCell`, `NumberCell` with a number format code,
  `BoolCell`, `DateTimeCell`), falling through on `errors.ErrUnsupported`.
  `StringCellFormatter` adapts a csv/html string formatter.
  - Several sheets go into one `Workbook`, one after another, each with its
    own row type. Sheet names are sanitized for Excel: trimmed, empty becomes
    `UNNAMED`, `\ / ? * [ ] :` and an apostrophe at either end become `_`, and
    a name longer than 31 UTF-16 units is cut to 30 plus `…`. A name that
    collides with an existing sheet, ignoring case, returns
    `exceltable.ErrDuplicateSheetName` instead of merging the rows into it.
    A table with more rows (1,048,576 including the header) or columns
    (16,384) than an Excel sheet holds returns an error before any cell is
    converted, and the workbook stays usable.
  - Date serials use the 1900 date system and the same arithmetic as
    `github.com/tealeg/xlsx/v3`, so they equal the ones go-structtable wrote
    to Excel's 15 significant digits, about 9 µs for current dates. A stored
    serial never moves into the next day.
    Every number is stored rounded to those 15 digits; excelize v2.11.1
    would otherwise cut off the rest and store one hour as slightly less.
    A time is written as its wall clock in its own location; a zero time is
    an empty cell. A duration is a fraction of a day. Unlike tealeg/xlsx,
    dates before 1900-03-01 get Excel's serials (1900-01-01 is 1), and what
    Excel cannot display is written as text that reads back. A time before
    1900 or after 9999 becomes `2006-01-02T15:04:05.999999999`, and a
    negative duration `-H:MM:SS[.fraction]`.
  - Number kinds come before `fmt.Stringer`, so a number type with a
    `String` method stays a number that Excel can sum. csvtable and
    htmltable write the `String` result, so an enum like `time.Month` is
    `March` there and `3` here unless a formatter is registered for it.
  - Format codes are stored as given and never mapped onto Excel's built-in
    formats, which Excel displays per the reader's locale.
  - After a sheet failed midway, for example by a formatter error or a
    cancelled context, the workbook returns that error from every further
    write, so a truncated file is never produced. A closed workbook refuses
    writes the same way.
  - `exceltable.ContentType`, the MIME type of `.xlsx` files.
- `retable.ReflectTypeDispatcher[F]`: the type, interface and kind lookup that
  `ReflectTypeCellFormatter` and the exceltable writer share. Interfaces are
  tried in registration order. `CellCandidates` yields the formatters for a
  view cell together with the view to call each with, looking through
  pointers and interface-typed fields.
- `StringParser.ParseDuration` also accepts the clock form
  `[-]H:MM:SS[.fraction]`, which is how spreadsheets display durations, so
  durations written by the exceltable writer read back, to the precision
  of the duration format. The default `[h]:mm:ss` rounds to whole seconds,
  and `[h]:mm:ss.000` keeps milliseconds. `SmartAssign` parses the clock form
  only into `time.Duration` and `*time.Duration`, not into other defined
  `int64` types, so a time of day like `12:30:00` in a `type Bytes int64`
  column stays an error.

### Changed

- **Breaking:** `retable.IsNullLike`, the null check of csvtable, htmltable,
  exceltable and `TryFormattersOrSprint`, looks through pointers and
  interfaces and finds `IsNull`, `IsZero` and `driver.Valuer` methods with
  pointer receivers. These are now null-like and written as the nil value:
  a non-nil pointer to a null-like value (a `*time.Time` pointing to the zero
  time used to be written as `0001-01-01 00:00:00 +0000 UTC`), a `**T`
  pointing to a nil `*T`, an interface holding a typed nil pointer, and a
  value whose `IsNull` or `IsZero` has a pointer receiver. A value of an
  unexported struct field reports false instead of panicking. A self
  referential value, like an `any` holding a pointer to itself, reports
  false instead of looping forever.
- `ReflectTypeCellFormatter` tries interface formatters in registration order;
  it used to iterate a map, so a type implementing two registered interfaces
  was formatted by either of them at random. For a struct field of interface
  type that matched nothing, it now tries the formatters of the dynamic type of
  the value. A nil formatter passed to `WithTypeFormatter`,
  `WithInterfaceTypeFormatter` or `WithKindFormatter` (also on the csvtable and
  htmltable writers) removes the registration instead of making the write
  panic, and `WithInterfaceTypeFormatter` panics at once for a type that is not
  an interface.
- CI runs the tests of every workspace module, including `exceltable`.
- Dependencies updated: `golang.org/x/text` v0.43.0 to v0.44.0,
  `github.com/xuri/excelize/v2` v2.11.0 to v2.11.1, and the indirect
  `go.yaml.in/yaml/v3`, `golang.org/x/crypto`, `golang.org/x/net` and
  `github.com/xuri/efp` requirements of `exceltable`.

### Removed

- **Breaking:** The exported fields `Types`, `InterfaceTypes` and `Kinds` of
  `ReflectTypeCellFormatter`. Register formatters with its `With*` methods;
  `Default` stays.

### Fixed

- A nil element of a slice of struct pointers, like `[]*Invoice{nil}`, and the
  fields of a nil embedded struct pointer are null cells: `Cell` returns nil and
  `ReflectCell` an invalid `reflect.Value`, which every writer renders as its
  nil value. Writing such a table with csvtable, htmltable or exceltable used
  to panic in `reflect`. `StructFieldReflectValues`, `StructFieldAnyValues` and
  their `Indexed` variants return nil values for a nil struct pointer.
- `StructRowsViewer.NewView`, and with it every writer's default viewer,
  accepts an array of structs, as documented. It returned
  `table must be slice or array kind` for every array.
- `csvtable.Writer` and `htmltable.Writer`: `WithColumnFormatterFunc(i, nil)`
  removes the column formatter, as documented. It stored the nil func, and
  writing the table panicked on the first cell of the column.

## [1.0.0-beta.1] - 2026-10-26

The first tagged release, as `v1.0.0-beta.1` for the root module and
`exceltable/v1.0.0-beta.1` for the submodule. Every release before it was a
merge to `main` that consumers resolved as a pseudo-version. `go get` selects a
prerelease only when it is asked for by name, so nobody on a pseudo-version is
moved onto it:

```sh
go get github.com/domonda/go-retable@v1.0.0-beta.1
```

It settles the exported names that v1.0.0 will make permanent. A later beta can
still change names, because the decisions listed under "v1 release" and "v1 API
design" in `TODOS.md` are open.

### Changed

- **Breaking:** `View.Columns()` is now `View.ColumnNames()`, and `View` gains
  `NumColumns() int`. The old name read as if it returned the columns rather
  than their names, and without a count in the interface every caller wrote
  `len(view.Columns())`, which made composite views such as `ExtraColsView`
  concatenate a slice of names just to count it.

  Every view in the module implements both methods. A `View` implemented
  outside the module has to rename `Columns` and add `NumColumns`.
  `FilteredView.NumCols()` is renamed `NumColumns()` to match. Methods named
  `Columns` that are not part of `View` keep their name:
  `StructFieldNaming.Columns`, and `sqltable.Rows.Columns`, which mirrors
  `*sql.Rows`.

- **Breaking:** The `Tit` field of `StringsView`, `HeaderView`, `AnyValuesView`,
  `ReflectValuesView` and `SingleReflectValueView` is now `TableTitle`. It
  cannot be `Title`, because that is the name of the `View` method returning it.

- **Breaking:** `ExtraRowView` is now `ExtraRowsView`, matching `ExtraColsView`
  and the documentation of `View`, which already called it that.

- **Breaking:** `csvtable.ReadFileWithFormatToStructSlice` and
  `csvtable.ReadFileDetectFormatToStructSlice` take an `io.Reader` instead of an
  `fs.FileReader` from `github.com/ungerik/go-fs`. Both read their input to the
  end before parsing, so an open `*os.File` or any other reader works. A caller
  holding an `fs.FileReader` can pass the result of its `ReadAll` to
  `ReadBytesWithFormatToStructSlice` or `ReadBytesDetectFormatToStructSlice`.
  The names still say `File`; whether that changes is one of the open decisions
  in `TODOS.md`.

- Dependencies updated: `golang.org/x/text` v0.41.0 to v0.43.0, and the indirect
  `golang.org/x/crypto`, `golang.org/x/net`, `mscfb` and `efp` requirements of
  `exceltable`.

### Removed

- The dependency on `github.com/ungerik/go-fs`. Its only use was the
  `fs.FileReader` parameter of the two `csvtable` functions above, and it is
  itself untagged, so a change to it could have broken a tagged retable.
  `fsnotify`, `pkg/xattr` and `golang.org/x/sys` go with it, because only go-fs
  required them.

### Fixed

- A position outside a view is nil in the two decorators that panicked for it,
  which is what `View.Cell` and `ReflectCellView.ReflectCell` document for every
  implementation. A caller cannot tell a decorated view from an undecorated one
  through the interface, so the two had to be reachable the same way.

  - `DerefView` called `reflect.Value.Elem` on whatever the source returned, and
    the source returns the invalid zero `reflect.Value` for a position it does
    not have, which made `Cell` and `ReflectCell` panic with "call of
    reflect.Value.Elem on zero Value" instead of returning nil. A cell holding a
    nil interface arrives as that same invalid value and is now nil as well. The
    panics the decorator documents are unchanged: a cell that is not a pointer or
    interface, and a nil pointer read through `Cell`, both still panic, because
    they are about what a cell contains rather than about whether it exists.
  - `FilteredView.ColumnNames` indexed the source column names with each
    `ColumnMapping` entry unchecked, so an index outside the source panicked with
    a runtime index error while `Cell` returned nil for the same column. An index
    outside the source is now an empty column name and a nil cell. It keeps its
    place in the mapping, so a mistyped index shows one empty column instead of
    shifting every column after it, and `Cell` no longer passes an index it knows
    is out of range down to the source.

## 2026-09-03

Released by merging to `main`. Not tagged: this repository carries no version
tags, so consumers resolve it as a pseudo-version of the `main` commit.

### Added

- The defaults accept more of what a table source actually writes, without
  dropping anything they accepted before. A spelling belongs in a default when
  it has a single possible reading in the destination it is parsed into, so
  accepting it cannot read a cell wrong; a source that means something else by
  one of them says so on the field.

  - Booleans gain `on`, `off` and `y`, `n` with their case variants, which
    settings tables and questionnaire exports write.
  - Nil strings gain `None`, `N/A`, `n/a` and `NA`, so the absent value of Go,
    SQL, JSON, Python and a spreadsheet all read as nil. A lone `-` is
    deliberately not among them: in a numeric column it is as likely to be a
    malformed number as a placeholder, and reading it as nil would assign `0` to
    a cell nobody checked. Neither is `NaN`, which is a float value `strconv`
    parses.
  - Time formats gain `2006-01-02T15:04:05`, the ISO layout without a zone that
    JSON without one writes, and `2006-01-02 15:04:05-07:00` and
    `2006-01-02 15:04:05-07`, which is how PostgreSQL writes a `timestamptz`.

- `retable.StringParser.StdlibFloatsOnly` parses floats with `strconv.ParseFloat`
  alone, skipping the locale-aware fallback
  that reads `"1.234,56"` and `"1,234.56"` as `1234.56`. The zero value keeps
  the fallback, so nothing changes for a parser that does not set it.

  It exists for a source that writes its numbers in one known machine format,
  where a decimal comma means the cell is corrupt rather than German. The
  fallback guesses a value for such a cell instead of failing the row, and the
  guess can be off by a factor of a thousand: `1,234` reads as 1.234 where 1234
  was meant. Opting out of it previously required embedding `*StringParser` in
  an own type and overriding the method, which a parser unmarshalled from a
  configuration file cannot do — the field carries a `json:"stdlibFloatsOnly"` tag
  like every other field of the struct.

  It is the standard library's parsing and not a validating one, so what
  `strconv` accepts is accepted: `NaN`, `inf`, `1_000.5` and `0x1p-2` parse, and
  a cell padded to `" 3.14"` by its export is rejected because `strconv` does
  not trim while the fallback does.

### Security

- `htmltable.JSONCellFormatter` HTML-escapes its JSON for every input type. The
  formatter returns raw HTML, so its output goes into the document verbatim, but
  only the `default` branch was escaped, and only as a side effect of
  `json.Marshal` escaping `&`, `<` and `>` by itself. `json.Compact` and
  `json.Indent` do not escape, so a cell arriving as `json.RawMessage`, `string`,
  `[]byte` or a `json.Marshaler` that does not escape passed straight through: a
  value containing `</pre><script>` closed the `<pre>` element early and the rest
  of it ran as markup. `json.RawMessage` is the type the package's own example
  formats, so the documented usage was the vulnerable one.

  The escaping now happens on the finished JSON, so it covers every input type
  instead of whichever one happened to route through `json.Marshal`.

- `htmltable.HTMLSpanClassCellFormatter` escapes its class. The class is
  interpolated into a quoted attribute and only the cell value was escaped, so a
  class containing a quote could end the attribute and add another one: a class
  of `x' onmouseover='alert(1)` produced a live event handler. The class comes
  from calling code rather than from the table data, so this was not reachable
  from cell values, but nothing pinned that.

### Changed

- Marshaling inside `htmltable.JSONCellFormatter` uses a `json.Encoder` with
  `SetEscapeHTML(false)`, because escaping twice would be wrong. For a value the
  formatter marshals itself, `&`, `<` and `>` are now readable: a browser renders
  `{"name":"Meier & Co"}` where it previously showed `{"name":"Meier \u0026 Co"}`.
  JSON that arrives already marshaled keeps whatever escapes it literally
  carries. A `MarshalJSON` built on `json.Marshal` escapes on its own, so that
  branch still renders `\u0026`; a `json.RawMessage`, `string` or `[]byte` holding
  hand written or database sourced JSON never went through such a marshaler and
  renders the `&` it actually contains.

  The escaping is scoped to the `<pre>` text context, where only `&`, `<` and `>`
  can end the text node, rather than using `template.HTMLEscapeString`, which
  also escapes the quotes that JSON puts around every key and every string value.
  **Output bytes are therefore unchanged for JSON containing none of `&`, `<` and
  `>`** and a fixture asserting `<pre>{"ok":true}</pre>` keeps passing. Where
  those three do appear the output changes, which is the point of the fix.

### Fixed

- A string that no `Parser` could convert is reported with the reason it was
  rejected. The string to int, uint, float, bool, time and duration cases of
  `SmartAssign` discarded the parse error, so a malformed cell and a struct
  field wired to the wrong column type both failed with
  `unsupported operation: assigning string "" to int64` and `errors.Is` could
  not separate them, although they need opposite fixes. The reason is now
  joined into that error, so `errors.Is(err, strconv.ErrSyntax)` works and the
  message names it, while `errors.Is(err, errors.ErrUnsupported)` stays true.

  That last part is why it is joined rather than returned: the conversion
  strategies of `SmartAssign` recurse and continue on
  `errors.ErrUnsupported`, and one of them depends on a failed parse falling
  through — `ParseDuration` rejects `"90"` for having no unit and the integer
  parsing below is what makes it 90 nanoseconds. A pointer destination reports
  the type the caller declared rather than the pointed-to type of its
  recursion.

- `htmltable.Writer.WithTemplate` applies the templates it's given. It cloned the
  writer, assigned all three templates to the clone and then returned the
  receiver, so every custom template was silently discarded and the writer kept
  rendering the default table. It also broke the immutability contract the other
  `With` methods follow, because `w.WithTemplate(...) == w` was true. An audit of
  `htmltable/writer.go`, `csvtable/writer.go` and `structrowsviewer.go` found no
  other instance: every other `With` method that doesn't return a clone delegates
  to one that does.

  **A consumer already calling `WithTemplate` will see its HTML change**, because
  the templates it passed now take effect where before they were ignored.

  A nil argument leaves that template unchanged instead of being stored, which is
  new. Before this fix nil was harmless, since the clone holding it was thrown
  away; storing it would have turned `WithTemplate(nil, rowTmpl, nil)`, a
  reasonable way to replace one template, into a nil dereference inside
  `Execute` after the rows had already been written. Nil keeps rather than
  resets, because `HeaderTemplate`, `RowTemplate` and `FooterTemplate` are
  exported: resetting stays expressible by passing them, keeping would not be
  expressible at all.

  Custom templates are reachable for the first time, so it's worth being precise
  about what that does and doesn't change for escaping. Cells arrive as
  `template.HTML` values in `RawCells`, already escaped by the writer unless
  their formatter returned raw output, and `html/template` then applies its own
  contextual escaping on top. It re-escapes for attribute contexts and for
  executable script contexts, so a cell placed in `title='...'` has its quotes
  escaped and one placed in `<script>` is JS-encoded. It does not re-escape in
  ordinary element content, nor in `<template>`, `<noscript>` or
  `<script type="text/template">`, where content is emitted verbatim. That only
  matters for a formatter that returned raw output, which is the documented
  trusted-content escape hatch; a non-raw cell was already escaped by the writer
  and stays inert everywhere.

- The documentation for the `raw` result describes what it does. It said raw
  meant the string "can be used directly in the output format without escaping
  or sanitization", which reads as a claim about the string rather than as the
  instruction it is: raw switches the *writer's* escaping off, and the formatter
  inherits the job. That framing is what produced the `JSONCellFormatter` hole
  fixed above, where returning raw output and leaning on an incidental
  `json.Marshal` escape looked reasonable.

  Reworded at the definition and at every restatement of it, so the wrong model
  is not left canonical anywhere: the `CellFormatter` interface doc and its
  `FormatCell` method doc, `PrintfCellFormatter`, `SprintCellFormatter` and
  `CellFormatterFromFormatter` in `formatter.go`. The wording is now writer
  relative rather than HTML relative, because the interface serves `csvtable`
  too, where raw means skipping RFC 4180 quoting rather than HTML escaping.

- The `PrintfRawCellFormatter` documentation no longer claims its output
  "doesn't need sanitization". It interpolates the cell value into the format
  string without escaping and marks the result raw, so a value containing markup
  reaches the document as markup. It now carries the same "only use this for
  trusted content" warning as `Writer.WithRawColumn` and
  `WithTypeFormatterReflectRawFunc`. Behavior is unchanged: this is a deliberate
  escape hatch, and the documentation was the part that was wrong.

## 2026-09-02

Released by merging to `main`. Not tagged: this repository carries no version
tags, so consumers resolve it as a pseudo-version of the `main` commit.

### Fixed

- A numeric cell that does not fit its destination is reported instead of
  silently becoming a different number. `reflect.Value.Convert` applies Go's
  conversion rules, which truncate and wrap without complaining, so
  `int64(300)` into an `int8` was 44, `float64(1234.56)` into an `int` was 1234
  with the cents gone, `int64(-1)` into a `uint8` was 255 and a float too large
  for its destination became an infinity. The string side of `SmartAssign`
  already reported all of these, so which behavior a caller got depended only on
  whether the `View` held strings or numbers: the `csvtable` and `exceltable`
  readers produce string cells, while `sqltable.ScanRowsAsView`,
  `AnyValuesView` and `ReflectValuesView` produce the numbers themselves.

  **This is a breaking change** for a caller that relied on the narrowing. The
  errors wrap `strconv.ErrRange`, or `strconv.ErrSyntax` for a fraction assigned
  to an integer, so a caller can tell "did not fit" from any other assignment
  failure with `errors.Is`. The string side reports the same sentinels.
  Integer to float is deliberately still allowed: above 2^53 it loses precision
  but lands on the closest representable number rather than a wrapped one, and
  rejecting it would reject every ID stored in a `float64`. Float underflow is
  allowed for the same reason: `float32(1e-300)` is 0, which is the nearest
  representable value and not a wrapped one. An infinity the source already held
  is also still assigned, because that is what it says.

- A number written with a dot or comma thousands separator and an exponent
  parses correctly: `1.234.567e5` is 1.234567e11, not 1.234567e8. Only a *lone*
  dot or comma is a decimal separator; two or more are integer grouping. The
  exponent path applied the first half of that rule and not the second, so the
  silent factor of 1000 came back on the very path the previous fix below
  addressed. The rule now lives in one function that both paths call, because
  splitting it across two copies is what let them drift apart in the first
  place. `1.234.567` without an exponent was correct throughout, which is what
  made the gap invisible.

- A number written with a space or apostrophe thousands separator and an
  exponent parses correctly: `1 234e5` is 123400000, not 123400. The rule that
  only a dot or a comma can be the decimal separator was applied where a value
  ends but not where an exponent follows, so the same silent factor of 1000
  survived on that path.

- A nil `*StringParser` stored in a `Parser` interface no longer panics. It is
  not a nil interface, so `cmp.Or(parser, DefaultParser)` does not replace it
  and it reaches the accessors; they now treat a nil receiver like a parser with
  no field set.

- `StringParser.ParseFloat` reports both readings when a cell is rejected.
  Previously only the `strconv` error survived, so every rejected cell said
  `invalid syntax` and never said what the locale reading made of the
  separators. **The error text changed**: code matching on it should use
  `errors.Is` instead, against `strconv.ErrSyntax` for a malformed number and
  `strconv.ErrRange` for one that is out of range. Both still hold through the
  join; matching on either alone was never enough, and matching on the message
  no longer works.

- `SmartAssign` no longer crashes the process on a self referential pointer
  *source*. Bounding the destination walk left the source branch unbounded, and
  `src.Elem()` of a value that points at itself is the same value, so the
  recursion overflowed the stack. A stack overflow is fatal, so the deferred
  recover could not report it.

- A cell formatter built by `ReflectCellFormatterFunc` reports a cell whose type
  its function does not accept, instead of panicking. Guarding only the invalid
  cell was not enough: a formatter registered by kind or by interface receives
  defined types, and `reflect.Value.Call` panics on an argument that is not
  assignable. The panic escaped through `TryFormattersOrSprint` into the CSV and
  HTML writers.

- A code page encoding strips a leading UTF-8 byte order mark. Excel writes one
  in front of files it otherwise encodes in a code page, and a code page has no
  mark of its own, so the mark was decoded as text and put `ï»¿` in front of the
  first column title. That title then matched no struct field and the whole
  column stayed at its zero value for every row, with no error anywhere.

- `StrictNilStrings` no longer dereferences a nil `Parser`. A `Scanner` is
  documented as usable on its own, and only `SmartAssign` substitutes
  `DefaultParser`, so calling one directly panicked.

- `SingleCellView` reports the title it was passed. The title argument was never
  stored, so `Title()` returned the column name instead, which contradicted both
  the parameter documentation and the example on the function itself, where
  `SingleCellView("Count", "Total", 42)` is shown returning `"Count"`.
  `SingleColView`, which takes no title, still uses its column name for it.

- A cell formatter built by `ReflectCellFormatterFunc` reports a cell without a
  value as an unsupported operation instead of panicking. It passed the cell
  straight into `reflect.Value.Call`, which panics with `reflect: Call using
  zero Value argument` for a zero `reflect.Value`. A nil interface cell of an
  `AnyValuesView` produces exactly that, so the panic was reachable through a
  view of this package and escaped into the caller, because nothing on the
  formatter path recovers. `ReflectTypeCellFormatter.FormatCell` has had the
  same guard all along.

- `SmartAssign` no longer hangs or crashes on a self referential pointer type.
  `type SelfPtr *SelfPtr` is legal Go and its element type is itself, so the
  walk to the pointed-to type never ended: an empty cell spun forever and a
  non-empty one recursed until the stack overflowed, which is fatal and cannot
  be recovered. Such a destination is now reported as an unsupported operation.

- A lone space or apostrophe between digits is a thousands separator again, not
  a decimal separator, so `1 234` parses as 1234 instead of 1.234. The rule that
  a single separator is the decimal one resolves a real ambiguity for `.` and
  `,`, where `1,234` has two readings, but no locale writes a decimal fraction
  after a space or an apostrophe. The old reading was silent and never an error,
  and it hit exactly the amounts that carry no decimals, so a currency column
  mixed values a factor of 1000 apart while the amounts with decimals stayed
  correct. `csvtable` made this reachable for ordinary files because
  `sanitizeUTF8` rewrites the non-breaking space that Excel, SAP and French or
  Nordic exports use for grouping into a plain space before parsing. A space or
  apostrophe group that is not 3 digits long is now rejected rather than read as
  a fraction.

- `t`, `T`, `f` and `F` are accepted as booleans again. They are what
  `strconv.ParseBool` accepted before the conversions moved to the `Parser`, and
  what PostgreSQL writes for booleans in CSV exports, so a previously readable
  file failed to import entirely.

- A `StringParser` that leaves fields nil uses the defaults for them instead of
  accepting nothing. Every `SmartAssign` string conversion now goes through the
  `Parser`, so a parser built by a struct literal or unmarshalled from a
  configuration file that only sets `TimeFormats` silently stopped parsing
  numbers and booleans for a whole file. Set a field to an empty non-nil slice
  to really accept nothing.

- `NewStringParser` no longer shares its `TimeFormats` backing array with the
  package defaults and every other parser. Writing through a parser a caller
  owned reconfigured `DefaultParser` and every other live parser unsynchronised,
  which defeated the isolation that `ViewToStructSlice` documents for a `Scanner`
  that reconfigures the `Parser` it receives.

- A number that does not fit its destination is reported instead of silently
  truncated. The `Parser` always parses 64 bits while `reflect.Value.SetInt`,
  `SetUint` and `SetFloat` narrow to the destination width, so a cell reading
  `300` became `44` in an `int8` column and `1e39` became `+Inf` in a `float32`
  one, with no error. An infinity the source really spelled out is still
  assigned, because it represents what the cell said.

- A truncated UTF-32 file is reported instead of silently altered.
  `golang.org/x/text` decodes a partial trailing code unit to U+FFFD with no
  error, which `sanitizeUTF8` then turns into a space, so the last cell gained a
  character and the row count could change. UTF-16 has rejected an odd length
  all along.

- Format detection and a named encoding consume the same number of byte order
  marks. Detection split one mark off and then stripped a second, while a named
  encoding stripped one, so a file beginning with two marks parsed differently
  through `ParseDetectFormat` than through `ParseWithFormat` with the very
  `Format` detection had just reported, leaving an invisible U+FEFF at the start
  of the first cell.

- CSV files in UTF-32LE are detected and decoded as UTF-32LE instead of being
  silently decoded as UTF-16LE into NUL padded garbage without any error. The
  UTF-16LE byte order mark `FF FE` is a prefix of the UTF-32LE mark
  `FF FE 00 00`, and the shorter one used to be tested first, which made the
  UTF-32LE case unreachable. The marks are now matched longest first, which is
  what ICU, .NET and `file(1)` do. Ported from go-types PR 21.

  The two are not distinguishable from the bytes alone, because UTF-16LE text
  whose first character is U+0000 serializes to the same bytes. That ambiguity
  only exists while guessing: decoding with an encoding the caller named
  matches that encoding's mark first, so `FF FE` still means UTF-16LE for
  everyone who already knows the encoding, and a wrong mark is still an error.

- An encoding named `UTF-32LE` or `UTF-32BE` in `Format.Encoding` no longer
  turns a leading byte order mark into the first character of the first cell.
  `golang.org/x/text` decodes the mark to U+FEFF rather than removing it, and
  the UTF-16 encodings stripped it while the UTF-32 encodings did not. This
  was unreachable until the detection order above was fixed, because UTF-32LE
  was never detected, and it broke feeding the `Format` from
  `ParseDetectFormat` back into `ParseWithFormat`. This part is not in
  go-types PR 21 and is still present upstream.

- `SmartAssign` assigns the zero value for an empty source string instead of
  failing with `unsupported operation: assigning string "" to uint64`. An empty
  cell means "no value", and Excel and CSV files have empty cells for optional
  columns of every type, so reading one must not fail the whole file. The
  conversions for numbers, booleans and `time.Time` all parse the source string
  and fall through to the unsupported-operation error when the parse fails, so an
  empty cell was only survivable for string destinations. This mirrors the branch
  directly above it, which already assigns the zero value for a null source.
  Destinations that can hold the string itself keep the empty string rather than
  the zero value, which are `string` types, `any`, `[]byte`, `[]rune`, and
  pointers to those at any level, so a `*string` or `**string` column still gets
  a non-nil pointer to `""`.

  The zero value is only assigned to the destinations that the conversions below
  would parse the string into, which are the numeric kinds, `bool`, `time.Time`,
  and pointers to those. A destination that cannot hold a string of any content,
  such as a `chan`, `map`, `struct`, array, or an interface other than `any`, is
  a type mismatch rather than an empty cell and still reports an error. Assigning
  the zero value there would make the error depend on the data: a struct field
  wired to a column of the wrong type would parse every row with an empty cell
  and only fail on the first non-empty one, so a sparse column could hide the
  mismatch entirely.

  This surfaced through `exceltable`: short rows used to yield `nil` cells that
  `ViewToStructSlice` skipped, and now correctly yield `""`, which reached
  `SmartAssign` and turned every optional numeric spreadsheet column into an error.

- `SmartAssign` converts integers to string destinations as their decimal digits
  instead of the character with that code point. `reflect.Value.Convert` applies
  Go's `string(rune)` conversion, so `int(42)` silently became `"*"`, `int64(9)`
  became `"\t"` and `int(-1)` became `"�"`. Because that direct conversion ran
  first, the `srcFormatter`, `fmt.Stringer` and `fmt.Sprint` paths below it were
  unreachable for every integer source, which also made the documented example on
  `SmartAssign` itself return `"*"` where it claims `"#42"`. Integer sources are now
  excluded from the direct conversion for string destinations. `time.Month` and
  `time.Duration` sources reach their `String` method as a result, so they format as
  `"January"` and `"1h30m0s"` rather than as control characters.

- `SmartAssign` no longer assigns a value and then reports failure for the `bool`
  conversions. Converting `bool` to a numeric destination and a numeric destination
  to `bool` both wrote the result and then fell through to
  `unsupported operation: assigning bool true to int`, so `ViewToStructSlice`
  aborted the whole file on any boolean column while the destination had already
  been modified. Only the `string` sub-case returned successfully.

- `SmartAssign` no longer panics when converting a slice to a longer array. The
  guard meant to prevent this read `dst.Elem().Len()`, and `reflect.Value.Elem()`
  returns the zero `Value` for the nil destination pointer of a freshly allocated
  struct field, so `Len()` panicked with
  `reflect: call of reflect.Value.Len on zero Value` instead of returning the error.
  The array length is static and is now read from the destination type. The guard
  also only covered pointer-to-array destinations, so a plain array destination
  panicked inside `reflect.Value.Convert`; both forms are now checked.

- `SmartAssign` calls the `dstScanner` it accepts. The parameter was documented and
  threaded through `ViewToStructSlice` and the `csvtable` read functions, but
  `Scanner.ScanString` was never invoked, so a custom scanner was silently ignored.
  It is now tried for string sources, mirroring the `srcFormatter` case for string
  destinations, and falls through to the built-in parsing on
  `errors.ErrUnsupported`.

- `SmartAssign` parses duration strings into `time.Duration` destinations. The
  underlying `int64` kind meant only a plain number of nanoseconds was accepted and
  `"1h30m"` failed, although the `Parser` interface has had `ParseDuration` all
  along and the README advertised duration parsing. A string without a unit still
  parses as nanoseconds.

- `SmartAssign` and `ViewToStructSlice` take the `Parser` that is passed on to
  `Scanner.ScanString` as a parameter. It used to be a single `StringParser`
  shared by every call, whose exported `TrueStrings`, `FalseStrings`,
  `NilStrings` and `TimeFormats` fields a `Scanner` could reconfigure for all
  other concurrent conversions, which the documentation of `StringParser` shows
  how to do. Boolean strings, time formats and number locales are now
  configurable per call. `ViewToStructSlice` allocates a default `StringParser`
  once per view when it has a `Scanner` but no `Parser`, so no parser is
  allocated per cell.

- `SmartAssign` passes an empty source string to `dstScanner` before assigning
  the zero value. The scanner is the only extension point of `SmartAssign`, so
  it has to be asked first for a custom `Scanner` to be able to give an empty
  cell a different meaning than the zero value of the destination.

- `SmartAssign` recovers from panics in package `reflect` again. The deferred
  recover that the comment above it describes was commented out, so the edge cases
  it names escaped to the caller instead of being returned as errors.

- `csvtable` no longer aborts a whole file with `can't handle CSV field` when a
  field's quoting is not one of a handful of hard-coded shapes. `readLines` split
  every line on the separator and then classified the fragments by their leading
  and trailing quote-run counts, and the combinations `(1,2)`, `(2,1)`, `(2,3)` and
  `(3,2)` were simply missing from that table. A JSON object inside a quoted field
  hits this: after splitting on the comma, `"{""orderTransactionId"":""019b...142""`
  ends with an escaped quote pair. Field handling is now decided by quote parity,
  an odd leading quote run opens a quoted field and an odd total quote count means
  it is not closed again within the field, which covers every combination.
- An unterminated quote in `csvtable` no longer silently swallows every row up to
  the next line whose first field ends with a quote. It reported no error and could
  lose an unbounded number of rows. The unclosed field now keeps its literal text
  and the following rows are parsed normally.
- The closing part of a quoted field split by both a separator and a newline is
  found again. The search stopped at the first field of a line, so a field split
  both ways was never rejoined.
- The outer quotes of a field are only removed when the field really ends with a
  quote. `"a"x` became `a"`, silently dropping the last character.
- A carriage return inside a quoted field survives line splitting. `splitLines`
  trimmed newline characters from both ends of every line, so `A;"first\n\rsecond";B`
  returned `first\nsecond`. `\n\r` line endings are now detected and split by, so
  only the end of a line has to be trimmed.
- `csvtable` separator detection no longer lets the content of a quoted field vote
  on the structure of the file, and scores candidates by how uniform the resulting
  column count is instead of by how often they occur. A semicolon-separated file
  whose text columns contain commas was detected as comma-separated, and every row
  came out garbage without an error. Line endings are picked by count for the same
  reason, so a single `\r\n` inside a quoted field no longer switches an otherwise
  `\n` file to Windows line endings.
- `csvtable.ParseDetectFormat` returns a `Format` that passes its own `Validate()`
  for empty input, instead of one with an empty separator that callers could not
  reuse. A quote or a control character other than tab is rejected as a separator,
  both in a `sep=` header line and in `Format.Validate`.
- A `sep=` header line no longer leaks a carriage return into the last field of
  every line, and `ParseWithFormat` and `ParseDetectFormat` agree on the same bytes.
- `csvtable.SetRowsWithNonUniformColumnsNil` no longer sets every row of a single
  column table to `nil`. Single column rows are excluded from the majority vote so
  that header and trailer lines cannot outvote the table rows, which left a table
  that only has single column rows with no majority at all. They now count when no
  row has more than one column.
- The `csvtable` writer quotes a field containing a quote instead of only doubling
  its quotes. The unquoted form was readable by `ParseWithFormat` but rejected by
  `encoding/csv` with `bare " in non-quoted-field`.
- Column formatters are no longer applied to the column titles of a `csvtable`
  header row, and a nil interface cell reports `errors.ErrUnsupported` instead of
  panicking on an invalid `reflect.Value`.
- `ViewWithTitle` no longer panics when a cell value is not a pointer or interface.
  Its `ReflectCell` called `reflect.Value.Elem()` on every cell, which panics with
  `reflect: call of reflect.Value.Elem on string Value` for the string cells of
  `StringsView` and every `exceltable` sheet. It now passes cell values through
  unchanged, consistent with its `Cell` method. Use `DerefView` to dereference
  pointer or interface cells.
- Reading a sheet whose rows have trailing empty cells no longer panics in
  formatters and no longer renders `<nil>`. `exceltable` returned `nil` from `Cell`
  and an invalid `reflect.Value` from `ReflectCell` for cells past the end of a
  short row, which made `ReflectTypeCellFormatter` panic on `reflect.Value.Type`
  and made `ViewToStructSlice` skip those cells without running its `validate`
  func. Excel and `excelize.File.GetRows` omit trailing empty cells, so short rows
  are the normal case, not an edge case.
- `exceltable.Read` no longer aborts the whole workbook when one sheet is empty.
  It now skips empty sheets, as its documentation and `ReadLocalFile` always
  promised. A single blank sheet, which is the Excel default, previously made
  `Read` return `ErrEmptySheet` and no views at all.
- `NewStringsView` no longer trims the passed `cols` slice or the header row in
  place. Trimming the caller's data made `StringsViewer` non-reusable, because
  `StringsViewer.NewView` passes its own `Cols` field. Column names are now
  trimmed into a newly allocated slice.
- Column names read from an Excel sheet are whitespace-trimmed, like in every
  other `View` constructor. A header cell containing `"  Name  "` broke lookup by
  column name, for example the required-column check of `ViewToStructSlice`.

### Added

- `Parser.IsNil(str string) bool`, which reports whether a source string
  represents a nil or null value. `StringParser` answers it from its
  `NilStrings` field, which existed with a default of `"", "nil", "<nil>",
  "null", "NULL"` and was documented as "used by higher-level scanning logic"
  but was read by nothing, while `SmartAssign` hardcoded a check for the empty
  string.

  The interface needed a method rather than a field because the parsing methods
  cannot express this: they return a value or an error, and "no value" is
  neither, so a failing `ParseInt` cannot be told apart from a string that means
  null. `IsNil` only classifies the source string; what that means for the
  destination stays with `SmartAssign` and the `Scanner`.

- `MultiScanner`, which combines `Scanner`s into a single `Scanner` that calls
  them in order until one of them handles the destination type. The `Scanner` documentation already asked
  unsupported types to be reported as `errors.ErrUnsupported` "allowing scanner
  chains", but nothing composed them and `SmartAssign` and `ViewToStructSlice`
  take a single `Scanner`, so a caller had to choose between an own `Scanner`
  and any provided one. The first `Scanner` that does not report
  `errors.ErrUnsupported` decides, so an earlier one overrides a later one and
  a real parsing error stops the chain instead of being retried.

- `StrictNilStrings`, a `Scanner` that reports an error when a source string
  meaning no value is assigned to a type that cannot represent the absence of a
  value, which are the numeric types, `bool`, `time.Time` and `time.Duration`.
  By default `SmartAssign` assigns the zero value to those, because an empty
  cell usually means "no value" and reading one must not fail a whole file. The
  cost is that the parsed data cannot tell an empty cell from a cell containing
  `0`, and that a struct field wired to a column of the wrong type keeps
  parsing every empty cell and only fails on the first non-empty one.

  Pointer destinations are not rejected, they keep the `nil` that `SmartAssign`
  already assigns for an empty string. So the fix for an error is to declare
  the field as a pointer, which states in the type which columns are optional
  and keeps an empty cell distinguishable from a parsed zero:

  ```go
  scanner := retable.MultiScanner(retable.StrictNilStrings, myScanner)
  rows, err := retable.ViewToStructSlice[Row](view, nil, scanner, nil, nil, nil)
  ```

- `csvtable.DetectTableBounds` and `csvtable.TableBounds` locate the actual table
  within rows that also contain header and trailer lines, which exports put around
  it as a title, a reporting period or a total. The table width is the column count
  of the majority of rows, the column titles are the row of that width matching the
  most expected titles, and the data is the rows of that width after it.
  `ReadStringsToStructSlice` uses it when `requiredCols` are passed, so a statement
  starting with `Kontoauszug Nr. 4` no longer takes that line as its column titles
  and reports every required column as missing. Without `requiredCols` the first
  non-empty row is still used, so existing callers are unaffected.
- `|` is a `csvtable` separator candidate, alongside `,`, `;` and tab.
- `csvtable.ReplaceNewlineWithSpace`, replacing all newline variants in one pass so
  a Windows newline does not become two spaces. The misspelled
  `ReplaceNewlineWithSpacefunc` remains as a deprecated alias, because it is part of
  the published API.
- A csvtable chapter in the README covering import into structs, parsing, format
  detection, table bounds, row cleanup, writing, and how malformed CSV is handled
  including the known limits.
- `StringsView` implements `ReflectCellView` natively. `AsReflectCellView` now
  returns the view itself instead of allocating a wrapper on every call, and
  `ReflectCell` mirrors `Cell` for sparse rows.
- `StringParser.ParseFloat` falls back to a separator detecting parser when
  `strconv.ParseFloat` fails, so the number formats of other locales parse
  instead of erroring: `1,234.56` and `1.234,56` both become 1234.56,
  `1,234,567` and `1.234.567` become 1234567, spaces and apostrophes are
  recognized as thousands separators, surrounding whitespace is trimmed, and
  the trailing minus written by accounting and ERP exports is a negative sign.
  Digit groups before the decimal separator have to be 3 digits long, so a
  wrongly grouped string like `12.34,56` is rejected instead of being parsed
  into an arbitrary number, which is what a hand written last-separator-wins
  heuristic would do.
  `strconv.ParseFloat` is still tried first so that everything in Go's float
  literal syntax keeps parsing unchanged. When both readings fail the two errors
  are joined, so the message both quotes the string the caller passed in and says
  what the locale reading made of its separators. A lone comma
  or dot stays the decimal separator, so `1,234` parses as 1.234 and not as 1234,
  an ambiguity nothing in the string can resolve. All of this is documented on the
  method, along with the first tests for `ParseFloat`, which cover the strategies,
  the ambiguity and the strings it rejects.
- Types defined as `time.Time` or `time.Duration`, like `type Date time.Time`
  and `type Timeout time.Duration`, are parsed from strings by `SmartAssign`
  like the types they are defined as, and an empty cell assigns the zero value
  for them. Before, the destination had to be exactly `time.Time` or
  `time.Duration`: a string is not convertible to a defined type, so a `Date`
  column reported an unsupported operation for every cell, and a `Timeout`
  column fell through to the integer parsing, which accepted a plain number of
  nanoseconds but not `"5s"`. Such a column needed an own `Scanner`.

  A type defined as `time.Time` is recognized exactly, because only such a type
  is convertible to `time.Time`: a conversion between struct types needs
  identical underlying types and the unexported fields of `time.Time` can only
  be named by package `time`. A struct that embeds `time.Time` has a different
  underlying type and stays unsupported.

  A type defined as `time.Duration` cannot be recognized at all, because a
  defined type only keeps its underlying type, which is `int64`, so reflection
  cannot tell `type Timeout time.Duration` from `type Bytes int64`. Every
  defined `int64` type therefore parses duration strings, which costs a `"5m"`
  cell of a `Bytes` column being read as 5 minutes in nanoseconds instead of
  being reported as an error. The predeclared `int64` has no package path and
  is excluded, so an ordinary numeric column keeps rejecting duration strings,
  and all of these types still parse a plain number as nanoseconds.

- Tests for the `exceltable` package, which previously had none: its only test was
  commented out and referenced a fixture file that did not exist. The new tests
  build xlsx workbooks in memory and cover sparse rows, header trimming, empty
  row and column removal, empty and invalid sheets, raw versus formatted cell
  strings, and all four public read functions.
- Tests for `NewStringsView` header widening, whitespace trimming, caller-data
  immutability, and for `ViewWithTitle` cell pass-through.

### Removed

- The dependency on `github.com/domonda/go-types`, so the root `retable`
  package has no external dependencies at all again and `csvtable` needs
  `golang.org/x/text`, which moves from an indirect to a direct requirement.
  A program that imports `retable` and parses a float shrinks from 3,597,090
  to 2,807,490 bytes and loses all 6 indirect requirements that came with
  go-types: `invopop/jsonschema`, `wk8/go-ordered-map`, `bahlo/generic-list-go`,
  `buger/jsonparser`, `mailru/easyjson` and `gopkg.in/yaml.v3`. The Go linker
  cannot remove them, because `init` functions are never eliminated and
  `language.Code` is converted to an interface at package scope, which keeps
  its `JSONSchema` method and the whole schema type graph reachable. Only two
  packages were used and both are replaced without any change to the public
  API. The code is ported from go-types, which is MIT licensed with the same
  copyright holder as this repository.

  - `float.Parse` becomes the unexported `parseFloat` in `parsefloat.go`,
    ported verbatim together with its upstream test suite and with the
    `strutil.TrimSpace` that also trims the zero width space U+200B. It was
    verified against `float.Parse` over 114,337 inputs without a difference at
    the time of the port, before the separator fix listed under Fixed
    deliberately diverged it from upstream.
    Nothing in the parser needs `go-types/language`, which is what pulled in
    the JSON schema packages.
  - `charset.GetEncoding`, `charset.AutoDecode` and `charset.TrimBOM` become
    unexported functions in `csvtable/charset.go`, using the standard library
    and `golang.org/x/text` directly instead of the wrapper types of go-types.
    The accepted encoding names and the detection algorithm are unchanged,
    because the names are part of the `FormatDetectionConfig.Encodings` and
    `Format.Encoding` contract. Both implementations were compared over a
    corpus of byte order marks, encoded fixtures and random data, and over
    34 million fuzz executions, without a difference beyond the byte order
    mark fixes listed under Fixed.

### Changed

- `SprintlnView` and `SprintlnTable` no longer take an `io.Writer`. Both build
  their result into a `strings.Builder` and return it, so the parameter was
  never written to; its own documentation described it as "Ignored parameter
  (kept for signature compatibility)", and the `SprintlnView` example already
  showed the call without it. Use the `Fprintln` pair to write to a writer.

- `SmartAssign` assigns the zero value for every string that the `Parser`
  reports as nil, not only for the empty string. With the default
  `StringParser` a cell reading `NULL`, `null`, `nil` or `<nil>` now assigns
  `0` to an `int` and `nil` to an `*int`, where it used to fail with an
  unsupported operation error. Exports of database tables write those spellings
  for a null value, so failing on them meant a column that is optional in the
  database could not be read at all.

  Destinations that can hold the string itself are unaffected and keep the
  text, so a `string` or `*string` column still reads `"NULL"` as `"NULL"`.
  Only the source format knows whether such a cell is a null value or that
  text, which is why the strings are configured on the `Parser` through
  `StringParser.NilStrings` rather than hardcoded. A `Parser` with an empty
  non-nil `NilStrings` treats every string as a value, including the empty one,
  because the zero-value branch is gated entirely on `Parser.IsNil` and the
  empty string is not special-cased. Leaving the field nil uses the defaults.

- `SmartAssign`, `ViewToStructSlice` and the `csvtable` read functions take an
  additional `Parser` parameter after `dstScanner`. Passing `nil` selects
  `DefaultParser`. That is the recommended value, but it is **not** the previous
  behavior: there was no `Parser` on these paths before, and `DefaultParser`
  parses differently from the `strconv` calls it replaced. See the entries below
  for what changed: locale aware float parsing, `NULL`/`nil`/`<nil>` read as no
  value, `yes`/`no`/`on`/`off` read as booleans, and time parsed through
  `TimeFormats`. A caller that needs the old parsing has to pass a `Parser` that
  accepts only the Go literal formats.

- `SmartAssign` performs all of its string conversions through the passed
  `Parser` instead of calling `strconv.ParseBool`, `strconv.ParseInt`,
  `strconv.ParseUint`, `strconv.ParseFloat`, `ParseTime` and
  `time.ParseDuration` directly. The `Parser` used to reach only
  `Scanner.ScanString`, so a caller could configure how a `Scanner` parses but
  not how `SmartAssign` itself parses, and the two disagreed: `StringParser`
  recognized `1.234,56` while `SmartAssign` rejected it for the same cell.
  Integer, unsigned and duration parsing are unchanged because `StringParser`
  delegates them to the same functions, float parsing gains the locale handling,
  and time parsing now honors `StringParser.TimeFormats`, which the package-level
  `ParseTime` ignored. Boolean parsing gains `yes` and `no` with their case
  variants and keeps the `t`, `T`, `f` and `F` that `strconv.ParseBool` accepts,
  because `StringParser.TrueStrings` and `FalseStrings` define the strings now.

- A nil `Parser` passed to `SmartAssign` resolves to the new package-level
  `DefaultParser` variable instead of allocating a `StringParser` per call.
  `DefaultParser` is shared by all calls, so it must not be modified after
  initialization and must not be reconfigured by a `Scanner`.
  `ViewToStructSlice` keeps allocating a `StringParser` per call when it has a
  `Scanner` but no `Parser`, so a `Scanner` that reconfigures the `Parser` it
  receives still cannot affect a concurrent conversion.

- `csvtable` rejects the empty string as an encoding name instead of resolving
  it to `CodePage037`. The go-types implementation compared the name against
  the second result of `charmap.Charmap.ID()`, which is always the empty
  string, so an empty `FormatDetectionConfig.Encodings` entry silently decoded
  with the first code page of `golang.org/x/text`.

- `NewStringsView` widens a header row that is shorter than the widest data row,
  so cells past the end of the header row are reachable through `Cell` and
  `ReflectCell`. Explicitly passed `cols` are never widened, because they state
  the columns of the view.
- `exceltable` builds a `retable.StringsView` instead of its own view type. This
  removes a duplicate implementation and is what fixes the sparse-cell and
  header-trimming behavior above.
- The four `exceltable` read functions share `readFirstSheet` and `readAllSheets`
  helpers, so opening, closing, and empty-sheet handling have one implementation
  each instead of four.
- Documentation of empty row and column removal now matches the behavior: every
  completely empty row and column is removed, including ones between non-empty
  ones, so the data is compacted and row indices do not correspond to the original
  Excel row numbers. The previous text claimed removal only from the edges of the
  data range.
- **Minimum Go version raised from 1.24.3 to 1.26** for both the root module and
  the `exceltable` submodule.
- Dependencies updated: `excelize` v2.10.0 to v2.11.0, `testify` v1.11.1 to
  v1.12.1, and the `golang.org/x` modules.
