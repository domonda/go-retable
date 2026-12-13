package csvtable

import (
	"bytes"
	"encoding/csv"
	"errors"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/domonda/go-retable"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testRows = map[string][]string{
	"A;\"Line1\nLine2\";B": {
		";", // separator
		"A",
		"Line1\nLine2",
		"B",
	},
	"A;\"Line1\r\nLine2\";B\r\n": {
		";", // separator
		"A",
		"Line1\nLine2",
		"B",
	},
	"A;\"Line1\r\nLine2\";B\r\r\n": {
		";", // separator
		"A",
		"Line1\nLine2",
		"B",
	},
	` Hello ,World ,	!`: {
		",",
		` Hello `,
		`World `,
		`	!`,
	},
	"\n\n\n Hello ,World ,	!\n\n\n": {
		",",
		` Hello `,
		`World `,
		`	!`,
	},
	`" Hello ","World ","	!"`: {
		",",
		` Hello `,
		`World `,
		`	!`,
	},
	`1997,Ford,E350,"Super, luxurious truck"`: {
		",",
		`1997`,
		`Ford`,
		`E350`,
		`Super, luxurious truck`,
	},
	`"SEP=|"` + "\n" + `"A"|"B"|"C"`: {
		"|",
		`A`,
		`B`,
		`C`,
	},
	`SEP=|` + "\r\n" + `A|B|C`: {
		"|",
		`A`,
		`B`,
		`C`,
	},
	`"sep=,"` + "\n" + `"A","B","C"`: {
		",",
		`A`,
		`B`,
		`C`,
	},
	`sep=;` + "\r\n" + `A;B;C`: {
		";",
		`A`,
		`B`,
		`C`,
	},
	`1997,Ford,E350,"Super, ""luxurious"" truck"`: {
		",",
		`1997`,
		`Ford`,
		`E350`,
		`Super, "luxurious" truck`,
	},
	`1997,""Ford"",E350,"Super, luxurious truck"`: {
		",",
		`1997`,
		`"Ford"`,
		`E350`,
		`Super, luxurious truck`,
	},
	`1997,"""Ford""",E350,"Super, luxurious truck"`: {
		",",
		`1997`,
		`"Ford"`,
		`E350`,
		`Super, luxurious truck`,
	},
	`"1997","""Ford""","E350","Super, luxurious truck"`: {
		",",
		`1997`,
		`"Ford"`,
		`E350`,
		`Super, luxurious truck`,
	},
	`"1997","Ford","E350","""Super, luxurious truck"""`: {
		",",
		`1997`,
		`Ford`,
		`E350`,
		`"Super, luxurious truck"`,
	},

	// "INTERPHONE ""LE 4"""
	// """Heimbau"" Gemeinnützige Bau-, Wohnungs- u. Siedlungsgenossenscha"

	`05.10.2018;""Heimbau"" Gemeinnützige Bau-, Wohnungs- u. Siedlungsgenossenscha;AT4112xxxxx;BKAUATWWXXX;;;-85,91;EUR;ENTGELT 10/2018 ""Heimbau"" Gemeinnützige Bau-, Wohnu;12000;;0;05.10.2018`: {
		";", // separator
		`05.10.2018`,
		`"Heimbau" Gemeinnützige Bau-, Wohnungs- u. Siedlungsgenossenscha`,
		`AT4112xxxxx`,
		`BKAUATWWXXX`,
		``,
		``,
		`-85,91`,
		`EUR`,
		`ENTGELT 10/2018 "Heimbau" Gemeinnützige Bau-, Wohnu`,
		`12000`,
		``,
		`0`,
		`05.10.2018`,
	},
	`26.06.2018,25.06.2018,Kreditkarte,"-42,87",EUR,"COURSERA inkl. Fremdwährungsentgelt 0,63 Kurs 1,1600378",`: {
		",", // separator
		`26.06.2018`,
		`25.06.2018`,
		`Kreditkarte`,
		`-42,87`,
		`EUR`,
		`COURSERA inkl. Fremdwährungsentgelt 0,63 Kurs 1,1600378`,
		``,
	},
	`"30.12.2018","21:56:09","CET","charlieBAUM DIVERS ET IMPREVU","PayPal Express-Zahlung","Abgeschlossen","EUR","76,80","-2,42","74,38","charliebaum@wanadoo.fr","joerg@saturo.eu","0PE15874WY2156812","isabelle darrigrand, 15 AVENUE EDOUARD VII, INTERPHONE ""LE 4"", BIARRITZ, 64200, Frankreich","Bestätigt","Ready To Drink - 330 ml - Original, Ready To Drink - 330 ml - Strawberry","","0,00","","0,00","","","","","","201812300043437","{""order_id"":198790,""order_number"":""201812300043437"",""order_key"":""wc_order_5c2930bb3e682""}","5","","6.780,42","15 AVENUE EDOUARD VII","INTERPHONE ""LE 4""","BIARRITZ","","64200","Frankreich","0607069536","Ready To Drink - 330 ml - Original","","Sofort","","T0006","","FR","FR","Haben"`: {
		",", // separator
		"30.12.2018",
		"21:56:09",
		"CET",
		"charlieBAUM DIVERS ET IMPREVU",
		"PayPal Express-Zahlung",
		"Abgeschlossen",
		"EUR",
		"76,80",
		"-2,42",
		"74,38",
		"charliebaum@wanadoo.fr",
		"joerg@saturo.eu",
		"0PE15874WY2156812",
		`isabelle darrigrand, 15 AVENUE EDOUARD VII, INTERPHONE "LE 4", BIARRITZ, 64200, Frankreich`,
		"Bestätigt",
		"Ready To Drink - 330 ml - Original, Ready To Drink - 330 ml - Strawberry",
		"",
		"0,00",
		"",
		"0,00",
		"",
		"",
		"",
		"",
		"",
		"201812300043437",
		`{"order_id":198790,"order_number":"201812300043437","order_key":"wc_order_5c2930bb3e682"}`,
		"5",
		"",
		"6.780,42",
		"15 AVENUE EDOUARD VII",
		`INTERPHONE "LE 4"`,
		"BIARRITZ",
		"",
		"64200",
		"Frankreich",
		"0607069536",
		"Ready To Drink - 330 ml - Original",
		"",
		"Sofort",
		"",
		"T0006",
		"",
		"FR",
		"FR",
		"Haben",
	},
	`"15.12.2019","""Heimbau"" Gemeinnützige Bau-, Wohnungs- u. Siedlungsgenossenscha","AT","BKAUATWWXXX","","12000","-8,70","EUR","ENTGELT","xxxxx","","0","15.12.2019","","","","","0-9x9-05","ATx"`: {
		",", // separator
		"15.12.2019",
		"\"Heimbau\" Gemeinnützige Bau-, Wohnungs- u. Siedlungsgenossenscha",
		"AT",
		"BKAUATWWXXX",
		"",
		"12000",
		"-8,70",
		"EUR",
		"ENTGELT",
		"xxxxx",
		"",
		"0",
		"15.12.2019",
		"",
		"",
		"",
		"",
		"0-9x9-05",
		"ATx",
	},
	// A quoted field can end with an escaped quote before the separator,
	// like a JSON object with a string as last value.
	// See Sentry DOMONDA-SERVER-FH4.
	`"14/12/2025","Look Beautiful Products GmbH","{""orderTransactionId"":""019b1d3ebc9b72c59a12e32e8d8ff142"",""pluginVersion"":""10.1.1""}","Debit"`: {
		",", // separator
		`14/12/2025`,
		`Look Beautiful Products GmbH`,
		`{"orderTransactionId":"019b1d3ebc9b72c59a12e32e8d8ff142","pluginVersion":"10.1.1"}`,
		`Debit`,
	},

	// Every line of the file is a quoted field with doubled quotes inside,
	// as produced by exporting an already exported CSV file.
	`"""a"",""b"""`: {
		",", // separator
		`"a","b"`,
	},

	// A quoted field whose content ends with the separator,
	// so the closing quote is the only content of the split field.
	`a,"b,",c`: {
		",", // separator
		`a`,
		`b,`,
		`c`,
	},

	// A closing quote followed by unquoted characters does not end the field,
	// so the field is kept verbatim instead of losing its last character.
	`"a" ,"b"x,"c"`: {
		",", // separator
		`"a" `,
		`"b"x`,
		`c`,
	},

	// A carriage return within a quoted field is field data and must survive
	// splitting the lines, it is not residue of a wider line ending.
	"A;\"first\n\rsecond\";B\n": {
		";", // separator
		`A`,
		"first\n\rsecond",
		`B`,
	},

	`300150;GH "Zum Ganster";;`: {
		";", // separator
		`300150`,
		`GH "Zum Ganster"`,
		``,
		``,
	},
}

