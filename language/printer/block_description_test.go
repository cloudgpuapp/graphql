package printer_test

import (
	"strconv"
	"testing"

	"github.com/gql-go/graphql/language/ast"
	"github.com/gql-go/graphql/language/printer"
)

func TestSchemaPrinterBlockDescriptionRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name        string
		description string
	}{
		{"trailing quote", `Representation of a "Foo"`},
		{"trailing two quotes", `Ends with ""`},
		{"embedded delimiter", `Contains """ in the middle`},
		{"trailing delimiter", `Ends with """`},
		{"trailing backslash", `Ends with \`},
		{"leading spaces", `  Ends with "`},
		{"multiline", "Multiple lines\ncontain \"\"\" in the middle\nand end in a quote\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := parse(t, strconv.Quote(tc.description)+"\nscalar Example")
			printed, ok := printer.Print(doc).(string)
			if !ok {
				t.Fatal("expected printed SDL")
			}
			roundTrip := parse(t, printed)
			scalar := roundTrip.Definitions[0].(*ast.ScalarDefinition)
			if scalar.Description == nil || scalar.Description.Value != tc.description {
				t.Fatalf("description did not round-trip through %q", printed)
			}
		})
	}
}