func TestParseStrings(t *testing.T) {
	for csvRow, ref := range testRows {
		t.Run(csvRow, func(t *testing.T) {
			refSeparator, refFields := ref[0], ref[1:]
			rows, format, err := ParseDetectFormat([]byte(csvRow), nil)
			assert.NoError(t, err, "csv.Read")
			assert.NotNil(t, format, "returned Format")
			assert.Equal(t, "UTF-8", format.Encoding, "UTF-8 encoding expected")
			assert.Equalf(t, refSeparator, format.Separator, "%q separator expected", refSeparator)
			rows = SetRowsWithNonUniformColumnsNil(rows)
			rows = RemoveEmptyRows(rows)
			assert.Len(t, rows, 1, "one CSV row expected")
			if len(rows) == 1 {
				rowFields := rows[0]
				assert.Equal(t, len(refFields), len(rowFields), "parsed CSV row field count")
				for i := range rowFields {
					assert.Equalf(t, refFields[i], rowFields[i], "parsed CSV row field %d", i)
				}
			}
		})
	}

}

func TestCountQuotes(t *testing.T) {
	testData := map[string][2]int{
		``:     {0, 0},
		`"`:    {1, 1},
		`""`:   {2, 2},
		`"""`:  {3, 3},
		`""""`: {4, 4},

		`1`:      {0, 0},
		`12`:     {0, 0},
		`123`:    {0, 0},
		` " `:    {0, 0},
		` "" `:   {0, 0},
		`  ""  `: {0, 0},

		`" `:    {1, 0},
		`"" `:   {2, 0},
		`""" `:  {3, 0},
		`"""" `: {4, 0},

		` "`:    {0, 1},
		` ""`:   {0, 2},
		` """`:  {0, 3},
		` """"`: {0, 4},

		`" "`:   {1, 1},
		`"" "`:  {2, 1},
		`""" "`: {3, 1},
		`" ""`:  {1, 2},
		`" """`: {1, 3},

		`"  "`:     {1, 1},
		`""  ""`:   {2, 2},
		`"""  """`: {3, 3},
	}

	for str, counts := range testData {
		t.Run(str, func(t *testing.T) {
			assert.Equal(t, counts[0], countQuotesLeft([]byte(str)), "left quote count")
			assert.Equal(t, counts[1], countQuotesRight([]byte(str)), "right quote count")
		})
	}
}

// Test_closesQuotedField documents which field is accepted as the closing part
// of a quoted field split by a separator or newline. An ordinary quoted field
// must not be accepted, else an unterminated quote swallows the rows up to it.
func Test_closesQuotedField(t *testing.T) {
	testData := map[string]bool{
		``:          false,
		`value`:     false,
		`"`:         true,
		`""`:        false,
		`"""`:       true,
		`""""`:      false,
		`value"`:    true,
		`value""`:   false,
		`value"""`:  true,
		`""value"`:  true,
		`"value"`:   false, // complete quoted field, not a closing part
		`"value`:    false, // opening part, not a closing part
		`""value""`: false,
	}

	for field, want := range testData {
		t.Run(field, func(t *testing.T) {
			assert.Equal(t, want, closesQuotedField([]byte(field)), "closesQuotedField(%q)", field)
		})
	}
}

// Test_splitLines_LosesCarriageReturnBeforeNewline records a known limitation
// of splitting the lines before the fields are parsed, it is not the wanted
// behaviour. A \r directly before the newline the lines are split by can't be
// told apart from the residue of a file with mixed line endings, so it is
// trimmed away together with it.
//
// Change this test to expect "x\r\ny" once the parser tracks the quoted state
// while splitting instead of joining the split fields back together.
func Test_splitLines_LosesCarriageReturnBeforeNewline(t *testing.T) {
	rows, format, err := ParseDetectFormat([]byte("A;\"x\r\ny\";B\nC;D;E\n"), nil)
	assert.NoError(t, err)
	assert.Equal(t, "\n", format.Newline)
	rows = RemoveEmptyRows(rows)
	if assert.Len(t, rows, 2) {
		assert.Equal(t, []string{"A", "x\ny", "B"}, rows[0], "the \\r before the splitting \\n is lost")
		assert.Equal(t, []string{"C", "D", "E"}, rows[1])
	}
}

func Test_sanitizeUTF8(t *testing.T) {
	tests := []struct {
		name string
		str  []byte
		want string
	}{
		{name: "empty", str: nil, want: ""},
		{name: "ASCII is unchanged", str: []byte("abc"), want: "abc"},
		{name: "valid UTF-8 is unchanged", str: []byte("Jänner 20€"), want: "Jänner 20€"},
		{name: "no-break space becomes a space", str: []byte("a\u00a0b"), want: "a b"},
		{name: "replacement character becomes a space", str: []byte("a\ufffdb"), want: "a b"},
		{name: "invalid byte becomes a space", str: []byte{'a', 0xff, 'b'}, want: "a b"},
		{
			// Every invalid byte is replaced on its own,
			// they are not decoded as one broken sequence.
			name: "every invalid byte becomes a space",
			str:  []byte{'a', 0xff, 0xfe, 'b'},
			want: "a  b",
		},
		{
			// A failed encoding detection is not reported,
			// the undecodable bytes just become spaces.
			name: "Windows 1252 read as UTF-8 loses its umlaut",
			str:  []byte{'M', 0xfc, 'l', 'l', 'e', 'r'},
			want: "M ller",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeUTF8(tt.str)
			assert.Equal(t, tt.want, string(got))
			assert.True(t, utf8.Valid(got), "result must be valid UTF-8")
		})
	}
}

func Test_parseSepHeaderLine(t *testing.T) {
	tests := []struct {
		line    string
		wantSep string
	}{
		{line: `SEP=,`, wantSep: ","},
		{line: `"SEP=,"`, wantSep: ","},
		{line: `SEP=;`, wantSep: ";"},
		{line: `"SEP=;"`, wantSep: ";"},
		{line: `sep=,`, wantSep: ","},
		{line: `"sep=,"`, wantSep: ","},
		{line: "sep=\t", wantSep: "\t"},
		{line: `sep=|`, wantSep: "|"},

		// A quote or a control character can never be a separator.
		// Accepting one made every quote branch of readLines nonsensical
		// and the invalid Format was passed on to the caller.
		{line: `sep="`, wantSep: ""},
		{line: `"sep=""`, wantSep: ""},
		{line: "sep=\r", wantSep: ""},
		{line: "sep=\n", wantSep: ""},
		{line: "sep=\x00", wantSep: ""},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if gotSep := parseSepHeaderLine([]byte(tt.line)); gotSep != tt.wantSep {
				t.Errorf("parseSepHeaderLine() = %v, want %v", gotSep, tt.wantSep)
			}
		})
	}
}

// TestParseDetectFormat_MultiLineFields verifies that a quoted field containing
// newlines is joined back into one field regardless of how many quotes its first
// line fragment holds. A fragment consisting only of quotes must not be mistaken
// for a complete field, that emitted one logical row as two malformed rows.
func TestParseDetectFormat_MultiLineFields(t *testing.T) {
	tests := []struct {
		name string
		csv  string
		want [][]string
	}{
		{
			name: "value starting with a newline",
			csv:  "A;\"\nB\";C",
			want: [][]string{{"A", "\nB", "C"}},
		},
		{
			name: "value starting with a quote and a newline",
			csv:  "A;\"\"\"\nfoo\";B",
			want: [][]string{{"A", "\"\nfoo", "B"}},
		},
		{
			name: "value starting with two quotes and a newline",
			csv:  "A;\"\"\"\"\"\nfoo\";B",
			want: [][]string{{"A", "\"\"\nfoo", "B"}},
		},
		{
			name: "value spanning three lines",
			csv:  "A;\"one\ntwo\nthree\";B",
			want: [][]string{{"A", "one\ntwo\nthree", "B"}},
		},
		{
			// The field is split by the separator before it is split by the
			// newline, so the opening part is not the last field of its line
			// and the closing part is not the first field of its line.
			name: "value containing separator and newline",
			csv:  "A;\"one;two\nthree;four\";B",
			want: [][]string{{"A", "one;two\nthree;four", "B"}},
		},
		{
			name: "value that is only separators and a newline",
			csv:  "A;\";\n;\";B",
			want: [][]string{{"A", ";\n;", "B"}},
		},
		{
			name: "value with separator on the closing line only",
			csv:  "A;\"one\ntwo;three\";B",
			want: [][]string{{"A", "one\ntwo;three", "B"}},
		},
		{
			// Joining the multi-line value moves the row on to its closing
			// line, where the next value is split by a separator within its
			// quotes and has to be joined on that line.
			name: "value split by a separator after a multi-line value",
			csv:  "A;\"x\ny\";\"p;q\";B",
			want: [][]string{{"A", "x\ny", "p;q", "B"}},
		},
		{
			name: "value that is only a quote and a newline",
			csv:  "A;\"\"\"\n\"\"\";B",
			want: [][]string{{"A", "\"\n\"", "B"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, _, err := ParseDetectFormat([]byte(tt.csv), nil)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, RemoveEmptyRows(rows))
		})
	}
}

// TestParseDetectFormat_UnterminatedQuote verifies that an unterminated quote
// does not swallow the rows following it. The closing part of a multi-line field
// may only begin with escaped quotes, so an ordinary quoted field on a later line
// must not be taken for it, which silently destroyed every row in between.
func TestParseDetectFormat_UnterminatedQuote(t *testing.T) {
	rows, _, err := ParseDetectFormat([]byte("a;\"oops\nr2c1;r2c2\n\"r3c1\";r3c2\nr4c1;r4c2\n"), nil)
	assert.NoError(t, err)
	assert.Equal(t, [][]string{
		{"a", `"oops`}, // the unterminated field keeps its opening quote
		{"r2c1", "r2c2"},
		{"r3c1", "r3c2"},
		{"r4c1", "r4c2"},
	}, RemoveEmptyRows(rows))
}

// TestParseDetectFormat_EmptyInput verifies that the returned Format is usable
// even without any data, because callers detect the format once and re-use it
// for parsing and writing further data.
func TestParseDetectFormat_EmptyInput(t *testing.T) {
	for _, data := range []string{"", "\n", "\n\n", "\r\n"} {
		t.Run(strconv.Quote(data), func(t *testing.T) {
			rows, format, err := ParseDetectFormat([]byte(data), nil)
			assert.NoError(t, err)
			assert.Empty(t, RemoveEmptyRows(rows))
			assert.NoError(t, format.Validate(), "returned Format must be valid")
		})
	}
}

// TestParseDetectFormat_SepHeaderNewlineTrimming verifies that a sep= header line
// does not change the parsed field values. Detection used to return early for a
// sep= header, before the line trimming, leaking a \r into the last field.
func TestParseDetectFormat_SepHeaderNewlineTrimming(t *testing.T) {
	withHeader, _, err := ParseDetectFormat([]byte("sep=;\r\nA;B\r\r\n"), nil)
	assert.NoError(t, err)
	withoutHeader, _, err := ParseDetectFormat([]byte("A;B\r\r\n"), nil)
	assert.NoError(t, err)

	assert.Equal(t, [][]string{{"A", "B"}}, RemoveEmptyRows(withHeader))
	assert.Equal(t, RemoveEmptyRows(withoutHeader), RemoveEmptyRows(withHeader), "sep= header must not change field values")
}

// TestParseDetectFormat_ReadsEncodingCSVOutput parses files written by the
// standard library, where a newline inside a quoted field is the same byte
// sequence as the row terminator. That is what Excel and encoding/csv produce
// and the only shape that exercises joining a field across lines.
func TestParseDetectFormat_Detection(t *testing.T) {
	tests := []struct {
		name         string
		csv          string
		wantSep      string
		wantNewline  string
		wantFirstRow []string
	}{
		{
			// The commas within the quoted names are part of a value,
			// not structure, so they must not outvote the semicolons.
			name:         "quoted commas don't outvote semicolons",
			csv:          "Datum;Name;Betrag\n01.01.2025;\"Meier, Hans, Wien, AT\";-1.234,56\n02.01.2025;\"Huber, Franz, Graz, AT\";2.000,00\n",
			wantSep:      ";",
			wantNewline:  "\n",
			wantFirstRow: []string{"Datum", "Name", "Betrag"},
		},
		{
			name:         "quoted semicolons don't outvote commas",
			csv:          "a,b,c\n\"x;y;z\",2,3\n\"p;q;r\",5,6\n",
			wantSep:      ",",
			wantNewline:  "\n",
			wantFirstRow: []string{"a", "b", "c"},
		},
		{
			// Counting occurrences is not enough here: the unquoted city
			// lists hold more commas than the file has semicolons, only the
			// uniform column count identifies the semicolon.
			name:         "unquoted commas don't outvote semicolons",
			csv:          "Name;Beschreibung\nMeier;Wien, Graz, Linz, Salzburg\nHuber;Wels, Steyr, Amstetten, Melk\n",
			wantSep:      ";",
			wantNewline:  "\n",
			wantFirstRow: []string{"Name", "Beschreibung"},
		},
		{
			name:         "unquoted commas don't outvote tabs",
			csv:          "Name\tOrt\nMeier\tWien, Graz, Linz\nHuber\tWels, Steyr, Melk\n",
			wantSep:      "\t",
			wantNewline:  "\n",
			wantFirstRow: []string{"Name", "Ort"},
		},
		{
			name:         "decimal commas don't outvote semicolons",
			csv:          "Artikel;Preis\nSchraube;1,50\nMutter;2,75\nNagel;0,99\n",
			wantSep:      ";",
			wantNewline:  "\n",
			wantFirstRow: []string{"Artikel", "Preis"},
		},
		{
			// A newline within a quoted field must not split the record,
			// otherwise the separator's column count looks non-uniform.
			name:         "multi line field keeps the column count uniform",
			csv:          "a;b;c\nx;\"L1\nL2\";z\np;q;r\n",
			wantSep:      ";",
			wantNewline:  "\n",
			wantFirstRow: []string{"a", "b", "c"},
		},
		{
			name:         "pipe separated",
			csv:          "a|b|c\n1|2|3\n",
			wantSep:      "|",
			wantNewline:  "\n",
			wantFirstRow: []string{"a", "b", "c"},
		},
		{
			name:         "quoted pipes don't outvote commas",
			csv:          "a,b\n\"x|y|z|w\",2\n\"p|q|r|s\",5\n",
			wantSep:      ",",
			wantNewline:  "\n",
			wantFirstRow: []string{"a", "b"},
		},
		{
			name:         "tab separated",
			csv:          "a\tb\tc\n1\t2\t3\n",
			wantSep:      "\t",
			wantNewline:  "\n",
			wantFirstRow: []string{"a", "b", "c"},
		},
		{
			// A \r\n within a quoted field is part of a value,
			// so it must not switch the file to \r\n line endings.
			name:         "quoted CRLF doesn't switch line endings",
			csv:          "a;b\nc;\"x\r\ny\"\nd;e\n",
			wantSep:      ";",
			wantNewline:  "\n",
			wantFirstRow: []string{"a", "b"},
		},
		{
			name:         "CRLF file",
			csv:          "a;b\r\nc;d\r\n",
			wantSep:      ";",
			wantNewline:  "\r\n",
			wantFirstRow: []string{"a", "b"},
		},
		{
			// Splitting a \n\r file by \n would leave a \r at the start of
			// every line, which can't be trimmed away without destroying a
			// carriage return within a quoted field.
			name:         "LFCR line endings",
			csv:          "a;b\n\rc;d\n\re;f\n\r",
			wantSep:      ";",
			wantNewline:  "\n\r",
			wantFirstRow: []string{"a", "b"},
		},
		{
			name:         "mixed line endings, mostly LF",
			csv:          "a;b\r\nc;d\ne;f\ng;h\n",
			wantSep:      ";",
			wantNewline:  "\n",
			wantFirstRow: []string{"a", "b"},
		},
		{
			// The preamble and trailer lines of a bank statement are single
			// column records and outnumber the table rows here. Counting them
			// made the most common column count of the semicolon one, which
			// discarded it and left the comma default, splitting the table on
			// the decimal commas of the amounts instead.
			name:         "single column preamble does not outvote the table",
			csv:          "Kontoauszug Nr. 4\nErstellt von: Musterbank AG\nKonto: AT12 3456\nStichtag: 01.01.2025\nDatum;Text;Betrag\n01.01.2025;Miete;-500,00\n02.01.2025;Lohn;2000,00\nEnde des Auszugs\nSeite 1 von 1\n",
			wantSep:      ";",
			wantNewline:  "\n",
			wantFirstRow: []string{"Kontoauszug Nr. 4"},
		}, {
			// Unbalanced quotes make the quoted state useless for everything
			// after them, so every byte is counted instead.
			name:         "unbalanced quote still detects",
			csv:          "a;\"oops\nb;c\nd;e\n",
			wantSep:      ";",
			wantNewline:  "\n",
			wantFirstRow: []string{"a", `"oops`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, format, err := ParseDetectFormat([]byte(tt.csv), nil)
			assert.NoError(t, err)
			assert.NoError(t, format.Validate(), "detected format must be valid")
			assert.Equal(t, tt.wantSep, format.Separator, "detected separator")
			assert.Equal(t, tt.wantNewline, format.Newline, "detected newline")
			rows = RemoveEmptyRows(rows)
			if assert.NotEmpty(t, rows, "parsed rows") {
				assert.Equal(t, tt.wantFirstRow, rows[0], "first parsed row")
			}
		})
	}
}

func TestParseDetectFormat_ReadsEncodingCSVOutput(t *testing.T) {
	values := []string{
		"a\nb",
		"line1\nline2\nline3",
		`He said "hi"`,
		"\"\nfoo",
		"\"\"\nfoo",
		"\"\n\"",
		"trailing newline\n",
		"with;separator\nand newline",
		"a\nb;c",
		"x;y\nz;w\nq",
		";\n;",
		"\";\nfoo",
	}
	for _, value := range values {
		t.Run(strconv.Quote(value), func(t *testing.T) {
			var dest bytes.Buffer
			stdlibWriter := csv.NewWriter(&dest)
			stdlibWriter.Comma = ';'
			err := stdlibWriter.WriteAll([][]string{{value, "z"}})
			assert.NoError(t, err)

			rows, _, err := ParseDetectFormat(dest.Bytes(), nil)
			assert.NoError(t, err)
			assert.Equal(t, [][]string{{value, "z"}}, RemoveEmptyRows(rows), "parsed from %q", dest.String())
		})
	}
}

// TestParseWithFormat_NewlineTrimming verifies that ParseWithFormat trims stray
// newline characters like ParseDetectFormat does. A file can use a line ending
// wider than the format's Newline, which used to leak a \r into the last field
// of every line of the explicitly formatted parse only.
func TestParseWithFormat_NewlineTrimming(t *testing.T) {
	tests := []struct {
		csv    string
		format *Format
		want   [][]string
	}{
		{csv: "A;B\r\r\n", format: NewFormat(";"), want: [][]string{{"A", "B"}}},
		{csv: "A;B\r\nC;D\r\n", format: NewFormat(";"), want: [][]string{{"A", "B"}, {"C", "D"}}},
		{
			// Newline "\n" against \r\n line endings is the case that leaked
			csv:    "A;B\r\nC;D\r\n",
			format: &Format{Encoding: "UTF-8", Separator: ";", Newline: "\n"},
			want:   [][]string{{"A", "B"}, {"C", "D"}},
		},
	}
	for _, tt := range tests {
		t.Run(strconv.Quote(tt.csv)+"/"+strconv.Quote(tt.format.Newline), func(t *testing.T) {
			rows, err := ParseWithFormat([]byte(tt.csv), tt.format)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, RemoveEmptyRows(rows))
		})
	}
}

// TestParseWithFormat_InvalidSeparator verifies that a separator that can never
// work is rejected by Format.Validate instead of being passed to readLines,
// where a quote separator makes every quote branch nonsensical.
func TestParseWithFormat_InvalidSeparator(t *testing.T) {
	for _, sep := range []string{`"`, "\r", "\n", "\x00", "\x7f"} {
		t.Run(strconv.Quote(sep), func(t *testing.T) {
			format := &Format{Encoding: "UTF-8", Separator: sep, Newline: "\r\n"}
			assert.Error(t, format.Validate(), "Validate must reject separator %q", sep)

			_, err := ParseWithFormat([]byte("A;B\r\n"), format)
			assert.Error(t, err, "ParseWithFormat must reject separator %q", sep)
		})
	}
	// Separators that must stay valid
	for _, sep := range []string{",", ";", "\t", "|"} {
		t.Run("valid "+strconv.Quote(sep), func(t *testing.T) {
			assert.NoError(t, NewFormat(sep).Validate())
		})
	}
}

// fuzzSeeds are the inputs every fuzz target of this package starts from:
// the rows of the table tests plus the shapes that exercise the joining of
// quoted fields across separators and lines.
func fuzzSeeds() []string {
	seeds := []string{
		"",
		"\n",
		"\"",
		"\"\"\"",
		"sep=;\r\nA;B\r\n",
		"\"sep=,\"\n\"A\",\"B\"",
		"a;\"oops\nr2c1;r2c2\n\"r3c1\";r3c2\n",
		"A;\"one;two\nthree;four\";B",
		"Name;Amount;Paid\r\nMeier;1,50;true\r\nHuber;-2;false\r\n",
		"\xEF\xBB\xBFName,Amount\nMeier,1\n",
		"\xFF\xFEN\x00a\x00m\x00e\x00",
	}
	for csvRow := range testRows {
		seeds = append(seeds, csvRow)
	}
	return seeds
}

// requireNoRecoveredPanic fails the test if err is a panic that an entry
// point of this package recovered, so the fuzz targets keep finding the
// inputs that panic although the entry points return them as errors.
func requireNoRecoveredPanic(t *testing.T, err error) {
	t.Helper()
	// retable.SmartAssign recovers panics during the cell conversions itself
	var panicErr *retable.PanicError
	if errors.As(err, &panicErr) {
		require.Fail(t, "recovered panic", "%v\n%s", err, panicErr.Stack)
	}
}

// requireRecoveredPanic fails the test unless err is a panic recovered by
// recoverParsePanic or retable.SmartAssign: a retable.PanicError with the
// message wantMsg, without the stack trace, and with the stack trace of
// the panic in its Stack field, which has to show the panic and the frame
// wantFrame where it happened, so that the stack can't be one captured
// after the panic unwound.
func requireRecoveredPanic(t *testing.T, err error, wantMsg, wantFrame string) {
	t.Helper()
	require.Error(t, err)
	var panicErr *retable.PanicError
	require.ErrorAs(t, err, &panicErr)
	require.Equal(t, wantMsg, panicErr.Error())
	require.NotContains(t, err.Error(), "goroutine ", "the message has no stack trace")
	require.Contains(t, string(panicErr.Stack), "panic(", "stack trace of the panic")
	require.Contains(t, string(panicErr.Stack), wantFrame, "stack trace of the panic")
}

// fuzzEncodings are the encodings FuzzParseWithFormat picks from,
// covering the charmap and every Unicode decoder with and without BOM.
var fuzzEncodings = []string{"UTF-8", "UTF-16LE", "UTF-16BE", "UTF-32LE", "UTF-32BE", "ISO 8859-1", "Windows 1252", "Macintosh"}

// fuzzNewlines are the newlines FuzzParseWithFormat picks from.
var fuzzNewlines = []string{"\n", "\r\n", "\n\r"}

func FuzzParseDetectFormat(f *testing.F) {
	for _, seed := range fuzzSeeds() {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		// when
		_, format, err := ParseDetectFormat(data, nil)

		// then
		requireNoRecoveredPanic(t, err)
		if err == nil {
			// Callers re-use the detected format for parsing and writing
			require.NoError(t, format.Validate(), "detected format must be valid")
		}
	})
}

func FuzzParseWithFormat(f *testing.F) {
	for _, seed := range fuzzSeeds() {
		for _, sep := range separatorCandidates {
			f.Add([]byte(seed), sep, uint8(0), uint8(0))
		}
		f.Add([]byte(seed), byte(';'), uint8(1), uint8(1))
	}
	f.Fuzz(func(t *testing.T, data []byte, separator byte, encodingIndex, newlineIndex uint8) {
		// given
		format := &Format{
			Encoding:  fuzzEncodings[int(encodingIndex)%len(fuzzEncodings)],
			Separator: string([]byte{separator}),
			Newline:   fuzzNewlines[int(newlineIndex)%len(fuzzNewlines)],
		}

		// when
		rows, err := ParseWithFormat(data, format)

		// then
		requireNoRecoveredPanic(t, err)
		// Format.Validate accepts single bytes above 0x7f as separator, which
		// split multi-byte UTF-8 characters, so only an ASCII separator can
		// be required to leave every field valid UTF-8.
		if err == nil && separator < utf8.RuneSelf {
			for _, row := range rows {
				for _, field := range row {
					require.True(t, utf8.ValidString(field), "field %q must be valid UTF-8", field)
				}
			}
		}
	})
}

// Test_recoverParsePanic covers the conversion of the recovered panic value,
// which the entry points only reach on inputs that panic, so it is tested
// directly here instead of through an input that has to stay broken.
func Test_recoverParsePanic(t *testing.T) {
	panicErr := errors.New("index out of range")
	earlierErr := errors.New("earlier error")

	tests := []struct {
		name    string
		panic   func()
		wantMsg string
		wantErr error
	}{
		{
			name:    "error value is wrapped",
			panic:   func() { panic(panicErr) },
			wantMsg: "csvtable: panic: index out of range",
			wantErr: panicErr,
		},
		{
			name:    "non-error value is formatted",
			panic:   func() { panic(42) },
			wantMsg: "csvtable: panic: 42",
		},
		{
			name: "runtime error is wrapped",
			panic: func() {
				var s []int
				_ = s[len(s)] // index out of range
			},
			wantMsg: "csvtable: panic: runtime error: index out of range [0] with length 0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			parse := func() (err error) {
				defer recoverParsePanic(&err)
				err = earlierErr // replaced by the panic
				tt.panic()
				return nil
			}

			// when
			err := parse()

			// then
			requireRecoveredPanic(t, err, tt.wantMsg, "Test_recoverParsePanic")
			require.NotErrorIs(t, err, earlierErr)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			}
		})
	}

	t.Run("no panic keeps the result", func(t *testing.T) {
		// given
		parse := func() (err error) {
			defer recoverParsePanic(&err)
			return earlierErr
		}

		// when
		err := parse()

		// then
		require.Equal(t, earlierErr, err)
	})

	t.Run("runtime error stays reachable with errors.As", func(t *testing.T) {
		// given
		parse := func() (err error) {
			defer recoverParsePanic(&err)
			var m map[string]int
			m["x"] = 1 //nolint:staticcheck // panics on purpose: assignment to entry in nil map
			return nil
		}

		// when
		err := parse()

		// then
		var runtimeErr runtime.Error
		require.ErrorAs(t, err, &runtimeErr)
	})
}

// TestParseDetectFormat_TwoMultiLineFieldsInOneRow covers a row in which two
// separate quoted fields each contain a newline. Joining the first field
// continues the row with the fields of the closing line, so the search for the
// second field's closing part must start on that line and not on the line the
// row started on. Starting over from the row's first line walked back over the
// lines already joined, which are empty by then, and inserted one spurious
// newline into the second field for each of them.
func TestParseDetectFormat_TwoMultiLineFieldsInOneRow(t *testing.T) {
	rows, format, err := ParseDetectFormat([]byte("A;\"one\ntwo\";\"three\nfour\";B\n"), nil)
	assert.NoError(t, err)
	assert.Equal(t, ";", format.Separator)
	assert.Equal(t, [][]string{{"A", "one\ntwo", "three\nfour", "B"}}, RemoveEmptyRows(rows))
}

// TestParseDetectFormat_SeveralUnterminatedQuotes verifies that every line of a
// file whose lines all open a quoted field that is never closed is still parsed
// on its own. Remembering that no later line closes a field is only allowed to
// save the repeated search, it must not change the result.
func TestParseDetectFormat_SeveralUnterminatedQuotes(t *testing.T) {
	rows, _, err := ParseDetectFormat([]byte("a;\"oops\nb;\"nope\nc;d\n"), nil)
	assert.NoError(t, err)
	assert.Equal(t, [][]string{
		{"a", `"oops`},
		{"b", `"nope`},
		{"c", "d"},
	}, RemoveEmptyRows(rows))
}

// TestReadLines_UnterminatedQuotesInOneRow pins the values the per-row
// "no closing field" cache produces. The cache lets a field that opens a
// quoted field nothing closes skip re-scanning the rest of the row, and the
// timing guard below only asserts that parsing finishes, so without this test
// a wrong skip would silently change field values.
func TestReadLines_UnterminatedQuotesInOneRow(t *testing.T) {
	// Every field opens a quoted field and none of them closes one, so every
	// search fails and every search after the first one is served by the cache.
	// An unterminated field is kept as it is, including its opening quote.
	rows, err := readLines([][]byte{[]byte(`"a,"b,"c`)}, []byte(","), "\n")
	assert.NoError(t, err)
	assert.Equal(t, [][]string{{`"a`, `"b`, `"c`}}, rows, "every unterminated field is kept verbatim")

	// A row whose first field closes within the row, followed by fields that
	// never close. The first search succeeds and rebuilds the fields, only the
	// searches after the first failed one are served by the cache.
	rows, err = readLines([][]byte{[]byte(`"a,a","b,"c`)}, []byte(","), "\n")
	assert.NoError(t, err)
	assert.Equal(t, [][]string{{`a,a`, `"b`, `"c`}}, rows, "the closed field is joined, the unterminated ones are kept")
}

// TestParseDetectFormat_BareCarriageReturnFileIsNotQuadratic guards the search
// for the field closing an unterminated quoted field against re-scanning the
// rest of the row for every field that opens one.
//
// A file with bare carriage return line endings is the realistic trigger: \r
// alone is not one of the detected newlines, so the whole file stays a single
// line and every mis-quoted field on it starts a fresh scan over all the
// following ones. Before the per-row cache this input took 10.6s, after it
// 42ms, and the gap grows with the square of the file size.
//
// Both shapes of such a row are covered, because they hit different costs:
// a field that never finds a closing field re-scans the rest of the row, and
// a field that DOES close is joined, which used to shift the whole tail of
// the row per join.
//
// The bound is deliberately far above the real runtime so that a slow or busy
// machine cannot fail it. Only a return of the quadratic behaviour can.
func TestParseDetectFormat_BareCarriageReturnFileIsNotQuadratic(t *testing.T) {
	if testing.Short() {
		t.Skip("timing guard, skipped in short mode")
	}
	// One leading quote and an odd total number of quotes opens a quoted
	// field that nothing ever closes. A quoted field holding the separator
	// closes within the row and is joined back together.
	t.Run("field never closes", func(t *testing.T) {
		// An unterminated field is kept verbatim, quote and all.
		assertNotQuadratic(t, `"John "Johnny Doe"`, `"John "Johnny Doe"`)
	})
	t.Run("field closes in the same row", func(t *testing.T) {
		// The separator inside the quotes split the field, so it is joined
		// back together and its outer quotes are removed.
		assertNotQuadratic(t, `"John;Doe"`, `John;Doe`)
	})
}

func assertNotQuadratic(t *testing.T, quotedField, wantQuotedField string) {
	t.Helper()
	const (
		rows    = 32000
		columns = 20
	)
	var b strings.Builder
	for r := 0; r < rows; r++ {
		for c := 0; c < columns; c++ {
			if c > 0 {
				b.WriteByte(';')
			}
			if c == 3 {
				b.WriteString(quotedField)
			} else {
				b.WriteString("val")
			}
		}
		b.WriteByte('\r')
	}

	type result struct {
		rows [][]string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		parsed, _, err := ParseDetectFormat([]byte(b.String()), nil)
		done <- result{parsed, err}
	}()

	select {
	case got := <-done:
		assert.NoError(t, got.err)
		// The bare carriage returns are not a detected newline, so the whole
		// file is one row. Asserting the shape keeps the guard from passing
		// on a parse that finished quickly by dropping the data.
		parsed := RemoveEmptyRows(got.rows)
		if assert.Len(t, parsed, 1, "a bare carriage return is not a detected newline, so the file is one row") {
			// Every line contributes its columns, and the carriage return
			// joins the last field of a line with the first of the next one,
			// so every line after the first contributes one field less.
			// Asserting the exact count is what keeps the guard from passing
			// on a parse that finished quickly by losing most of the fields.
			assert.Len(t, parsed[0], rows*columns-(rows-1), "every field of the file is in the row")
			assert.Equal(t, "val", parsed[0][0], "the row holds the parsed fields, not the raw file")
			assert.Equal(t, wantQuotedField, parsed[0][3], "the quoted field")
			assert.Equal(t, "val\rval", parsed[0][columns-1], "the carriage return stays inside the field spanning two lines")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("parsing a bare carriage return file took longer than 5s, the closing field search is quadratic again")
	}
}

// Test_bestSeparator documents how a candidate is picked when the uniformity
// of the column count alone does not decide it. The tie-breaks matter because
// without them a candidate that separates nothing can win, which hands the
// caller a Format that shreds every row.
func Test_bestSeparator(t *testing.T) {
	tests := []struct {
		name    string
		csv     string
		wantSep string
		wantOK  bool
	}{
		{
			// Nothing was scanned, so there is nothing to detect from
			// and the caller has to keep its default separator.
			name:   "no records",
			csv:    "",
			wantOK: false,
		},
		{
			// No candidate occurs, so none of them separates anything.
			name:   "no candidate separates",
			csv:    "abc\ndef\n",
			wantOK: false,
		},
		{
			// Both split every record uniformly, the semicolon into more
			// columns, so it describes the structure better.
			name:    "more columns win a tie in uniformity",
			csv:     "a,b;c;d\ne,f;g;h\n",
			wantSep: ";",
			wantOK:  true,
		},
		{
			// Same uniformity and same column count, so only the
			// candidate order is left to decide.
			name:    "candidate order wins a complete tie",
			csv:     "a,b;c\nd,e;f\n",
			wantSep: ",",
			wantOK:  true,
		},
		{
			// The comma splits half of the records into two columns and the
			// other half into three, so its most common column count is a tie
			// that has to go to the three columns every time.
			name:    "most common column count of a candidate breaks its tie towards more columns",
			csv:     "a,b\nc,d,e\nf,g\nh,i,j\n",
			wantSep: ",",
			wantOK:  true,
		},
		{
			// Each candidate separates only one of the two records, which is
			// too little to tell a table from a value containing it.
			name:   "a candidate separating a single record does not score",
			csv:    "a,b\nc;d\n",
			wantOK: false,
		},
		{
			// The semicolon is part of one value in a single column file,
			// splitting on it would lose the rest of that value.
			name:   "semicolon in one value of a single column file",
			csv:    "Reference\nINV-1001\nINV-1002; INV-1003\nINV-1004\n",
			wantOK: false,
		},
		{
			name:   "tab in one value of a single column file",
			csv:    "Name\nAlice\nBob\nCarol\tDave\nEve\n",
			wantOK: false,
		},
		{
			name:   "pipe in one value of a single column file",
			csv:    "Name\nAlice\nBob\nCarol | Dave\nEve\n",
			wantOK: false,
		},
		{
			// Two separated records are enough on their own,
			// but not when they are fewer than a fifth of all records.
			name:   "separated records below a fifth of all records do not score",
			csv:    "a;b\nc;d\n1\n2\n3\n4\n5\n6\n7\n8\n9\n",
			wantOK: false,
		},
		{
			// The thresholds count every record the candidate separates,
			// not only those with its most common column count, so ragged
			// rows next to a single column record keep their separator.
			name:    "ragged rows with a single column record",
			csv:     "Name;Alter;Notiz\nJohn;30\nJane\n",
			wantSep: ";",
			wantOK:  true,
		},
		{
			name:    "title line above ragged rows",
			csv:     "Mitglieder\nName;Alter;Notiz\nJohn;30\n",
			wantSep: ";",
			wantOK:  true,
		},
		{
			// No column count occurs more than twice, but most records
			// are separated.
			name:    "variable length lists with a single column record",
			csv:     "alice;x\nbob\ncarol;a;b\ndave;a;b;c\nerin;a;b;c;d\nfrank;x\ngrace;a;b\nheidi;a;b;c\nivan;a;b;c;d\njudy;a;b;c;d;e\nkim;a;b;c;d;e\n",
			wantSep: ";",
			wantOK:  true,
		},
		{
			// A title line above a single separated line has the shape of a
			// single column file with one value containing the candidate,
			// and is decided the same way: the line is not split.
			name:   "title line above a single separated line",
			csv:    "Kontoauszug\nDatum;Text;Betrag\n",
			wantOK: false,
		},
		{
			// Exactly a fifth of all records is enough.
			name:    "separated records at a fifth of all records score",
			csv:     "a;b\nc;d\n1\n2\n3\n4\n5\n6\n7\n8\n",
			wantSep: ";",
			wantOK:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// bestSeparator ranges over maps, whose iteration order Go
			// randomizes per run, so a tie that is not broken deterministically
			// only shows up in a fraction of the runs. Repeating the call makes
			// such a tie fail the test reliably instead of occasionally.
			for range 20 {
				sep, ok := scanStructure([]byte(tt.csv), true).bestSeparator()
				assert.Equal(t, tt.wantOK, ok, "bestSeparator ok")
				assert.Equal(t, tt.wantSep, sep, "bestSeparator separator")
			}
		})
	}
}

// TestParseDetectFormat_UnterminatedQuoteLinesAreNotQuadratic guards the
// cache of a failed search for the field closing an unterminated quoted
// field across the following lines. Without it every line that opens a quote
// and never closes it re-scans all the lines after it, so an uploaded file of
// such lines takes time quadratic in its length: 16000 lines took 3.7s.
//
// The bound is deliberately far above the real runtime of a few milliseconds
// so that a slow or busy machine cannot fail it.
//
// Value: protects=linear parse time of lines that each open an unterminated quote; fails_when=readLines stops remembering that no later line closes the field; why_new=TestParseDetectFormat_BareCarriageReturnFileIsNotQuadratic covers one long row, not many lines; seam=none; no_claim=parse results of such lines beyond the row count
func TestParseDetectFormat_UnterminatedQuoteLinesAreNotQuadratic(t *testing.T) {
	if testing.Short() {
		t.Skip("timing guard, skipped in short mode")
	}
	const lines = 32000
	csvData := []byte("a;b\n" + strings.Repeat("\"x;y\n", lines))

	type result struct {
		rows [][]string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		rows, _, err := ParseDetectFormat(csvData, nil)
		done <- result{rows, err}
	}()

	select {
	case got := <-done:
		require.NoError(t, got.err)
		// Asserting the row count keeps the guard from passing
		// on a parse that finished quickly by dropping the lines
		assert.Len(t, RemoveEmptyRows(got.rows), lines+1, "every line is a row")
	case <-time.After(5 * time.Second):
		t.Fatal("parsing lines with unterminated quotes took longer than 5s, the closing field search across lines is quadratic again")
	}
}

// TestParseDetectFormat_SingleColumnValueWithSeparator covers that a
// separator candidate inside one value of a single column file does not
// become the separator: the value has to stay whole instead of losing
// everything after the candidate without an error.
func TestParseDetectFormat_SingleColumnValueWithSeparator(t *testing.T) {
	for _, value := range []string{"INV-1002; INV-1003", "INV-1002\tINV-1003", "INV-1002 | INV-1003"} {
		t.Run(strconv.Quote(value), func(t *testing.T) {
			// given
			csv := "Reference\nINV-1001\n" + value + "\nINV-1004\n"

			// when
			rows, format, err := ParseDetectFormat([]byte(csv), nil)

			// then
			require.NoError(t, err)
			require.Equal(t, ",", format.Separator, "default separator")
			require.Equal(t, [][]string{{"Reference"}, {"INV-1001"}, {value}, {"INV-1004"}}, RemoveEmptyRows(rows))
		})
	}
}

// TestReadLines_JoinedRowsKeepNoSpareCapacity covers that a row whose
// quoted value was split on many separators and joined back together is
// returned without a slot for every split, which would keep memory alive
// many times the size of the value for as long as the caller holds the rows.
func TestReadLines_JoinedRowsKeepNoSpareCapacity(t *testing.T) {
	// given
	line := []byte(`a,"` + strings.Repeat("x,", 1000) + `y",b`)

	// when
	rows, err := readLines([][]byte{line}, []byte{','}, "\n")

	// then
	require.NoError(t, err)
	require.Len(t, rows[0], 3)
	require.LessOrEqual(t, cap(rows[0]), 2*len(rows[0]), "capacity of the joined row")
}
